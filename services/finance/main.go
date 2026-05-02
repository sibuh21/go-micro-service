package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"common/config"
	"common/database"
	"common/errdomain"
	"common/events"
	"common/logger"
	"common/messaging"

	"finance-service/internal/domain"
	"finance-service/internal/handler"
	"finance-service/internal/queue"
	"finance-service/internal/repo/db"
	"finance-service/internal/service"

	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	_ "github.com/jackc/pgx/v5/stdlib"

	_ "finance-service/docs"

	"github.com/labstack/echo/v4"
	echoSwagger "github.com/swaggo/echo-swagger"
)

// @title Finance Service API
// @version 1.0
// @description Manages Accounts, Balances, and Transaction History for the microservices challenge.
// @termsOfService http://swagger.io/terms/

// @contact.name API Support
// @contact.url http://www.swagger.io/support
// @contact.email support@swagger.io

// @license.name Apache 2.0
// @license.url http://www.apache.org/licenses/LICENSE-2.0.html

// @host localhost:8083
// @BasePath /v1

// @securityDefinitions.apikey ApiKeyAuth
// @in header
// @name Authorization

func main() {
	cfg, _, err := config.LoadConfig[domain.Config]("./config", "config")
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	dsn := fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable",
		cfg.Database.User, cfg.Database.Password,
		cfg.Database.Host, cfg.Database.Port, cfg.Database.Name)

	pool, err := database.NewPool(context.Background(), dsn)
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}
	defer pool.Close()

	if err := database.RunMigrations("file:///app/migrations", cfg.Database.Name, dsn); err != nil {
		log.Fatalf("failed to run migrations: %v", err)
	}

	financeSvc := service.NewFinanceService(db.New(pool))

	// Initialize logger
	l := logger.NewLogger()

	// Start RabbitMQ consumer in background
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// RabbitMQ consumer
	messagingConn, err := messaging.NewConnection(cfg.RabbitMQ.URL)
	if err != nil {
		log.Fatalf("failed to connect to RabbitMQ: %v", err)
	}
	defer messagingConn.Close()

	if err := messagingConn.DeclareExchange(events.ExchangeFinance); err != nil {
		log.Fatalf("failed to declare exchange: %v", err)
	}

	consumer := messaging.NewConsumer(messagingConn, l)
	financeConsumer := queue.NewFinanceConsumer(financeSvc, consumer, l)
	go func() {
		if err := financeConsumer.Start(ctx); err != nil {
			log.Printf("Consumer error: %v", err)
		}
	}()

	// Echo HTTP server
	e := echo.New()
	e.Use(logger.RequestLogger(l))

	// Use logger
	e.HTTPErrorHandler = errdomain.ErrorHandler(l)
	e.GET("/v1/accounts/swagger/*", echoSwagger.WrapHandler)

	g := e.Group("/v1")
	handler.NewFinanceHandler(g, financeSvc)

	srv := &http.Server{
		Addr:         ":" + cfg.Server.Port,
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
		IdleTimeout:  cfg.Server.IdleTimeout,
	}

	// Graceful shutdown
	go func() {
		sigChan := make(chan os.Signal, 1)
		signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
		<-sigChan
		log.Println("Shutting down finance service...")
		cancel()
		e.Shutdown(context.Background())
	}()

	log.Printf("Finance service starting on :%s", cfg.Server.Port)
	if err := e.StartServer(srv); err != nil && err != http.ErrServerClosed {
		log.Fatalf("failed to start server: %v", err)
	}
}

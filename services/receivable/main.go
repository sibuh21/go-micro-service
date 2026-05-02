package main

import (
	"context"
	"fmt"
	"log"
	"net/http"

	"receivable-service/internal/domain"
	"receivable-service/internal/handler"
	"receivable-service/internal/repo/db"
	"receivable-service/internal/service"

	"common/config"
	"common/database"
	"common/errdomain"
	"common/events"
	"common/logger"
	"common/messaging"

	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	_ "github.com/jackc/pgx/v5/stdlib"

	_ "receivable-service/docs"

	"github.com/labstack/echo/v4"
	echoSwagger "github.com/swaggo/echo-swagger"
)

// @title Receivable Service API
// @version 1.0
// @description Creates Receipts of Payment (customer receipts) for the microservices challenge.
// @termsOfService http://swagger.io/terms/

// @contact.name API Support
// @contact.url http://www.swagger.io/support
// @contact.email support@swagger.io

// @license.name Apache 2.0
// @license.url http://www.apache.org/licenses/LICENSE-2.0.html

// @host localhost:8084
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

	// RabbitMQ publisher
	var publisher *messaging.Publisher
	messagingConn, err := messaging.NewConnection(cfg.RabbitMQ.URL)
	if err != nil {
		log.Printf("WARNING: failed to connect to RabbitMQ: %v", err)
	} else {
		defer messagingConn.Close()
		if err := messagingConn.DeclareExchange(events.ExchangeFinance); err != nil {
			log.Printf("WARNING: failed to declare exchange: %v", err)
		}
		publisher = messaging.NewPublisher(messagingConn, events.ExchangeFinance)
	}

	receivableSvc := service.NewReceivableService(db.New(pool), publisher)

	// Initialize logger
	l := logger.NewLogger()

	e := echo.New()
	e.Use(logger.RequestLogger(l))
	e.HTTPErrorHandler = errdomain.ErrorHandler(l)
	e.GET("/v1/receipts/swagger/*", echoSwagger.WrapHandler)

	g := e.Group("/v1")
	handler.NewReceivableHandler(g, receivableSvc)

	srv := &http.Server{
		Addr:         ":" + cfg.Server.Port,
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
		IdleTimeout:  cfg.Server.IdleTimeout,
	}

	log.Printf("Receivable service starting on :%s", cfg.Server.Port)
	if err := e.StartServer(srv); err != nil && err != http.ErrServerClosed {
		log.Fatalf("failed to start server: %v", err)
	}
}

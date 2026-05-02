package main

import (
	"context"
	"fmt"
	"log"
	"net/http"

	"auth-service/internal/domain"
	"auth-service/internal/handler"
	"auth-service/internal/repo/db"
	"auth-service/internal/service"

	"common/config"
	"common/database"
	"common/errdomain"
	"common/logger"

	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	_ "github.com/jackc/pgx/v5/stdlib"

	_ "auth-service/docs"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	echoSwagger "github.com/swaggo/echo-swagger"
)

// @title Auth Service API
// @version 1.0
// @description Authentication and Authorization service for the microservices challenge.
// @termsOfService http://swagger.io/terms/

// @contact.name API Support
// @contact.url http://www.swagger.io/support
// @contact.email support@swagger.io

// @license.name Apache 2.0
// @license.url http://www.apache.org/licenses/LICENSE-2.0.html

// @host localhost:8081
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

	// Run migrations
	if err := database.RunMigrations("file:///app/migrations", cfg.Database.Name, dsn); err != nil {
		log.Fatalf("failed to run migrations: %v", err)
	}

	// Service
	authSvc := service.NewAuthService(db.New(pool), cfg.JWT.Secret)

	// Initialize logger
	l := logger.NewLogger()

	// Echo
	e := echo.New()
	e.Use(logger.RequestLogger(l))
	e.Use(middleware.Recover())
	e.Use(middleware.ContextTimeoutWithConfig(middleware.ContextTimeoutConfig{
		Timeout: cfg.Server.RequestTimeout,
		ErrorHandler: func(err error, c echo.Context) error {
			return c.JSON(http.StatusRequestTimeout, map[string]string{
				"error": "Request timeout",
			})
		},
	}))
	e.HTTPErrorHandler = errdomain.ErrorHandler(l)
	e.GET("/v1/auth/swagger/*", echoSwagger.WrapHandler)

	g := e.Group("/v1")
	handler.NewAuthHandler(g, authSvc)

	srv := &http.Server{
		Addr:         ":" + cfg.Server.Port,
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
		IdleTimeout:  cfg.Server.IdleTimeout,
	}

	log.Printf("Auth service starting on :%s", cfg.Server.Port)
	if err := e.StartServer(srv); err != nil && err != http.ErrServerClosed {
		log.Fatalf("failed to start server: %v", err)
	}
}

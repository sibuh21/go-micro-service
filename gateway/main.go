package main

import (
	"fmt"
	"log"
	"net/http"

	"common/errdomain"
	"common/logger"
	"gateway/config"
	"gateway/internal/handler"
	mw "gateway/internal/middleware"

	_ "gateway/docs"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	echoSwagger "github.com/swaggo/echo-swagger"
)

// @title API Gateway
// @version 1.0
// @description API Gateway for the microservices challenge. Routes and secures requests to internal microservices.
// @termsOfService http://swagger.io/terms/

// @contact.name API Support
// @contact.url http://www.swagger.io/support
// @contact.email support@swagger.io

// @license.name Apache 2.0
// @license.url http://www.apache.org/licenses/LICENSE-2.0.html

// @host localhost:8080
// @BasePath /v1

// @securityDefinitions.apikey ApiKeyAuth
// @in header
// @name Authorization

func main() {
	// Load configuration (optional, can also rely on environment variables)
	cfg, err := config.LoadConfig("./config", "config")
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	// Initialize logger
	l := logger.NewLogger()

	// Initialize enforcer with slog
	enforcer, err := config.NewEnforcer(l, "config/policy.csv")
	if err != nil {
		log.Fatalf("failed to initialize enforcer: %v", err)
	}
	cfg.Enforcer = enforcer

	e := echo.New()
	e.HTTPErrorHandler = errdomain.ErrorHandler(l)

	// Global middleware
	e.Use(logger.RequestLogger(l))
	e.Use(middleware.Recover())
	e.Use(middleware.RequestID())
	e.Use(middleware.CORSWithConfig(middleware.CORSConfig{
		AllowOrigins: append([]string{}, cfg.CORS.AllowedOrigins...),
		AllowMethods: append([]string{}, cfg.CORS.AllowedHeaders...),
		AllowHeaders: append([]string{}, cfg.CORS.AllowedOrigins...),
	}))

	// JWT Authentication
	e.Use(mw.Authenticate(cfg.Token.Secret))

	// Role-based access control using Casbin
	e.Use(mw.CasbinAuthorize(cfg.Enforcer))

	// Health check endpoint
	e.GET("/health", func(c echo.Context) error {
		return c.JSON(http.StatusOK, map[string]string{
			"status":  "healthy",
			"service": "api-gateway",
		})
	})

	e.GET("/swagger/*", echoSwagger.WrapHandler)

	// Register proxy routes
	handler.NewProxyHandler(e, cfg, l)

	srv := &http.Server{
		Addr:         fmt.Sprintf(":%s", cfg.Server.Port),
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
		IdleTimeout:  cfg.Server.IdleTimeout,
	}

	log.Println("API Gateway starting on :8080")
	if err := e.StartServer(srv); err != nil && err != http.ErrServerClosed {
		log.Fatalf("failed to start gateway: %v", err)
	}
}

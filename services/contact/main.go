package main

import (
	"context"
	"fmt"
	"log"
	"net/http"

	"contact-service/internal/domain"
	"contact-service/internal/repo/db"
	"contact-service/internal/service"

	"common/config"
	"common/database"
	"common/errdomain"
	"common/logger"

	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	_ "github.com/jackc/pgx/v5/stdlib"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"

	"contact-service/graph"

	"github.com/99designs/gqlgen/graphql"
	gqlhandler "github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/playground"
	"github.com/vektah/gqlparser/v2/gqlerror"
)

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

	contactSvc := service.NewContactService(db.New(pool), nil) // nil publisher for now

	// Initialize logger
	l := logger.NewLogger()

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

	// GraphQL handlers
	srvGql := gqlhandler.NewDefaultServer(graph.NewExecutableSchema(graph.Config{Resolvers: &graph.Resolver{Svc: contactSvc}}))

	// Global error presenter to unify GraphQL errors with errdomain.ErrorHandler logic
	srvGql.SetErrorPresenter(func(ctx context.Context, e error) *gqlerror.Error {
		err := graphql.DefaultErrorPresenter(ctx, e)

		// Log full error for debugging
		log.Printf("[GraphQL Error] path: %v, error: %v", graphql.GetPath(ctx), e)

		// Check if it's a custom domain error
		if customErr, ok := e.(errdomain.Error); ok {
			// Log location details for domain errors
			log.Printf("   Loc: %s:%d (%s)", customErr.File, customErr.Line, customErr.Func)
			if customErr.Code == http.StatusInternalServerError {
				log.Printf("   Stack Trace:\n%s", customErr.Stack)
			}

			err.Message = customErr.Message
			err.Extensions = map[string]interface{}{
				"code":        customErr.Code,
				"description": customErr.Description,
				"params":      customErr.Args,
			}
		}

		return err
	})

	// Add recovery to log panics
	srvGql.SetRecoverFunc(func(ctx context.Context, err interface{}) error {
		log.Printf("[GraphQL Panic] %v", err)
		return errdomain.NewError(http.StatusInternalServerError, "internal server error", "an unexpected error occurred", nil, nil)
	})

	playgroundHandler := playground.Handler("GraphQL playground", "/query")

	e.POST("/query", func(c echo.Context) error {
		srvGql.ServeHTTP(c.Response(), c.Request())
		return nil
	})

	e.GET("/contact-playground", func(c echo.Context) error {
		playgroundHandler.ServeHTTP(c.Response(), c.Request())
		return nil
	})

	srv := &http.Server{
		Addr:         ":" + cfg.Server.Port,
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
		IdleTimeout:  cfg.Server.IdleTimeout,
	}

	log.Printf("Contact service starting on :%s", cfg.Server.Port)
	if err := e.StartServer(srv); err != nil && err != http.ErrServerClosed {
		log.Fatalf("failed to start server: %v", err)
	}
}

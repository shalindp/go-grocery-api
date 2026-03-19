package main

import (
	db "GroceryGoApi/cmd/persistence/sqlc-gen"
	"context"
	"net/http"

	"GroceryGoApi/cmd/infrastructure"
	"GroceryGoApi/cmd/logger"
	"GroceryGoApi/cmd/presentation/controllers"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
)

func main() {
	logger.Init()

	ctx := context.Background()

	pool, err := pgxpool.New(ctx, "postgres://user:pass@localhost:5432/postgres")
	if err != nil {
		logger.Log.Error().Err(err).Msg("failed to connect to database")
	}
	defer pool.Close()

	dbContext := db.New(pool)

	server := echo.New()
	server.Use(middleware.RequestLoggerWithConfig(middleware.RequestLoggerConfig{
		LogStatus:  true,
		LogMethod:  true,
		LogURI:     true,
		LogLatency: true,
		LogValuesFunc: func(c *echo.Context, v middleware.RequestLoggerValues) error {
			logger.Log.Info().
				Str("method", v.Method).
				Str("uri", v.URI).
				Int("status", v.Status).
				Dur("latency", v.Latency).
				Msg("request")
			return nil
		},
	}))

	server.Use(logger.RequestBodyLogger)
	server.Use(middleware.Static("cmd/presentation/static"))

	httpClient := &http.Client{}
	woolworthsClient := infrastructure.NewWoolworthsClient(httpClient, logger.GetLogger())

	storeController := controllers.NewStoreController(server, dbContext, &woolworthsClient)
	productsController := controllers.NewProductsController(server, dbContext, &woolworthsClient)

	storeController.RegisterPaths()
	productsController.RegisterPaths()

	logger.Log.Info().Msg("Starting server on port 1324")
	if err := server.Start(":1324"); err != nil {
		logger.Log.Error().Err(err).Msg("failed to start server")
	}
}

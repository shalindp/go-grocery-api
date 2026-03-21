package main

import (
	"GroceryGoApi/cmd/application"
	"GroceryGoApi/cmd/persistence"
	"GroceryGoApi/cmd/presentation"
	"net/http"

	"GroceryGoApi/cmd/infrastructure"
	"GroceryGoApi/cmd/logger"

	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
)

func main() {
	logger.Init()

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
				Msg("requests")
			return nil
		},
	}))

	server.Use(logger.RequestBodyLogger)
	server.Use(middleware.Static("cmd/presentation/static"))

	httpClient := &http.Client{}
	woolworthsClient := infrastructure.NewWoolworthsClient(httpClient, logger.GetLogger())
	paknSaveClient := infrastructure.NewPaknSaveClient(httpClient, logger.GetLogger())

	persistenceModule := persistence.NewPersistenceModule()
	applicationModule := application.NewApplicationModule(logger.GetLogger(), persistenceModule, woolworthsClient, paknSaveClient)
	presentation.NewPresentationModule(persistenceModule, server, applicationModule, woolworthsClient, paknSaveClient)

	defer persistenceModule.Pool.Close()

	logger.Log.Info().Msg("Starting server on port 1324")
	if err := server.Start(":1324"); err != nil {
		logger.Log.Error().Err(err).Msg("failed to start server")
	}
}

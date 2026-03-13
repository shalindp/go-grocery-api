package main

import (
	"GroceryGoApi/cmd/infrastructure"
	"GroceryGoApi/cmd/presentation/controllers"

	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
)

func main() {
	server := echo.New()
	server.Use(middleware.RequestLogger())

	woolworthsClientSettings := infrastructure.SupermarketClientSettings{
		DelayBetweenMs: 400,
	}
	woolworthsClient := infrastructure.NewWoolworthsClient(woolworthsClientSettings)

	productsController := controllers.NewProductsController(server, &woolworthsClient)
	productsController.RegisterPaths()

	if err := server.Start(":1323"); err != nil {
		server.Logger.Error("failed to start server", "error", err)
	}
}

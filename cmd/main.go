package main

import (
	"GroceryGoApi/cmd/infrastructure"
	"GroceryGoApi/cmd/presentation/controllers"
	"net/http"

	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
)

func main() {
	server := echo.New()
	server.Use(middleware.RequestLogger())

	htttpClient := &http.Client{}
	woolworthsClient := infrastructure.NewWoolworthsClient(htttpClient)

	productsController := controllers.NewProductsController(server, &woolworthsClient)
	productsController.RegisterPaths()

	if err := server.Start(":1324"); err != nil {
		server.Logger.Error("failed to start server", "error", err)
	}
}

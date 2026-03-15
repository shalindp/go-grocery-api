package controllers

import (
	"GroceryGoApi/cmd/infrastructure"
	"GroceryGoApi/cmd/logger"

	"github.com/labstack/echo/v5"
)

type ProductsController struct {
	Controller
	server           *echo.Echo
	woolworthsClient *infrastructure.ISupermarketClient
}

func (receiver *ProductsController) RegisterPaths() {
	receiver.server.GET("/hello2", func(c *echo.Context) error {
		return c.JSON(200, "Hello, World!")
	})

	receiver.server.GET("/products", func(c *echo.Context) error {

		logger.Log.Info().Msg("queueing job")
		request := (*receiver.woolworthsClient).GetProducts()
		logger.Log.Info().Msg("waiting for result")

		result := <-request.Result

		logger.Log.Info().Msg("got result")
		return c.JSON(200, result)
	})
}

func NewProductsController(server *echo.Echo, client *infrastructure.ISupermarketClient) *ProductsController {
	return &ProductsController{
		server:           server,
		woolworthsClient: client,
		Controller:       Controller{name: "Products"},
	}
}

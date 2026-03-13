package controllers

import (
	"GroceryGoApi/cmd/infrastructure"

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

		println("[ProductsController] Queueing job")
		request := (*receiver.woolworthsClient).GetCategories()
		println("[ProductsController] Waiting for result")

		result := <-request.Result

		close(request.RawResult)

		println("[ProductsController] Got result:", result)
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

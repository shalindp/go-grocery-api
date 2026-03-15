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
	api := receiver.server.Group(receiver.name)

	api.GET("/products", func(c *echo.Context) error {
		request := (*receiver.woolworthsClient).GetProducts()
		result := <-request.Result
		return c.JSON(200, result)
	})
}

func NewProductsController(server *echo.Echo, client *infrastructure.ISupermarketClient) *ProductsController {
	return &ProductsController{
		server:           server,
		woolworthsClient: client,
		Controller:       Controller{name: "products"},
	}
}

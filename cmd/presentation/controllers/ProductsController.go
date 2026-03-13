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
		ed := infrastructure.FakeApiContext{
			Url:     "woolies",
			Method:  "get",
			Headers: nil,
			Cookies: nil,
			Body:    "",
			Result:  make(chan string),
		}

		(*receiver.woolworthsClient).QueueJob(ed)

		r := <-ed.Result

		return c.JSON(200, r)
	})
}

func NewProductsController(server *echo.Echo, client *infrastructure.ISupermarketClient) *ProductsController {
	return &ProductsController{
		server:           server,
		woolworthsClient: client,
		Controller:       Controller{name: "Products"},
	}
}

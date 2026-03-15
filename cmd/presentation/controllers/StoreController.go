package controllers

import (
	"GroceryGoApi/cmd/infrastructure"

	"github.com/labstack/echo/v5"
)

type StoreController struct {
	Controller
	server           *echo.Echo
	woolworthsClient *infrastructure.ISupermarketClient
}

func (receiver *StoreController) RegisterPaths() {
	api := receiver.server.Group(receiver.name)

	api.GET("/categories", func(c *echo.Context) error {
		result := (*receiver.woolworthsClient).GetCategories()
		return c.JSON(200, result)
	})
}

func NewStoreController(server *echo.Echo, client *infrastructure.ISupermarketClient) *StoreController {
	return &StoreController{
		server:           server,
		woolworthsClient: client,
		Controller:       Controller{name: "store"},
	}
}

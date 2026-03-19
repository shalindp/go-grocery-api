package controllers

import (
	"GroceryGoApi/cmd/infrastructure"
	db "GroceryGoApi/cmd/persistence/sqlc-gen"

	"github.com/labstack/echo/v5"
)

type StoreController struct {
	Controller
}

func (receiver *StoreController) RegisterPaths() {
	api := receiver.server.Group(receiver.name)

	api.GET("/categories", func(c *echo.Context) error {
		result := (*receiver.woolworthsClient).GetCategories()
		return c.JSON(200, result)
	})
}

func NewStoreController(server *echo.Echo, dbContext *db.Queries, client *infrastructure.ISupermarketClient) *StoreController {
	return &StoreController{
		Controller: Controller{name: "store", dbContext: dbContext, server: server, woolworthsClient: client},
	}
}

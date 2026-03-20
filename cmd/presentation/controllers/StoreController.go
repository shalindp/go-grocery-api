package controllers

import (
	"github.com/labstack/echo/v5"
)

type StoreController struct {
	Controller
	Name string
}

func (receiver *StoreController) RegisterPaths() {
	api := receiver.Server.Group(receiver.Name)

	api.GET("/categories", func(c *echo.Context) error {
		result := (*receiver.WoolworthsClient).GetCategories()
		return c.JSON(200, result)
	})
}

package controllers

import (
	"GroceryGoApi/cmd/application"
	"GroceryGoApi/cmd/infrastructure"

	"github.com/labstack/echo/v5"
)

type Controller struct {
	Server           *echo.Echo
	WoolworthsClient *infrastructure.ISupermarketClient
	PaknSaveClient   *infrastructure.ISupermarketClient
	*application.ApplicationModule
}

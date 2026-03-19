package controllers

import (
	"GroceryGoApi/cmd/infrastructure"
	db "GroceryGoApi/cmd/persistence/sqlc-gen"

	"github.com/labstack/echo/v5"
)

type Controller struct {
	name             string
	dbContext        *db.Queries
	server           *echo.Echo
	woolworthsClient *infrastructure.ISupermarketClient
}

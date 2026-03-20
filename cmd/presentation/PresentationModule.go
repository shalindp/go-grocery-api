package presentation

import (
	"GroceryGoApi/cmd/application"
	"GroceryGoApi/cmd/infrastructure"
	"GroceryGoApi/cmd/persistence"
	"GroceryGoApi/cmd/presentation/controllers"

	"github.com/labstack/echo/v5"
)

type PresentationModule struct {
}

func NewPresentationModule(dbContext *persistence.DbContext, server *echo.Echo, application *application.ApplicationModule, woolworthsClient infrastructure.ISupermarketClient, paknSaveClient infrastructure.ISupermarketClient) *PresentationModule {
	baseController := controllers.StoreController{
		Controller: controllers.Controller{
			Server:            server,
			WoolworthsClient:  &woolworthsClient,
			PaknSaveClient:    &paknSaveClient,
			ApplicationModule: application,
		},
	}

	storeController := controllers.StoreController{
		Controller: baseController.Controller,
		Name:       "store",
	}

	productsController := controllers.ProductsController{
		Controller: baseController.Controller,
		Name:       "products",
	}

	storeController.RegisterPaths()
	productsController.RegisterPaths()

	return &PresentationModule{}
}

package controllers

import (
	"GroceryGoApi/cmd/presentation/models/requests"

	"github.com/labstack/echo/v5"
)

type ProductsController struct {
	Controller
	Name string
}

func (receiver *ProductsController) RegisterPaths() {
	api := receiver.Server.Group(receiver.Name)

	api.GET("/products", func(c *echo.Context) error {
		result := (*receiver.WoolworthsClient).GetProducts()
		return c.JSON(200, result)
	})

	api.POST("/price", func(c *echo.Context) error {
		req := new(requests.ProductPriceRequest)
		if err := c.Bind(req); err != nil {
			return c.JSON(400, map[string]string{"error": "invalid request"})
		}

		result := (*receiver.WoolworthsClient).GetProductPrice(req.StoreId, req.StoreSku)
		return c.JSON(200, result)
	})

	api.GET("/categories", func(c *echo.Context) error {
		result := (*receiver.PaknSaveClient).GetCategories()
		return c.JSON(200, result)
	})

	api.POST("/sync/store/products", func(c *echo.Context) error {
		receiver.SyncStoreProductsCommand.Execute()

		return c.JSON(200, "sync complete")
	})
}

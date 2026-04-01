package controllers

import (
	"GroceryGoApi/cmd/application/Queries/products"
	"GroceryGoApi/cmd/presentation/models/requests"
	"strconv"

	"github.com/labstack/echo/v5"
)

type ProductsController struct {
	Controller
	Name string
}

func (receiver *ProductsController) RegisterPaths() {
	api := receiver.Server.Group(receiver.Name)

	api.GET("/products", func(c *echo.Context) error {
		result := (*receiver.PaknSaveClient).GetProducts()
		return c.JSON(200, result)
	})

	api.GET("/search", func(c *echo.Context) error {
		searchTerm := c.QueryParam("term")
		limitValue := 20
		skipValue := 0
		//
		if limitParam := c.QueryParam("limit"); limitParam != "" {
			if parsed, err := strconv.Atoi(limitParam); err == nil && parsed > 0 {
				limitValue = parsed
			}
		}
		if skipParam := c.QueryParam("skip"); skipParam != "" {
			if parsed, err := strconv.Atoi(skipParam); err == nil && parsed >= 0 {
				skipValue = parsed
			}
		}

		if searchTerm == "" {
			return c.JSON(400, map[string]string{"error": "search term is required"})
		}

		//products := (*receiver.WoolworthsClient).SearchProducts(searchTerm, "1224920")
		result, err := receiver.SearchProductsQuery.Execute(c.Request().Context(), products.SearchProductsRequest{
			Term:  searchTerm,
			Limit: limitValue,
			Skip:  skipValue,
		})
		if err != nil {
			return c.JSON(500, map[string]string{"error": err.Error()})
		}
		return c.JSON(200, result)
	})

	api.POST("/price", func(c *echo.Context) error {
		req := new(requests.ProductPriceRequest)
		if err := c.Bind(req); err != nil {
			return c.JSON(400, map[string]string{"error": "invalid requests"})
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

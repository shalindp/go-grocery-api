package controllers

import (
	"GroceryGoApi/cmd/infrastructure"
	db "GroceryGoApi/cmd/persistence/sqlc-gen"
	"GroceryGoApi/cmd/presentation/models/requests"

	"github.com/labstack/echo/v5"
)

type ProductsController struct {
	Controller
}

func (receiver *ProductsController) RegisterPaths() {
	api := receiver.server.Group(receiver.name)

	api.GET("/products", func(c *echo.Context) error {
		result := (*receiver.woolworthsClient).GetProducts()
		return c.JSON(200, result)
	})

	api.POST("/price", func(c *echo.Context) error {
		req := new(requests.ProductPriceRequest)
		if err := c.Bind(req); err != nil {
			return c.JSON(400, map[string]string{"error": "invalid request"})
		}

		result := (*receiver.woolworthsClient).GetProductPrice(req.StoreId, req.StoreSku)
		return c.JSON(200, result)
	})

}

func NewProductsController(server *echo.Echo, dbContext *db.Queries, client *infrastructure.ISupermarketClient) *ProductsController {
	return &ProductsController{
		Controller: Controller{name: "products", dbContext: dbContext, server: server, woolworthsClient: client},
	}
}

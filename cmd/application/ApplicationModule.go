package application

import (
	"GroceryGoApi/cmd/application/Commands"
	"GroceryGoApi/cmd/application/Commands/products"
	"GroceryGoApi/cmd/persistence"
)

type ApplicationModule struct {
	products.UpsertStoreProductsCommand
}

func NewApplicationModule(dbContext *persistence.DbContext) *ApplicationModule {
	baseCommand := Commands.Command{DbContext: dbContext}

	return &ApplicationModule{
		UpsertStoreProductsCommand: products.UpsertStoreProductsCommand{
			Command: baseCommand,
		},
	}
}

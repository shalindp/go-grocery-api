package application

import (
	"GroceryGoApi/cmd/application/Commands"
	"GroceryGoApi/cmd/application/Commands/products"
	"GroceryGoApi/cmd/infrastructure"
	"GroceryGoApi/cmd/persistence"
)

type ApplicationModule struct {
	products.SyncStoreProductsCommand
}

func NewApplicationModule(dbContext *persistence.DbContext, woolworthsClient infrastructure.ISupermarketClient, paknSaveClient infrastructure.ISupermarketClient) *ApplicationModule {
	baseCommand := Commands.Command{DbContext: dbContext, WoolworthsClient: woolworthsClient, PaknSaveClient: paknSaveClient}

	return &ApplicationModule{
		SyncStoreProductsCommand: products.SyncStoreProductsCommand{
			Command: baseCommand,
		},
	}
}

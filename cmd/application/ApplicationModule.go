package application

import (
	"GroceryGoApi/cmd/application/Commands"
	"GroceryGoApi/cmd/application/Commands/products"
	"GroceryGoApi/cmd/application/Queries"
	cmdProducts "GroceryGoApi/cmd/application/Queries/products"
	"GroceryGoApi/cmd/infrastructure"
	"GroceryGoApi/cmd/persistence"

	"github.com/rs/zerolog"
)

type ApplicationModule struct {
	products.SyncStoreProductsCommand
	cmdProducts.SearchProductsQuery
}

func NewApplicationModule(logger *zerolog.Logger, dbContext *persistence.DbContext, woolworthsClient infrastructure.ISupermarketClient, paknSaveClient infrastructure.ISupermarketClient) *ApplicationModule {
	baseCommand := Commands.Command{
		DbContext:        dbContext,
		WoolworthsClient: woolworthsClient,
		PaknSaveClient:   paknSaveClient,
		Logger:           logger,
	}

	baseQuery := Queries.Query{
		DbContext:        dbContext,
		WoolworthsClient: woolworthsClient,
		PaknSaveClient:   paknSaveClient,
		Logger:           logger,
	}

	return &ApplicationModule{
		SyncStoreProductsCommand: products.SyncStoreProductsCommand{
			Command: &baseCommand,
		},
		SearchProductsQuery: cmdProducts.SearchProductsQuery{
			Query: &baseQuery,
		},
	}
}

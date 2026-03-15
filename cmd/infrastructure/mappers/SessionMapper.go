package mappers

import (
	"GroceryGoApi/cmd/infrastructure/models/common"
	"GroceryGoApi/cmd/infrastructure/models/responses"
)

func MapWoolworthsSession(source *responses.WoolworthsRegionResponse, aga *string, aspnet *string) *common.Session {
	return &common.Session{
		Region:      source.Context.Fulfillment.Address,
		StoreName:   "Woolworths",
		Aga:         *aga,
		ASPNET:      *aspnet,
		AccessToken: "",
	}
}

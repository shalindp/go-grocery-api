package mappers

import (
	"GroceryGoApi/cmd/infrastructure/models/common"
	"GroceryGoApi/cmd/infrastructure/models/responses"
)

func MapWoolworthsPrice(source *responses.WoolworthsPriceResponse, storeId *string) *common.Price {
	return &common.Price{
		Price:       source.Price.Price,
		MultiBuy:    nil,
		StoreName:   "Woolworths",
		StoreId:     *storeId,
		StoreRegion: source.Context.Fulfillment.Address,
	}
}

package mappers

import (
	"GroceryGoApi/cmd/infrastructure/models/common"
	"GroceryGoApi/cmd/infrastructure/models/responses"
)

func MapWoolworthsItem(source *responses.WoolworthsItemResponse) *common.StoreProduct {
	return &common.StoreProduct{
		Barcode:   "",
		Name:      source.Name,
		Sku:       "",
		StoreName: "Woolworths",
	}
}

func MapWoolworthsProduct(source *responses.WoolworthsProductsResponse) *[]*common.StoreProduct {
	result := MapSlicePtr(source.Product.Items, MapWoolworthsItem)
	return &result
}

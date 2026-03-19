package mappers

import (
	"GroceryGoApi/cmd/infrastructure/models/common"
	"GroceryGoApi/cmd/infrastructure/models/responses"
)

func MapWoolworthsItem(source *responses.WoolworthsItemResponse) *common.StoreProduct {
	return &common.StoreProduct{
		Barcode:   source.Barcode,
		Sku:       source.Sku,
		Name:      source.Name,
		Brand:     source.Brand,
		ImgUrl:    source.ImageUrl.Small,
		StoreName: "Woolworths",
	}
}

func MapWoolworthsProduct(source *responses.WoolworthsProductsResponse) *[]*common.StoreProduct {
	result := MapSlicePtr(source.Product.Items, MapWoolworthsItem)
	return &result
}

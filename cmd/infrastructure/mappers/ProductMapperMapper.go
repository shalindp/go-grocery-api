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
		ImgUrl:    source.ImageUrl.Big,
		StoreName: "Woolworths",
	}
}

func MapWoolworthsProduct(source *responses.WoolworthsProductsResponse) *[]*common.StoreProduct {
	result := MapSlicePtr(source.Product.Items, MapWoolworthsItem)
	return &result
}

func mapPaknSaveProduct(source *responses.PaknSaveProductResponse) *common.StoreProduct {
	return &common.StoreProduct{
		Barcode:   "",
		Sku:       source.Sku,
		Name:      source.Name,
		Brand:     source.Brand,
		ImgUrl:    "",
		StoreName: "PaknSave",
	}
}

func MapPaknSaveProducts(source *responses.PaknSaveProductsResponse) *[]*common.StoreProduct {
	result := MapSlicePtr(source.Products, mapPaknSaveProduct)
	return &result
}

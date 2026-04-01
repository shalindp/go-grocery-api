package mappers

import (
	"GroceryGoApi/cmd/infrastructure/models/common"
	"GroceryGoApi/cmd/infrastructure/models/responses"
	"fmt"
	"strings"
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
	result := MapSlicePtr(source.Products.Items, MapWoolworthsItem)
	return &result
}

func mapPaknSaveProduct(source *responses.PaknSaveProductResponse) *common.StoreProduct {
	return &common.StoreProduct{
		Barcode: source.Sku,
		Sku:     source.ProductId,
		Name:    source.Name,
		Brand:   source.Brand,
		ImgUrl: fmt.Sprintf(
			"https://a.fsimg.co.nz/product/retail/fan/image/400x400/%s.png?w=256",
			strings.Split(source.ProductId, "-")[0],
		),
		StoreName: "PaknSave",
	}
}

func MapPaknSaveProducts(source *responses.PaknSaveProductsResponse) *[]*common.StoreProduct {
	result := MapSlicePtr(source.Products, mapPaknSaveProduct)
	return &result
}

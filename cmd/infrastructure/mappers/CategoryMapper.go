package mappers

import (
	"GroceryGoApi/cmd/helpers"
	"GroceryGoApi/cmd/infrastructure/models/common"
	"GroceryGoApi/cmd/infrastructure/models/woolworths"
)

func mapWoolworthsCategories(source *woolworths.Specials) *common.SuperMarketCategory {
	return &common.SuperMarketCategory{
		Name: source.Label,
		Url:  source.URL,
		ProductCount: helpers.SumField(source.Facets, func(facets woolworths.Facets) int {
			return facets.ProductCount
		}),
	}
}

func MapWoolWoolworthsCategoryToSupermarketCategory(source *woolworths.CategoryResponse) *[]*common.SuperMarketCategory {
	l := MapSlicePtr(source.Specials, mapWoolworthsCategories)
	return &l
}

package mappers

import (
	"GroceryGoApi/cmd/helpers"
	"GroceryGoApi/cmd/infrastructure/models/common"
	"GroceryGoApi/cmd/infrastructure/models/responses"
)

func mapWoolworthsCategories(source *responses.SpecialsResponse) *common.Category {
	return &common.Category{
		Name: source.Label,
		Url:  source.URL,
		ProductCount: helpers.SumField(source.Facets, func(facets responses.FacetsResponse) int {
			return facets.ProductCount
		}),
	}
}

func MapWoolWoolworthsCategoryToSupermarketCategory(source *responses.CategoryResponse) *[]*common.Category {
	l := MapSlicePtr(source.Specials, mapWoolworthsCategories)
	return &l
}

package mappers

import (
	"GroceryGoApi/cmd/helpers"
	"GroceryGoApi/cmd/infrastructure/models/common"
	"GroceryGoApi/cmd/infrastructure/models/responses"
)

func mapWoolworthsCategory(source *responses.SpecialsResponse) *common.Category {
	return &common.Category{
		Name: source.Label,
		Url:  source.URL,
		ProductCount: helpers.SumField(source.Facets, func(facets responses.FacetsResponse) int {
			return facets.ProductCount
		}),
	}
}

func MapWoolWoolworthsCategories(source *responses.WoolworthsCategoryResponse) *[]*common.Category {
	l := MapSlicePtr(source.Specials, mapWoolworthsCategory)
	return &l
}

func mapPaknSaveCategory(source *responses.PaknSaveCategoryResponse) *common.Category {
	return &common.Category{
		Name:         source.Name,
		ProductCount: source.ProductCount,
	}
}

func MapWoolPaknSaveCategories(source []responses.PaknSaveCategoryResponse) *[]*common.Category {
	l := MapSlicePtr(source, mapPaknSaveCategory)
	return &l
}

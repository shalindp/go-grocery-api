package requests

import (
	"bytes"
	"encoding/json"
	"fmt"
)

func CreatePaknSaveProductsQueryPayload(category string, page int) *bytes.Buffer {
	storeID := "3404c253-577f-45ca-b301-c98312e46efb"

	payload := map[string]any{
		"algoliaQuery": map[string]any{
			"attributesToHighlight": []string{},
			"attributesToRetrieve": []string{
				"productID", "Type", "sponsored", "category0NI", "category1NI", "category2NI",
			},
			"facets": []string{
				"brand", "category1NI", "onPromotion", "productFacets", "tobacco",
			},
			"filters": fmt.Sprintf(
				`stores:%s AND category0NI:"%s"`,
				storeID,
				category,
			),
			"highlightPostTag":  "__/ais-highlight__",
			"highlightPreTag":   "__ais-highlight__",
			"hitsPerPage":       50,
			"maxValuesPerFacet": 100,
			"page":              0,
			"analyticsTags":     []string{"fs#WEB:mobile"},
		},
		"algoliaFacetQueries": []any{},
		"storeId":             storeID,
		"hitsPerPage":         50,
		"page":                page,
		"sortOrder":           "NI_POPULARITY_ASC",
		"tobaccoQuery":        false,
		"precisionMedia": map[string]any{
			"adDomain":               "CATEGORY_PAGE",
			"adPositions":            []int{4, 8, 12},
			"publishImpressionEvent": false,
			"disableAds":             true,
		},
	}

	body, err := json.Marshal(payload)
	if err != nil {
		fmt.Printf("failed to marshal payload: %v\n", err)
	}

	println("payload: ", string(body))

	return bytes.NewBuffer(body)
}

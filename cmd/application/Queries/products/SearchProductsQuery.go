package products

import (
	"GroceryGoApi/cmd/application/Queries"
	"context"
	"fmt"
	"sort"

	"GroceryGoApi/cmd/application/models/dtos"
	db "GroceryGoApi/cmd/persistence/sqlc-gen"
)

const MinimumFuzzyScore = 60

type SearchProductsQuery struct {
	*Queries.Query
}

type SearchProductsRequest struct {
	Term  string
	Limit int
	Skip  int
}

type SearchProductsResponse struct {
	Products []dtos.ProductDto
}

func (c *SearchProductsQuery) Execute(ctx context.Context, req SearchProductsRequest) (SearchProductsResponse, error) {
	searchTerm := normalizeSearch(req.Term)
	searchTokens := dtos.ProductSearch{}.Tokenize(searchTerm)

	allProducts, err := c.DbContext.GetAllProducts(ctx)
	if err != nil {
		return SearchProductsResponse{}, err
	}

	groupedByBarcode := make(map[string][]db.GetAllProductsRow)
	for _, p := range allProducts {
		barcode := p.Barcode
		groupedByBarcode[barcode] = append(groupedByBarcode[barcode], p)
	}

	var products []dtos.ProductDto
	for _, group := range groupedByBarcode {
		first := group[0]
		productId := fmt.Sprintf("%x", first.ProductID.Bytes)
		barcode := first.Barcode
		imageUrl := first.ImageUrl
		brand := first.Brand
		productName := first.Name

		var storeSkus []dtos.StoreSkuDto
		for _, p := range group {
			storeSkus = append(storeSkus, dtos.StoreSkuDto{
				ProductId: productId,
				StoreSku:  p.StoreSku,
				StoreName: dtos.ToStoreName(p.StoreName),
			})
		}

		score := dtos.ProductSearch{}.CalculateScore(productName, brand, searchTerm, searchTokens)

		if score >= MinimumFuzzyScore {
			products = append(products, dtos.ProductDto{
				ProductId:   productId,
				Barcode:     barcode,
				Name:        productName,
				MaxQuantity: 32,
				ImageUrl:    imageUrl,
				Brand:       brand,
				StoreSkus:   storeSkus,
				Score:       score,
			})
		}
	}

	sort.Slice(products, func(i, j int) bool {
		if products[i].Score != products[j].Score {
			return products[i].Score > products[j].Score
		}
		return len(products[i].Name) < len(products[j].Name)
	})

	if req.Skip > len(products) {
		req.Skip = len(products)
	}
	end := req.Skip + req.Limit
	if end > len(products) {
		end = len(products)
	}

	return SearchProductsResponse{Products: products[req.Skip:end]}, nil
}

func normalizeSearch(input string) string {
	result := make([]rune, 0, len(input))
	for _, ch := range input {
		if (ch >= 'a' && ch <= 'z') || (ch >= '0' && ch <= '9') || ch == ' ' {
			result = append(result, ch)
		}
	}
	return string(result)
}

package infrastructure

import (
	"GroceryGoApi/cmd/infrastructure/mappers"
	"GroceryGoApi/cmd/infrastructure/models/common"
	"GroceryGoApi/cmd/infrastructure/models/responses"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
)

type WoolworthsClient struct {
	supermarketClient SupermarketClient
}

func (receiver *WoolworthsClient) GetSession() {

}

func NewWoolworthsClient(httpClient *http.Client) ISupermarketClient {
	client := &WoolworthsClient{
		supermarketClient: SupermarketClient{
			httpClient: httpClient,
			settings: SupermarketClientSettings{
				DelayBetweenMs: 300,
				BatchSize:      6,
				baseUrl:        "https://www.woolworths.co.nz",
				headers: map[string]string{
					"Content-Type":     "application/json",
					"Accept":           "application/json",
					"User-Agent":       "api-client/1.0",
					"x-requested-with": "OnlineShopping.WebApp",
				},
				cookies: nil,
			},
			jobQueue: make(chan SupermarketRequest, 10000),
		},
	}

	client.supermarketClient.processJobs()
	return client
}

func (receiver *WoolworthsClient) QueueJob(supermarketRequest SupermarketRequest) {
	receiver.supermarketClient.QueueJob(supermarketRequest)
}

func (receiver *WoolworthsClient) GetCategories() *[]*common.SuperMarketCategory {
	url := fmt.Sprintf("%s/api/v1/shell", receiver.supermarketClient.settings.baseUrl)

	req, err := http.NewRequestWithContext(context.Background(), "GET", url, nil)
	receiver.supermarketClient.AddHeaders(req)
	if err != nil {
		_ = fmt.Errorf("failed to create shell request: %w", err)
	}

	var response responses.CategoryResponse
	supermarketRequest := SupermarketRequest{
		Request:      req,
		Result:       make(chan interface{}),
		ResponseType: &response,
	}
	receiver.supermarketClient.QueueJob(supermarketRequest)
	<-supermarketRequest.Result
	woolworthsCategories := supermarketRequest.ResponseType.(*responses.CategoryResponse)

	result := mappers.MapWoolWoolworthsCategoryToSupermarketCategory(woolworthsCategories)
	return result
}

func (receiver *WoolworthsClient) GetProducts() SupermarketRequest {
	categories := receiver.GetCategories()
	var allProducts []responses.ItemResponse
	var pendingRequests []SupermarketRequest

	for _, category := range *categories {
		maxPage := int(math.Ceil(float64(category.ProductCount) / float64(120)))

		page := 1
		for {
			url := fmt.Sprintf("%s/api/v1/products?dasFilter=Department;;%s;false&target=browse&inStockProductsOnly=false&size=120&page=%d",
				receiver.supermarketClient.settings.baseUrl, category.Url, page)

			req, err := http.NewRequestWithContext(context.Background(), "GET", url, nil)
			receiver.supermarketClient.AddHeaders(req)
			if err != nil {
				_ = fmt.Errorf("failed to create responses product request: %w", err)
			}

			var response responses.ProductsResponse
			supermarketRequest := SupermarketRequest{
				Request:      req,
				Result:       make(chan interface{}),
				ResponseType: &response,
			}
			receiver.supermarketClient.QueueJob(supermarketRequest)
			pendingRequests = append(pendingRequests, supermarketRequest)
			println("Fetching products for category: "+category.Name+", page: "+fmt.Sprint(page), " of ", fmt.Sprint(maxPage))

			if page == maxPage {
				break
			}
			page++
		}
	}

	for _, request := range pendingRequests {
		<-request.Result
		woolworthsCategoryProducts := request.ResponseType.(*responses.ProductsResponse)
		allProducts = append(allProducts, woolworthsCategoryProducts.Product.Items...)
	}
	return SupermarketRequest{}
}

func (receiver *WoolworthsClient) CreateSessionForRegion(regionId string) SupermarketRequest {
	const url = "https://www.woolworths.co.nz/api/v1/fulfilment/my/pickup-addresses"

	payload := map[string]string{
		"addressId": regionId,
	}

	body, err := json.Marshal(payload)
	if err != nil {
		_ = fmt.Errorf("failed to marshal session payload: %w", err)
	}

	req, err := http.NewRequestWithContext(context.Background(), "GET", url, bytes.NewBuffer(body))
	receiver.supermarketClient.AddHeaders(req)
	if err != nil {
		_ = fmt.Errorf("failed to create shell request: %w", err)
	}

}

package infrastructure

import (
	"GroceryGoApi/cmd/infrastructure/models/woolworths"
	"context"
	"fmt"
	"net/http"
)

type WoolworthsClient struct {
	supermarketClient SupermarketClient
}

func NewWoolworthsClient(httpClient *http.Client) ISupermarketClient {
	client := &WoolworthsClient{
		supermarketClient: SupermarketClient{
			httpClient: httpClient,
			settings: SupermarketClientSettings{
				DelayBetweenMs: 300,
				BatchSize:      3,
				baseUrl:        "https://www.woolworths.co.nz",
				headers: map[string]string{
					"Content-Type":     "application/json",
					"Accept":           "application/json",
					"User-Agent":       "api-client/1.0",
					"x-requested-with": "OnlineShopping.WebApp",
				},
				cookies: nil,
			},
			jobQueue: make(chan SupermarketRequest, 100),
		},
	}

	client.supermarketClient.processJobs()
	return client
}

func (receiver *WoolworthsClient) QueueJob(supermarketRequest SupermarketRequest) {
	receiver.supermarketClient.QueueJob(supermarketRequest)
}

func (receiver *WoolworthsClient) GetCategories() SupermarketRequest {
	url := fmt.Sprintf("%s/api/v1/shell", receiver.supermarketClient.settings.baseUrl)

	req, err := http.NewRequestWithContext(context.Background(), "GET", url, nil)
	if err != nil {
		_ = fmt.Errorf("failed to create shell request: %w", err)
	}

	receiver.supermarketClient.AddHeaders(req)

	var response woolworths.CategoryResponse
	supermarketRequest := SupermarketRequest{
		Request:      req,
		RawResult:    make(chan []byte),
		Result:       make(chan interface{}),
		ResponseType: &response,
	}
	receiver.supermarketClient.QueueJob(supermarketRequest)
	return supermarketRequest
}

func (receiver *WoolworthsClient) GetProducts() {

}

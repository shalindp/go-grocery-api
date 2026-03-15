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

	"github.com/rs/zerolog"
)

type WoolworthsClient struct {
	supermarketClient SupermarketClient
}

func (receiver *WoolworthsClient) GetSession() {

}

func NewWoolworthsClient(httpClient *http.Client, log *zerolog.Logger) ISupermarketClient {
	client := &WoolworthsClient{
		supermarketClient: SupermarketClient{
			httpClient: httpClient,
			logger:     log,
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
		receiver.supermarketClient.logger.Error().Err(err).Msg("failed to create shell request")
	}

	var response responses.CategoryResponse
	supermarketRequest := SupermarketRequest{
		Request:   req,
		ParseType: &response,
		Result:    make(chan SupermarketResult),
	}
	receiver.supermarketClient.QueueJob(supermarketRequest)
	<-supermarketRequest.Result
	woolworthsCategories := supermarketRequest.ParseType.(*responses.CategoryResponse)

	result := mappers.MapWoolWoolworthsCategoryToSupermarketCategory(woolworthsCategories)
	return result
}

func (receiver *WoolworthsClient) GetProducts() SupermarketRequest {
	receiver.CreateSessionForRegion("480066")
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
				receiver.supermarketClient.logger.Error().Err(err).Msg("failed to create products request")
			}

			var response responses.ProductsResponse
			supermarketRequest := SupermarketRequest{
				Request:   req,
				Result:    make(chan SupermarketResult),
				ParseType: &response,
			}
			receiver.supermarketClient.QueueJob(supermarketRequest)
			pendingRequests = append(pendingRequests, supermarketRequest)
			receiver.supermarketClient.logger.Info().Str("category", category.Name).Int("page", page).Int("maxPage", maxPage).Msg("fetching products")

			if page == maxPage {
				break
			}
			page++
		}
	}

	for _, request := range pendingRequests {
		<-request.Result
		woolworthsCategoryProducts := request.ParseType.(*responses.ProductsResponse)
		allProducts = append(allProducts, woolworthsCategoryProducts.Product.Items...)
	}
	return SupermarketRequest{}
}

func (receiver *WoolworthsClient) CreateSessionForRegion(regionId string) SupermarketRequest {
	url := fmt.Sprintf("%s/api/v1/fulfilment/my/pickup-addresses", receiver.supermarketClient.settings.baseUrl)

	payload := map[string]string{
		"addressId": regionId,
	}
	body, err := json.Marshal(payload)
	if err != nil {
		receiver.supermarketClient.logger.Error().Err(err).Msg("failed to marshal session payload")
	}

	req, err := http.NewRequestWithContext(context.Background(), "PUT", url, bytes.NewBuffer(body))
	receiver.supermarketClient.AddHeaders(req)
	if err != nil {
		receiver.supermarketClient.logger.Error().Err(err).Msg("failed to create session request")
	}

	supermarketRequest := SupermarketRequest{
		Request:   req,
		Result:    make(chan SupermarketResult),
		ParseType: &responses.WoolworthsRegionResponse{},
	}
	receiver.supermarketClient.QueueJob(supermarketRequest)
	response := <-supermarketRequest.Result

	responseValue := response.Value
	responseHeaders := response.HttpResponse.Header
	println(responseValue, responseHeaders)

	return SupermarketRequest{}
}

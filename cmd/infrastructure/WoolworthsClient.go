package infrastructure

import (
	"GroceryGoApi/cmd/helpers"
	"GroceryGoApi/cmd/infrastructure/mappers"
	"GroceryGoApi/cmd/infrastructure/models/common"
	"GroceryGoApi/cmd/infrastructure/models/responses"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"strconv"

	"github.com/ahmetb/go-linq/v4"
	"github.com/rs/zerolog"
)

type WoolworthsClient struct {
	SupermarketClient
}

func (receiver *WoolworthsClient) GetSession() {

}

func NewWoolworthsClient(httpClient *http.Client, log *zerolog.Logger) ISupermarketClient {
	client := &WoolworthsClient{
		SupermarketClient{
			httpClient: httpClient,
			logger:     log,
			settings: SupermarketClientSettings{
				Name:           "Woolworths",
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
			jobQueue:    make(chan *SupermarketRequest, 1000000),
			debugEnable: true,
		},
	}

	client.processJobs()
	return client
}

func (receiver *WoolworthsClient) GetCategories() *[]*common.Category {
	url := fmt.Sprintf("%s/api/v1/shell", receiver.settings.baseUrl)

	req, err := http.NewRequestWithContext(context.Background(), "GET", url, nil)
	receiver.AddHeaders(req)
	if err != nil {
		receiver.logger.Error().Err(err).Msg("failed to create shell requests")
	}

	var response responses.WoolworthsCategoryResponse
	supermarketRequest := &SupermarketRequest{
		Request:   req,
		ParseType: &response,
		Result:    make(chan SupermarketResult),
	}
	receiver.QueueJob(supermarketRequest)
	result := <-supermarketRequest.Result
	woolworthsCategories := result.Value.(*responses.WoolworthsCategoryResponse)

	return mappers.MapWoolWoolworthsCategories(woolworthsCategories)
}

func (receiver *WoolworthsClient) GetProducts() *[]*common.StoreProduct {
	categories := receiver.GetCategories()
	var allProducts []*common.StoreProduct
	var pendingRequests []*SupermarketRequest

	for _, category := range *categories {
		maxPage := int(math.Ceil(float64(category.ProductCount) / float64(120)))

		page := 1
		for {
			url := fmt.Sprintf("%s/api/v1/products?dasFilter=Department;;%s;false&target=browse&inStockProductsOnly=false&size=120&page=%d",
				receiver.settings.baseUrl, category.Url, page)

			req, err := http.NewRequestWithContext(context.Background(), "GET", url, nil)
			receiver.AddHeaders(req)
			if err != nil {
				receiver.logger.Error().Err(err).Msg("failed to create products requests")
			}

			var response responses.WoolworthsProductsResponse
			supermarketRequest := &SupermarketRequest{
				Request:   req,
				Result:    make(chan SupermarketResult),
				ParseType: &response,
			}
			receiver.QueueJob(supermarketRequest)
			pendingRequests = append(pendingRequests, supermarketRequest)
			receiver.logger.Info().Str("Store Name", receiver.settings.Name).Str("category", category.Name).Int("page", page).Int("maxPage", maxPage).Msg("fetching products")

			//if page == maxPage || len(pendingRequests) >= 1 {
			if page == maxPage {
				break
			}
			page++
		}
	}

	for _, request := range pendingRequests {
		result := <-request.Result
		woolworthsCategoryProducts := result.Value.(*responses.WoolworthsProductsResponse)
		linq.FromSlice(woolworthsCategoryProducts.Products.Items).WhereT(func(c responses.WoolworthsItemResponse) bool {
			return c.Type == "Products"
		}).ToSlice(&woolworthsCategoryProducts.Products.Items)

		products := mappers.MapWoolworthsProduct(woolworthsCategoryProducts)
		allProducts = append(allProducts, *products...)
	}

	// save images to disk
	receiver.DownloadProductImages(allProducts, "cmd/presentation/static/product-img", 80)

	// save to db (store-products table)
	return &allProducts
}

func (receiver *WoolworthsClient) GetProductPrice(storeId string, storeSku string) *common.Price {
	session := receiver.createSessionForRegion(storeId)
	aga := &http.Cookie{
		Name:  "aga",
		Value: session.Aga,
	}

	aspNet := &http.Cookie{
		Name:  "ASP.NET_SessionId",
		Value: session.ASPNET,
	}

	url := fmt.Sprintf("%s/api/v1/products/%s", receiver.settings.baseUrl, storeSku)

	req, err := http.NewRequestWithContext(context.Background(), "GET", url, nil)
	if err != nil {
		receiver.logger.Error().Err(err).Msg("failed to create price requests")
	}
	receiver.AddHeaders(req)
	req.AddCookie(aga)
	req.AddCookie(aspNet)

	var response responses.WoolworthsPriceResponse
	supermarketRequest := &SupermarketRequest{
		Request:   req,
		Result:    make(chan SupermarketResult),
		ParseType: &response,
	}
	receiver.QueueJob(supermarketRequest)

	result := <-supermarketRequest.Result
	woolworthsPriceResponse := result.Value.(*responses.WoolworthsPriceResponse)

	if storeId != strconv.Itoa(woolworthsPriceResponse.Context.Fulfillment.StoreId) {
		receiver.logger.Error().Str("requestedStoreId", storeId).Int("responseStoreId", woolworthsPriceResponse.Context.Fulfillment.StoreId).Msg("store id in price response does not match requested store id")
	}

	return mappers.MapWoolworthsPrice(woolworthsPriceResponse, &storeId)
}

func (receiver *WoolworthsClient) SearchProducts(term string, storeId string) *[]*common.StoreProduct {
	session := receiver.createSessionForRegion(storeId)
	aga := &http.Cookie{
		Name:  "aga",
		Value: session.Aga,
	}

	aspNet := &http.Cookie{
		Name:  "ASP.NET_SessionId",
		Value: session.ASPNET,
	}

	url := fmt.Sprintf("%s/api/v1/products?target=search&search=sugar&inStockProductsOnly=false&size=%s", receiver.settings.baseUrl, "48")

	req, err := http.NewRequestWithContext(context.Background(), "GET", url, nil)
	if err != nil {
		receiver.logger.Error().Err(err).Msg("failed to create woolworths search request")
	}
	receiver.AddHeaders(req)
	req.AddCookie(aga)
	req.AddCookie(aspNet)

	var response responses.WoolworthsProductsResponse
	request := &SupermarketRequest{
		Request:   req,
		Result:    make(chan SupermarketResult),
		ParseType: &response,
	}
	receiver.QueueJob(request)

	result := <-request.Result
	productsResponse := result.Value.(*responses.WoolworthsProductsResponse)

	linq.FromSlice(productsResponse.Products.Items).WhereT(func(c responses.WoolworthsItemResponse) bool {
		return c.Type == "Product"
	}).ToSlice(&productsResponse.Products.Items)

	products := mappers.MapWoolworthsProduct(productsResponse)

	return products
}

func (receiver *WoolworthsClient) createSessionForRegion(regionId string) *common.Session {
	url := fmt.Sprintf("%s/api/v1/fulfilment/my/pickup-addresses", receiver.settings.baseUrl)

	payload := map[string]string{
		"addressId": regionId,
	}
	body, err := json.Marshal(payload)
	if err != nil {
		receiver.logger.Error().Err(err).Msg("failed to marshal session payload")
	}

	req, err := http.NewRequestWithContext(context.Background(), "PUT", url, bytes.NewBuffer(body))
	receiver.AddHeaders(req)
	if err != nil {
		receiver.logger.Error().Err(err).Msg("failed to create session requests")
	}

	supermarketRequest := &SupermarketRequest{
		Request:   req,
		Result:    make(chan SupermarketResult),
		ParseType: &responses.WoolworthsRegionResponse{},
	}
	receiver.QueueJob(supermarketRequest)
	result := <-supermarketRequest.Result
	woolworthsRegion := result.Value.(*responses.WoolworthsRegionResponse)

	aga := helpers.Find(result.HttpResponse.Cookies(), func(c *http.Cookie) bool {
		return c.Name == "aga"
	})

	aspnet := helpers.Find(result.HttpResponse.Cookies(), func(c *http.Cookie) bool {
		return c.Name == "ASP.NET_SessionId"
	})

	if aga == nil || aspnet == nil {
		receiver.logger.Error().Msg("failed to find aga or asp.net_SessionId cookie in session response")
		return nil
	}

	return mappers.MapWoolworthsSession(woolworthsRegion, &(*aga).Value, &(*aspnet).Value)
}

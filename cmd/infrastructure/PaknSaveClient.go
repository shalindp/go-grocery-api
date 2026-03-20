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

	"github.com/ahmetb/go-linq/v4"
	"github.com/rs/zerolog"
)

type PaknSaveClient struct {
	SupermarketClient
	accessToken string
}

func (receiver *PaknSaveClient) GetProductPrice(storeId string, storeSKu string) *common.Price {
	//TODO implement me
	panic("implement me")
}

func (receiver *PaknSaveClient) AddHeadersWithAccessToken(httpRequest *http.Request, session *common.Session) {
	receiver.AddHeaders(httpRequest)
	httpRequest.Header.Set("Authorization", fmt.Sprintf("Bearer %s", session.AccessToken))
}

func (receiver *PaknSaveClient) GetSession() {

}

func NewPaknSaveClient(httpClient *http.Client, log *zerolog.Logger) ISupermarketClient {
	client := &PaknSaveClient{
		SupermarketClient{
			httpClient: httpClient,
			logger:     log,
			settings: SupermarketClientSettings{
				DelayBetweenMs: 300,
				BatchSize:      7,
				baseUrl:        "https://www.paknsave.co.nz",
				headers: map[string]string{
					"Content-Type": "application/json",
					"Accept":       "application/json",
					"User-Agent":   "api-client/1.0",
				},
				cookies: nil,
			},
			jobQueue: make(chan SupermarketRequest, 1000000),
		},
		"",
	}

	client.processJobs()
	return client
}

func (receiver *PaknSaveClient) GetCategories() *[]*common.Category {
	session := receiver.createSession()

	url := fmt.Sprintf("%s/v1/edge/store/3404c253-577f-45ca-b301-c98312e46efb/categories", receiver.settings.baseUrl)

	req, err := http.NewRequestWithContext(context.Background(), "GET", url, nil)
	receiver.AddHeadersWithAccessToken(req, session)

	if err != nil {
		receiver.logger.Error().Err(err).Msg("failed to create PaknSave category request")
	}

	var response []responses.PaknSaveCategoryResponse
	request := SupermarketRequest{
		Request:   req,
		ParseType: &response,
		Result:    make(chan SupermarketResult),
	}
	receiver.QueueJob(request)
	result := <-request.Result
	categories := result.Value.(*[]responses.PaknSaveCategoryResponse)

	return mappers.MapWoolPaknSaveCategories(*categories)
}

func (receiver *PaknSaveClient) GetProducts() *[]*common.StoreProduct {
	categories := receiver.GetCategories()
	var allProducts []*common.StoreProduct
	var pendingRequests []SupermarketRequest

	for _, category := range *categories {
		maxPage := int(math.Ceil(float64(category.ProductCount) / float64(120)))

		page := 1
		for {
			url := fmt.Sprintf("%s/api/v1/products?dasFilter=Department;;%s;false&target=browse&inStockProductsOnly=false&size=120&page=%d",
				receiver.settings.baseUrl, category.Url, page)

			req, err := http.NewRequestWithContext(context.Background(), "GET", url, nil)
			receiver.AddHeaders(req)
			if err != nil {
				receiver.logger.Error().Err(err).Msg("failed to create products request")
			}

			var response responses.WoolworthsProductsResponse
			supermarketRequest := SupermarketRequest{
				Request:   req,
				Result:    make(chan SupermarketResult),
				ParseType: &response,
			}
			receiver.QueueJob(supermarketRequest)
			pendingRequests = append(pendingRequests, supermarketRequest)
			receiver.logger.Info().Str("category", category.Name).Int("page", page).Int("maxPage", maxPage).Msg("fetching products")

			if page == maxPage || len(pendingRequests) >= 1 {
				break
			}
			page++
		}
	}

	for _, request := range pendingRequests {
		result := <-request.Result
		woolworthsCategoryProducts := result.Value.(*responses.WoolworthsProductsResponse)
		linq.FromSlice(woolworthsCategoryProducts.Product.Items).WhereT(func(c responses.WoolworthsItemResponse) bool {
			return c.Type == "Product"
		}).ToSlice(&woolworthsCategoryProducts.Product.Items)

		products := mappers.MapWoolworthsProduct(woolworthsCategoryProducts)
		allProducts = append(allProducts, *products...)
	}

	// save images to disk
	receiver.DownloadProductImages(allProducts, "cmd/presentation/static", 80)

	// save to db (store-products table)
	return &allProducts
}

//func (receiver *PaknSaveClient) GetProductPrice(storeId string, storeSku string) *common.Price {
//	session := receiver.createSessionForRegion(storeId)
//	aga := &http.Cookie{
//		Name:  "aga",
//		Value: session.Aga,
//	}
//
//	aspNet := &http.Cookie{
//		Name:  "ASP.NET_SessionId",
//		Value: session.ASPNET,
//	}
//
//	url := fmt.Sprintf("%s/api/v1/products/%s", receiver.settings.baseUrl, storeSku)
//
//	req, err := http.NewRequestWithContext(context.Background(), "GET", url, nil)
//	if err != nil {
//		receiver.logger.Error().Err(err).Msg("failed to create price request")
//	}
//	receiver.AddHeaders(req)
//	req.AddCookie(aga)
//	req.AddCookie(aspNet)
//
//	var response responses.WoolworthsPriceResponse
//	supermarketRequest := SupermarketRequest{
//		Request:   req,
//		Result:    make(chan SupermarketResult),
//		ParseType: &response,
//	}
//	receiver.QueueJob(supermarketRequest)
//
//	result := <-supermarketRequest.Result
//	woolworthsPriceResponse := result.Value.(*responses.WoolworthsPriceResponse)
//
//	if storeId != strconv.Itoa(woolworthsPriceResponse.Context.Fulfillment.StoreId) {
//		receiver.logger.Error().Str("requestedStoreId", storeId).Int("responseStoreId", woolworthsPriceResponse.Context.Fulfillment.StoreId).Msg("store id in price response does not match requested store id")
//	}
//
//	return mappers.MapWoolworthsPrice(woolworthsPriceResponse, &storeId)
//}

func (receiver *PaknSaveClient) createSession() *common.Session {
	url := fmt.Sprintf("%s/api/user/get-current-user", receiver.settings.baseUrl)

	payload := map[string]string{
		"fingerprintGuest": "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/144.0.0.0 Safari/537.36",
		"fingerprintUser":  "uoiensoawdmadojopwjweewdawdawdaw",
	}
	body, err := json.Marshal(payload)
	if err != nil {
		receiver.logger.Error().Err(err).Msg("failed to marshal PaknSave session payload")
	}

	req, err := http.NewRequestWithContext(context.Background(), "POST", url, bytes.NewBuffer(body))
	receiver.AddHeaders(req)

	var response responses.PaknSaveSessionResponse
	request := SupermarketRequest{
		Request:   req,
		Result:    make(chan SupermarketResult),
		ParseType: &response,
	}
	receiver.QueueJob(request)

	result := <-request.Result
	sessionResponse := result.Value.(*responses.PaknSaveSessionResponse)
	return &common.Session{AccessToken: sessionResponse.AccessToken}
}

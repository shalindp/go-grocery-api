package infrastructure

import (
	"GroceryGoApi/cmd/infrastructure/mappers"
	"GroceryGoApi/cmd/infrastructure/models/common"
	"GroceryGoApi/cmd/infrastructure/models/requests"
	"GroceryGoApi/cmd/infrastructure/models/responses"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/rs/zerolog"
)

type PaknSaveClient struct {
	SupermarketClient
	accessToken string
}

func (receiver *PaknSaveClient) SearchProducts(term string, storeId string) *[]*common.StoreProduct {
	//TODO implement me
	panic("implement me")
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
				Name:           "PaknSave",
				DelayBetweenMs: 300,
				BatchSize:      50,
				baseUrl:        "https://api-prod.paknsave.co.nz/v1/edge/",
				headers: map[string]string{
					"Content-Type": "application/json",
					"Accept":       "application/json",
					"User-Agent":   "api-client/1.0",
				},
				cookies: nil,
			},
			jobQueue:    make(chan *SupermarketRequest, 100000),
			debugEnable: true,
		},
		"",
	}

	client.processJobs()
	return client
}

func (receiver *PaknSaveClient) GetCategories() *[]*common.Category {
	session := receiver.createSession()

	url := fmt.Sprintf("%sstore/3404c253-577f-45ca-b301-c98312e46efb/categories", receiver.settings.baseUrl)

	req, err := http.NewRequestWithContext(context.Background(), "GET", url, nil)
	receiver.AddHeadersWithAccessToken(req, session)

	if err != nil {
		receiver.logger.Error().Err(err).Msg("failed to create PaknSave category requests")
	}

	var response []responses.PaknSaveCategoryResponse
	request := &SupermarketRequest{
		Request:   req,
		ParseType: &response,
		Result:    make(chan SupermarketResult),
	}
	receiver.QueueJob(request)
	result := <-request.Result
	categories := result.Value.(*[]responses.PaknSaveCategoryResponse)

	var productRequests []*SupermarketRequest
	for i := range *categories {
		request := receiver.createProductsRequest(session, &(*categories)[i].Name, 0, 0)
		productRequests = append(productRequests, request)
	}

	for i, req := range productRequests {
		response := <-req.Result
		products := response.Value.(*responses.PaknSaveProductsResponse)
		(*categories)[i].ProductCount = products.MaxPages
	}

	return mappers.MapWoolPaknSaveCategories(*categories)
}

func (receiver *PaknSaveClient) GetProducts() *[]*common.StoreProduct {
	categories := receiver.GetCategories()

	//@todo: remove
	session := receiver.createSession()

	var allProducts []*common.StoreProduct
	var parsedPaknSaveProducts []responses.PaknSaveProductResponse
	var pendingRequests []*SupermarketRequest

	for _, category := range *categories {
		maxPages := category.ProductCount
		page := 0
		for {
			nextRequest := receiver.createProductsRequest(session, &category.Name, page, maxPages)
			pendingRequests = append(pendingRequests, nextRequest)

			//if page == maxPage || len(pendingRequests) >= 1 {
			if page == maxPages {
				break
			}

			page++

		}
		receiver.logger.Info().Str("Store Name", receiver.settings.Name).Str("category", category.Name).Int("page", page).Int("maxPage", maxPages).Msg("fetching products")
	}

	for _, request := range pendingRequests {
		result := <-request.Result
		paknSaveProducts := receiver.addProductResponse(session, result, &allProducts)
		parsedPaknSaveProducts = append(parsedPaknSaveProducts, paknSaveProducts.Products...)
	}

	receiver.populateProductDetails(session, &parsedPaknSaveProducts, &allProducts)

	// save images to disk
	receiver.DownloadProductImages(allProducts, "cmd/presentation/static/product-img", 80)

	// save to db (store-products table)
	return &allProducts
}

func (receiver *PaknSaveClient) populateProductDetails(session *common.Session, paknSaveProducts *[]responses.PaknSaveProductResponse, allProducts *[]*common.StoreProduct) {

	var productDetailedRequest []*SupermarketRequest

	for _, product := range *paknSaveProducts {
		url := fmt.Sprintf("%sstore/3404c253-577f-45ca-b301-c98312e46efb/product/%s",
			receiver.settings.baseUrl, product.ProductId)
		httpReq, err := http.NewRequestWithContext(context.Background(), "GET", url, nil)
		receiver.AddHeadersWithAccessToken(httpReq, session)
		if err != nil {
			receiver.logger.Error().Err(err).Msg("failed to create products productDetailedRequest")
		}

		supermarketRequest := &SupermarketRequest{
			Request:   httpReq,
			Result:    make(chan SupermarketResult),
			ParseType: &responses.PaknSaveProductDetailsResponse{},
		}
		receiver.QueueJob(supermarketRequest)

		productDetailedRequest = append(productDetailedRequest, supermarketRequest)
	}

	for i, request := range productDetailedRequest {
		result := <-request.Result
		productDetails := result.Value.(*responses.PaknSaveProductDetailsResponse)
		(*allProducts)[i].Barcode = productDetails.Sku
	}
}

func (receiver *PaknSaveClient) addProductResponse(session *common.Session, result SupermarketResult, allProducts *[]*common.StoreProduct) (parsedPaknSaveProducts *responses.PaknSaveProductsResponse) {
	paknSaveProducts := result.Value.(*responses.PaknSaveProductsResponse)
	products := mappers.MapPaknSaveProducts(paknSaveProducts)
	*allProducts = append(*allProducts, *products...)
	return paknSaveProducts
}

func (receiver *PaknSaveClient) createProductsRequest(session *common.Session, category *string, page int, maxPage int) *SupermarketRequest {
	url := fmt.Sprintf("%ssearch/paginated/products",
		receiver.settings.baseUrl)

	body := requests.CreatePaknSaveProductsQueryPayload(*category, page)
	req, err := http.NewRequestWithContext(context.Background(), "POST", url, body)
	receiver.AddHeadersWithAccessToken(req, session)
	if err != nil {
		receiver.logger.Error().Err(err).Msg("failed to create products requests")
	}

	var response responses.PaknSaveProductsResponse
	supermarketRequest := &SupermarketRequest{
		Request:   req,
		Result:    make(chan SupermarketResult),
		ParseType: &response,
	}
	receiver.QueueJob(supermarketRequest)
	//receiver.logger.Info().Str("category", category).Int("page", page).Int("maxPage", maxPage).Msg("fetching products")

	return supermarketRequest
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
//		receiver.logger.Error().Err(err).Msg("failed to create price requests")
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
	url := "https://www.paknsave.co.nz/api/user/get-current-user"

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
	request := &SupermarketRequest{
		Request:   req,
		Result:    make(chan SupermarketResult),
		ParseType: &response,
	}
	receiver.QueueJob(request)

	result := <-request.Result
	sessionResponse := result.Value.(*responses.PaknSaveSessionResponse)
	return &common.Session{AccessToken: sessionResponse.AccessToken}
}

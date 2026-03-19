package responses

type WoolworthsProductsResponse struct {
	Product WoolworthsProductResponse `json:"products"`
}

type WoolworthsProductResponse struct {
	Items []WoolworthsItemResponse `json:"items"`
}

type WoolworthsItemResponse struct {
	Type string `json:"type"`
	Name string `json:"name"`
}

package responses

type WoolworthsProductsResponse struct {
	Products WoolworthsProductResponse `json:"products"`
}

type WoolworthsProductResponse struct {
	Items []WoolworthsItemResponse `json:"items"`
}

type WoolworthsItemResponse struct {
	Type     string                          `json:"type"`
	Name     string                          `json:"name"`
	Barcode  string                          `json:"barcode"`
	Brand    string                          `json:"brand"`
	ImageUrl WoolworthsProductImagesResponse `json:"images"`
	Sku      string                          `json:"sku"`
}

type WoolworthsProductImagesResponse struct {
	Big   string `json:"big"`
	Small string `json:"small"`
}

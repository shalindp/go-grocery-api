package responses

type PaknSaveProductsResponse struct {
	Products []PaknSaveProductResponse `json:"products"`
	MaxPages int                       `json:"totalPages"`
}

type PaknSaveProductResponse struct {
	ProductId string `json:"productId"`
	Name      string `json:"name"`
	Brand     string `json:"brand"`
	Sku       string `json:"sku"`
}

type PaknSaveProductDetailsResponse struct {
	ProductId string `json:"productId"`
	Sku       string `json:"sku"`
}

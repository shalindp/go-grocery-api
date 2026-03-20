package responses

type PaknSaveProductsResponse struct {
	Products []PaknSaveProductResponse `json:"products"`
	MaxPages int                       `json:"totalPages"`
}

type PaknSaveProductResponse struct {
	Name  string `json:"name"`
	Brand string `json:"brand"`
	Sku   string `json:"sku"`
}

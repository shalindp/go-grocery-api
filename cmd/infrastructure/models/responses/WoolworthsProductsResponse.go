package responses

type ProductsResponse struct {
	Product ProductResponse `json:"products"`
}

type ProductResponse struct {
	Items []ItemResponse `json:"items"`
}

type ItemResponse struct {
	Type string `json:"type"`
	Name string `json:"name"`
}

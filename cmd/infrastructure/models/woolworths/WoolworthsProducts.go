package woolworths

type ProductsResponse struct {
	Product Product `json:"products"`
}

type Product struct {
	Items []Item `json:"items"`
}

type Item struct {
	Type string `json:"type"`
	Name string `json:"name"`
}

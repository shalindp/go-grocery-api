package responses

type WoolworthsPriceResponse struct {
	Price   priceResponse   `json:"Price"`
	Tags    []tagResponse   `json:"ProductTags"`
	Context ContextResponse `json:"Context"`
}

type priceResponse struct {
	Price     float32 `json:"OriginalPrice"`
	SalePrice float32 `json:"SalePrice"`
}

type tagResponse struct {
	Address string `json:"address"`
}

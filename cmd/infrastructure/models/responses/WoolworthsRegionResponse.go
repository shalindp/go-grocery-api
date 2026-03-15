package responses

type WoolworthsRegionResponse struct {
	Context contextResponse `json:"Context"`
}

type contextResponse struct {
	Fulfillment fulfillmentResponse `json:"fulfilment"`
}

type fulfillmentResponse struct {
	Address string `json:"address"`
}

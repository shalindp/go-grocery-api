package responses

type WoolworthsRegionResponse struct {
	Context ContextResponse `json:"Context"`
}

type ContextResponse struct {
	Fulfillment fulfillmentResponse `json:"fulfilment"`
}

type fulfillmentResponse struct {
	Address string `json:"address"`
	StoreId int    `json:"pickupAddressId"`
}

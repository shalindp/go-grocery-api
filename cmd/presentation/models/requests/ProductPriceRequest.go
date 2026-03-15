package requests

type ProductPriceRequest struct {
	StoreId  string `json:"storeId" validate:"required"`
	StoreSku string `json:"storeSku" validate:"required"`
}

package common

type Price struct {
	Price       float32
	MultiBuy    []MultiBuy
	StoreName   string
	StoreId     string
	StoreRegion string
}
type MultiBuy struct {
	RequiredQuantity int
	AtPrice          float32
}

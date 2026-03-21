package products

import (
	"GroceryGoApi/cmd/application/Commands"
	"GroceryGoApi/cmd/infrastructure/models/common"
	db "GroceryGoApi/cmd/persistence/sqlc-gen"
	"sync"

	"github.com/ahmetb/go-linq/v4"
	"github.com/samber/lo"
)

type SyncStoreProductsCommand struct {
	Commands.Command
}

func WhenAll[T any](fns ...func() T) []T {
	var wg sync.WaitGroup
	results := make([]T, len(fns))

	wg.Add(len(fns))

	for i, fn := range fns {
		go func(i int, fn func() T) {
			defer wg.Done()
			results[i] = fn()
		}(i, fn)
	}

	wg.Wait()
	return results
}

func (c *SyncStoreProductsCommand) Execute() bool {
	c.DbContext.WithTransaction(func(q *db.Queries) error {

		println("Syncing store products...")

		woolworthsProducts := c.WoolworthsClient.GetProducts()
		paknSaveProducts := c.PaknSaveClient.GetProducts()

		allProducts := append(*woolworthsProducts, *paknSaveProducts...)

		// here we need to call db /update or instert..
		//groupedByStoreNames := lo.GroupByMap(allProducts, func(c *common.StoreProduct) (string, string) { return c.StoreName, c.Sku })
		//
		//println(groupedByStoreNames)
		//
		//x := linq.FromSlice(*woolworthsProducts).GroupByT(
		//	func(c *common.StoreProduct) string { return c.StoreName },
		//	func(c *common.StoreProduct) *common.StoreProduct { return c },
		//)
		//
		//x.GroupByT(
		//	func(c *common.StoreProduct) string { return c.StoreName },
		//	func(c *common.StoreProduct) *common.StoreProduct { return c },
		//)
		//
		//for _, p := range *requests {
		//
		//}
		//
		//q.GetStoreProducts()
		//
		//q.GetStoreProducts()

		//var l []db.CreateStoreProductsParams
		//
		//linq.FromSlice(*requests).SelectT(func(c *common.StoreProduct) *db.CreateStoreProductsParams {
		//	params := db.CreateStoreProductsParams{
		//		StoreName:   c.StoreName,
		//		Barcode:     c.Barcode,
		//		StoreSku:    c.Sku,
		//		Name:        c.Name,
		//		Brand:       pgtype.Text{},
		//		ImageUrl:    c.Brand,
		//		UnitAndSize: pgtype.Text{},
		//		MaxQuantity: pgtype.Float8{},
		//	}
		//
		//	return &params
		//}).ToSlice(&l)
		//
		//a, err := q.CreateStoreProducts(c.DbContext, l)
		//if err != nil {
		//	return err
		//}
		//
		//println(a)

		return nil
	})

	results := WhenAll(c.WoolworthsClient.GetProducts, c.PaknSaveClient.GetProducts)

	println(len(results))

	return true
}

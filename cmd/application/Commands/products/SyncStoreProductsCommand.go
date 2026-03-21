package products

import (
	"GroceryGoApi/cmd/application/Commands"
	db "GroceryGoApi/cmd/persistence/sqlc-gen"
	"sync"

	"github.com/jackc/pgx/v5/pgtype"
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
	woolworthsProducts := c.WoolworthsClient.GetProducts()
	paknSaveProducts := c.PaknSaveClient.GetProducts()

	allProducts := append(*woolworthsProducts, *paknSaveProducts...)

	println("Syncing", len(allProducts), "store products...")

	if err := c.DbContext.WithTransaction(func(q *db.Queries) error {
		for _, p := range allProducts {

			if p.Sku == "" || p.StoreName == "" {
				println("Skipping product with missing SKU, barcode, or store name:", p.Name)
				break
			}
			err := q.UpsertStoreProduct(c.DbContext, db.UpsertStoreProductParams{
				StoreName:   p.StoreName,
				Barcode:     p.Barcode,
				StoreSku:    p.Sku,
				Name:        p.Name,
				Brand:       pgtype.Text{String: p.Brand, Valid: p.Brand != ""},
				ImageUrl:    p.ImgUrl,
				UnitAndSize: pgtype.Text{String: "", Valid: false},
				MaxQuantity: pgtype.Float8{Float64: 0, Valid: true},
			})
			if err != nil {
				return err
			}
		}

		println("Upserted", len(allProducts), "products")
		return nil
	}); err != nil {
		println("Transaction failed:", err)
		return false
	}

	return true
}

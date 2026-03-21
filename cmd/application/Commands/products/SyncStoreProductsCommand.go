package products

import (
	"GroceryGoApi/cmd/application/Commands"
	"GroceryGoApi/cmd/infrastructure/models/common"
	db "GroceryGoApi/cmd/persistence/sqlc-gen"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/samber/lo"
)

type SyncStoreProductsCommand struct {
	Commands.Command
}

func (c *SyncStoreProductsCommand) Execute() bool {
	woolworthsProducts := c.WoolworthsClient.GetProducts()
	paknSaveProducts := c.PaknSaveClient.GetProducts()

	allProducts := append(*woolworthsProducts, *paknSaveProducts...)
	allProducts = lo.UniqBy(allProducts, func(p *common.StoreProduct) string {
		return p.StoreName + p.Sku
	})

	c.Info().Int("products", len(allProducts)).Msg("All products to sync")

	if err := c.DbContext.WithTransaction(func(q *db.Queries) error {
		for _, p := range allProducts {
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

		return nil
	}); err != nil {
		c.Error().Err(err).Msg("Sync products failed")
		return false
	}

	return true
}

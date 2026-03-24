package products

import (
	"GroceryGoApi/cmd/application/Commands"
	"GroceryGoApi/cmd/infrastructure/models/common"
	db "GroceryGoApi/cmd/persistence/sqlc-gen"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/samber/lo"
)

type SyncStoreProductsCommand struct {
	*Commands.Command
}

func (c *SyncStoreProductsCommand) Execute() bool {
	woolworthsProducts := c.WoolworthsClient.GetProducts()
	paknSaveProducts := c.PaknSaveClient.GetProducts()

	allProducts := append(*woolworthsProducts, *paknSaveProducts...)

	c.Info().Int("products", len(allProducts)).Msg("Products to sync...")

	// Ensure all products have a barcode and brand, if not assign a default value
	for _, product := range allProducts {
		if product.Barcode == "" {
			product.Barcode = "NO_BARCODE_" + product.Sku
		}
		if product.Brand == "" {
			product.Brand = "NO_BRAND"
		}
	}

	allProducts = lo.UniqBy(allProducts, func(p *common.StoreProduct) string {
		return p.StoreName + p.Sku
	})

	if err := c.DbContext.WithTransaction(func(q *db.Queries) error {
		if err := q.DeleteAllProductStoreProducts(c.DbContext); err != nil {
			c.Error().Err(err).Msg("failed to delete product store products")
			return err
		}

		if err := q.DeleteAllProducts(c.DbContext); err != nil {
			c.Error().Err(err).Msg("failed to delete products")
			return err
		}

		for _, p := range allProducts {
			err := q.UpsertStoreProduct(c.DbContext, db.UpsertStoreProductParams{
				StoreName:   p.StoreName,
				Barcode:     p.Barcode,
				StoreSku:    p.Sku,
				Name:        p.Name,
				Brand:       pgtype.Text{String: p.Brand, Valid: true},
				ImageUrl:    p.ImgUrl,
				UnitAndSize: pgtype.Text{String: "", Valid: false},
				MaxQuantity: pgtype.Float8{Float64: 0, Valid: true},
			})
			if err != nil {
				return err
			}
		}

		groupedByBarcode := lo.GroupBy(allProducts, func(p *common.StoreProduct) string {
			return p.Barcode
		})

		var productCount int
		for _, products := range groupedByBarcode {
			product := products[0]
			imageUrl := "static/" + product.Barcode + ".webp"
			_, err := q.CreateProductWithJunction(c.DbContext, db.CreateProductWithJunctionParams{
				Barcode:     product.Barcode,
				Brand:       product.Brand,
				Name:        product.Name,
				ImageUrl:    imageUrl,
				UnitAndSize: pgtype.Text{String: "", Valid: false},
				MaxQuantity: pgtype.Float8{Float64: 0, Valid: true},
			})
			if err != nil {
				c.Error().Err(err).Str("barcode", product.Barcode).Msg("Failed to insert into product table")
				return err
			}
			productCount++
		}

		c.Info().Int("products", productCount).Msg("Inserted into product table")
		return nil
	}); err != nil {
		c.Error().Err(err).Msg("Sync products failed")
		return false
	}

	return true
}

package products

import (
	"GroceryGoApi/cmd/application/Commands"
	"GroceryGoApi/cmd/infrastructure/models/common"
	db "GroceryGoApi/cmd/persistence/sqlc-gen"

	"github.com/ahmetb/go-linq/v4"
	"github.com/jackc/pgx/v5/pgtype"
)

type UpsertStoreProductsCommand struct {
	Commands.Command
}

func (c *UpsertStoreProductsCommand) Execute(request *[]*common.StoreProduct) bool {
	err := c.DbContext.WithTransaction(func(q *db.Queries) error {
		var l []db.CreateStoreProductsParams

		linq.FromSlice(*request).SelectT(func(c *common.StoreProduct) *db.CreateStoreProductsParams {
			params := db.CreateStoreProductsParams{
				StoreName:   c.StoreName,
				Barcode:     c.Barcode,
				StoreSku:    c.Sku,
				Name:        c.Name,
				Brand:       pgtype.Text{},
				ImageUrl:    c.Brand,
				UnitAndSize: pgtype.Text{},
				MaxQuantity: pgtype.Float8{},
			}

			return &params
		}).ToSlice(&l)

		a, err := q.CreateStoreProducts(c.DbContext, l)
		if err != nil {
			return err
		}

		println(a)

		return nil
	})

	if err != nil {
		return false
	}

	return true
}

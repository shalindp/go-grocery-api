package persistence

import (
	"GroceryGoApi/cmd/logger"
	db "GroceryGoApi/cmd/persistence/sqlc-gen"
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type DbContext struct {
	*db.Queries
	*pgxpool.Pool
	context.Context
}

func (c *DbContext) WithTransaction(fn func(q *db.Queries) error) error {
	tx, err := c.Pool.Begin(c.Context)
	if err != nil {
		return err
	}

	qtx := c.Queries.WithTx(tx)

	if err := fn(qtx); err != nil {
		tx.Rollback(c.Context)
		return err
	}

	return tx.Commit(c.Context)
}

func NewPersistenceModule() *DbContext {
	ctx := context.Background()

	pool, err := pgxpool.New(ctx, "postgres://postgres:admin@localhost:5432/grocery")
	if err != nil {
		logger.Log.Error().Err(err).Msg("failed to connect to database")
	}

	dbContext := db.New(pool)

	return &DbContext{
		dbContext,
		pool,
		ctx,
	}
}

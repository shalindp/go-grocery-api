package Queries

import (
	"GroceryGoApi/cmd/infrastructure"
	"GroceryGoApi/cmd/persistence"

	"github.com/rs/zerolog"
)

type Query struct {
	DbContext        *persistence.DbContext
	WoolworthsClient infrastructure.ISupermarketClient
	PaknSaveClient   infrastructure.ISupermarketClient
	*zerolog.Logger
}

type IQuery[TReq any, TResp any] interface {
	Execute(req TReq) TResp
}

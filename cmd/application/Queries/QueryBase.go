package Queries

import (
	"GroceryGoApi/cmd/persistence"
)

type Query struct {
	DbContext *persistence.DbContext
}

type IQuery[TReq any, TResp any] interface {
	Execute(req TReq) TResp
}

package Commands

import (
	"GroceryGoApi/cmd/infrastructure"
	"GroceryGoApi/cmd/persistence"
)

type Command struct {
	DbContext        *persistence.DbContext
	WoolworthsClient infrastructure.ISupermarketClient
	PaknSaveClient   infrastructure.ISupermarketClient
}

type ICommand[TReq any, TResp any] interface {
	Execute(req TReq) TResp
}

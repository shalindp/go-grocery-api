package Commands

import (
	"GroceryGoApi/cmd/infrastructure"
	"GroceryGoApi/cmd/persistence"

	"github.com/rs/zerolog"
)

type Command struct {
	DbContext        *persistence.DbContext
	WoolworthsClient infrastructure.ISupermarketClient
	PaknSaveClient   infrastructure.ISupermarketClient
	*zerolog.Logger
}

type ICommand[TReq any, TResp any] interface {
	Execute(req TReq) TResp
}

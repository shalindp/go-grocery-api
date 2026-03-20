package Commands

import (
	"GroceryGoApi/cmd/persistence"
)

type Command struct {
	DbContext *persistence.DbContext
}

type ICommand[TReq any, TResp any] interface {
	Execute(req TReq) TResp
}

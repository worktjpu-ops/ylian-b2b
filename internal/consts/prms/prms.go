package prms

import "yinglianai.com/internal/model"

const (
	RoleKeyAdmin    = "Admin"
	RoleKeyPurchase = "Purchase"
	RoleKeyCook     = "Cook"
	RoleKeyFinance  = "Finance"
	RoleKeyClerk    = "Clerk"
)
const (
	C model.AuthActEnum = "c"
	U model.AuthActEnum = "u"
	R model.AuthActEnum = "r"
	D model.AuthActEnum = "d"

	ALL   model.AuthActEnum = "all"   // 所有资产
	Scope model.AuthActEnum = "scope" // 指定资产
)

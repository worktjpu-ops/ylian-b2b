package shop

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/utility/core/ml"
)

type FavoritesItemAdd struct {
	ItemId uint64 `json:"item_id" v:"required#请输入商品编号"            ` // 商品编号
}
type FavoritesItemEditReq struct {
	g.Meta `path:"/shop/favoritesItem/edit" tags:"收藏" method:"post" summary:"收藏编辑接口"`

	FavoritesItemAdd
}

type FavoritesItemEditRes struct {
	FavoritesItemId uint `json:"favorites_item_id"   ` // 收藏编号
}

type FavoritesItemAddReq struct {
	g.Meta `path:"/shop/favoritesItem/add" tags:"收藏" method:"post" summary:"收藏编辑接口"`

	FavoritesItemAdd
}

type FavoritesItemAddRes struct {
	FavoritesItemId uint `json:"favorites_item_id"   ` // 收藏编号
}

type FavoritesItemRemoveReq struct {
	g.Meta `path:"/shop/favoritesItem/remove" tags:"收藏" method:"post" summary:"收藏删除接口"`
	ItemId uint64 `json:"item_id" v:"required#请输入商品编号"            ` // 商品编号
}

type FavoritesItemRemoveRes struct {
}

type FavoritesItemListReq struct {
	g.Meta `path:"/shop/favoritesItem/list" tags:"收藏" method:"get" summary:"收藏列表接口"`
	ml.BaseList

	UserId uint   `json:"user_id"             ` // 用户编号
	ItemId uint64 `json:"item_id"             ` // 商品编号
}

type FavoritesItemListRes struct {
	Items   interface{} `json:"items"    dc:"分页数据内容"`
	Page    int         `json:"page"`    // 分页号码
	Total   int         `json:"total"`   // 总页数
	Records int         `json:"records"` // 数据总数
	Size    int         `json:"size"`    // 单页数量
}
type FavoritesItemListsReq struct {
	g.Meta `path:"/shop/favoritesItem/lists" tags:"收藏" method:"get" summary:"收藏列表接口"`
	ml.BaseList

	UserId uint `json:"user_id" `
}

type FavoritesItemListsRes struct {
	Items   interface{} `json:"items"    dc:"分页数据内容"`
	Page    int         `json:"page"`    // 分页号码
	Total   int         `json:"total"`   // 总页数
	Records int         `json:"records"` // 数据总数
	Size    int         `json:"size"`    // 单页数量
}

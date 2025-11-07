package shop

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model"
)

// start fo front

type FavoritesSellerAdd struct {
	ItemId uint64 `json:"item_id" v:"required#请输入店铺编号"            ` // 店铺编号
}
type FavoritesSellerEditReq struct {
	g.Meta `path:"/shop/favoritesSeller/edit" tags:"收藏供应商" method:"post" summary:"收藏供应商编辑接口"  auth:"res:BuyerFavorite:u"`

	StoreId uint `json:"store_id"          v:"required#请输入店铺编号"           ` // 店铺编号
}

type FavoritesSellerEditRes struct{}

type FavoritesSellerAddReq struct {
	g.Meta `path:"/shop/favoritesSeller/add" tags:"收藏供应商" method:"post" summary:"收藏供应商编辑接口"  auth:"res:BuyerFavorite:c"`

	StoreId uint `json:"store_id"          v:"required#请输入店铺编号"           ` // 店铺编号
}

type FavoritesSellerAddRes struct{}

type FavoritesSellerRemoveReq struct {
	g.Meta `path:"/shop/favoritesSeller/remove" tags:"收藏供应商" method:"post" summary:"收藏供应商删除接口"  auth:"res:BuyerFavorite:d"`
	Ids    []uint64 `json:"ids" v:"required#请输入店铺编号"            ` // 店铺编号
}

type FavoritesSellerRemoveRes struct {
}

type FavoritesSellerListReq struct {
	g.Meta `path:"/shop/favoritesSeller/list" tags:"收藏供应商" method:"get" summary:"收藏供应商列表接口"  auth:"res:BuyerFavorite:r"`

	model.PaginationInput
	Sort string `json:"sort"  d:"desc"        v:"in:desc,asc"   dc:"排序条件"`
	Sidx string `json:"sidx"  d:"favorite_num"  v:"in:favorite_num" dc:"排序字段"`
}

type FavoritesSellerListRes struct {
	Items   interface{} `json:"items"    dc:"分页数据内容"`
	Page    int         `json:"page"`    // 分页号码
	Total   int         `json:"total"`   // 总页数
	Records int         `json:"records"` // 数据总数
	Size    int         `json:"size"`    // 单页数量
}

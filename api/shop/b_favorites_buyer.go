package shop

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model"
)

// start fo front

type FavoritesBuyerAdd struct {
	ItemId uint64 `json:"item_id" v:"required#请输入店铺编号"            ` // 店铺编号
}
type FavoritesBuyerEditReq struct {
	g.Meta `path:"/shop/favoritesBuyer/edit" tags:"收藏采购商" method:"post" summary:"收藏采购商编辑接口"  auth:"res:BuyerFavorite:u"`

	StoreId uint `json:"store_id"          v:"required#请输入店铺编号"           ` // 店铺编号
}

type FavoritesBuyerEditRes struct{}

type FavoritesBuyerAddReq struct {
	g.Meta `path:"/shop/favoritesBuyer/add" tags:"收藏采购商" method:"post" summary:"收藏采购商编辑接口"  auth:"res:BuyerFavorite:c"`

	StoreId uint `json:"store_id"          v:"required#请输入店铺编号"           ` // 店铺编号
}

type FavoritesBuyerAddRes struct{}

type FavoritesBuyerRemoveReq struct {
	g.Meta `path:"/shop/favoritesBuyer/remove" tags:"收藏采购商" method:"post" summary:"收藏采购商删除接口"  auth:"res:BuyerFavorite:d"`
	Ids    []uint64 `json:"ids" v:"required#请输入店铺编号"            ` // 店铺编号
}

type FavoritesBuyerRemoveRes struct {
}

// ---------------------------------------------------------------------------------------------------------------------
// 关注的采购商列表
// ---------------------------------------------------------------------------------------------------------------------

type FavoritesBuyerListReq struct {
	g.Meta `path:"/shop/favoritesBuyer/list" tags:"收藏采购商" method:"get" summary:"收藏采购商列表接口"  auth:"res:BuyerFavorite:r"`

	model.PaginationInput
	Sort string `json:"sort"  d:"desc"        v:"in:desc,asc"   dc:"排序条件"`
	Sidx string `json:"sidx"  d:"favorite_num"  v:"in:favorite_num" dc:"排序字段"`
}

type FavoritesBuyerListRes struct {
	Items   interface{} `json:"items"    dc:"分页数据内容"`
	Page    int         `json:"page"`    // 分页号码
	Total   int         `json:"total"`   // 总页数
	Records int         `json:"records"` // 数据总数
	Size    int         `json:"size"`    // 单页数量
}

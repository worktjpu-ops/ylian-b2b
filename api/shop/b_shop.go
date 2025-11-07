package shop

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model"
)

// ---------------------------------------------------------------------------------------------------------------------
// 搜索全局采购商列表
// ---------------------------------------------------------------------------------------------------------------------

type BuyerSearchSellerListReq struct {
	g.Meta `path:"/shop/seller/list" tags:"店铺" method:"get" summary:"搜索供应商列表接口"  auth:"res:BuyerProduct:r"`

	model.PaginationInput
	Sort string `json:"sort"  d:"asc"           v:"in:desc,asc"   dc:"排序条件"`
	Sidx string `json:"sidx"  d:"created_at"    v:"in:created_at" dc:"排序字段"`
	model.TimeRange

	Search         string `json:"search"    v:"y_search"`
	IsHideCustomer bool   `json:"is_hide_customer"`
}

type BuyerSearchSellerListRes model.GlobalCoStoreListOutput

// ---------------------------------------------------------------------------------------------------------------------
// 搜索合作供应商列表
// ---------------------------------------------------------------------------------------------------------------------

type BuyerSearchCSellerListReq struct {
	g.Meta `path:"/shop/seller/search" tags:"店铺" method:"get" summary:"搜索合作供应商列表接口"  auth:"res:BuyerProduct:r"`

	model.PaginationInput
	Sort string `json:"sort"  d:"desc"          v:"in:desc,asc"   dc:"排序条件"`
	Sidx string `json:"sidx"  d:"favorite_num"  v:"in:favorite_num,created_at" dc:"排序字段"`
	model.TimeRange

	Search string `json:"search"    v:"y_search"`
}

type BuyerSearchCSellerListRes struct {
	Items   interface{} `json:"items"    dc:"分页数据内容"`
	Page    int         `json:"page"`    // 分页号码
	Total   int         `json:"total"`   // 总页数
	Records int         `json:"records"` // 数据总数
	Size    int         `json:"size"`    // 单页数量
}

// ---------------------------------------------------------------------------------------------------------------------
// 推荐供应商列表
// ---------------------------------------------------------------------------------------------------------------------

type BuyerRecommendSellerListReq struct {
	g.Meta `path:"/shop/seller/recommend" tags:"店铺" method:"get" summary:"推荐供应商列表接口"  auth:"res:BuyerFavorite:r"`

	model.PaginationInput
	Sort string `json:"sort"  d:"desc"        v:"in:desc,asc"   dc:"排序条件"`
	Sidx string `json:"sidx"  d:"favorite_num"  v:"in:favorite_num" dc:"排序字段"`
	model.TimeRange

	Search string `json:"search"    v:"y_search"`
}

type BuyerRecommendSellerListRes struct {
	Items   interface{} `json:"items"    dc:"分页数据内容"`
	Page    int         `json:"page"`    // 分页号码
	Total   int         `json:"total"`   // 总页数
	Records int         `json:"records"` // 数据总数
	Size    int         `json:"size"`    // 单页数量
}

// ---------------------------------------------------------------------------------------------------------------------
// 推荐采购商列表
// ---------------------------------------------------------------------------------------------------------------------

type BuyerRecommendBuyerListReq struct {
	g.Meta `path:"/shop/buyer/recommend" tags:"店铺" method:"get" summary:"推荐采购商列表接口"  auth:"res:BuyerFavorite:r"`

	model.PaginationInput
	Sort string `json:"sort"  d:"desc"        v:"in:desc,asc"   dc:"排序条件"`
	Sidx string `json:"sidx"  d:"favorite_num"  v:"in:favorite_num" dc:"排序字段"`
	model.TimeRange

	Search string `json:"search"    v:"y_search"`
}

type BuyerRecommendBuyerListRes struct {
	Items   interface{} `json:"items"    dc:"分页数据内容"`
	Page    int         `json:"page"`    // 分页号码
	Total   int         `json:"total"`   // 总页数
	Records int         `json:"records"` // 数据总数
	Size    int         `json:"size"`    // 单页数量
}

// ---------------------------------------------------------------------------------------------------------------------
// 供应商信息
// ---------------------------------------------------------------------------------------------------------------------

type BuyerSellerInfoReq struct {
	g.Meta `path:"/shop/buyer/sellerInfo" tags:"店铺" method:"get" summary:"供应商信息接口"  auth:"res:BuyerProduct:r"`

	StoreId uint `json:"store_id"          v:"required#请输入店铺编号"           ` // 店铺编号
}

type BuyerSellerInfoRes model.BuyerStoreInfo

// ---------------------------------------------------------------------------------------------------------------------
// 采购商信息
// ---------------------------------------------------------------------------------------------------------------------

type BuyerBuyerInfoReq struct {
	g.Meta `path:"/shop/buyer/buyerInfo" tags:"店铺" method:"get" summary:"采购商信息接口"  auth:"res:BuyerProduct:r"`

	StoreId uint `json:"store_id"          v:"required#请输入店铺编号"           ` // 店铺编号
}

type BuyerBuyerInfoRes model.BuyerStoreInfo

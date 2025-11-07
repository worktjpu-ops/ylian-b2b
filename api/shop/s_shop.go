package shop

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model"
)

// ---------------------------------------------------------------------------------------------------------------------
// 搜索全局采购商列表
// ---------------------------------------------------------------------------------------------------------------------

type SellerSearchBuyerListReq struct {
	g.Meta `path:"/shop/buyer/list" tags:"店铺" method:"get" summary:"搜索采购商列表接口"  auth:"res:SellerCustomer:r"`

	model.PaginationInput
	Sort string `json:"sort"  d:"desc"          v:"in:desc,asc"   dc:"排序条件"`
	Sidx string `json:"sidx"  d:"created_at"    v:"in:created_at" dc:"排序字段"`
	model.TimeRange

	Search string `json:"search"    v:"y_search"`
}

type SellerSearchBuyerListRes model.GlobalCoStoreListOutput

// ---------------------------------------------------------------------------------------------------------------------
// 搜索全局采购商列表
// ---------------------------------------------------------------------------------------------------------------------

type SellerSearchSellerListReq struct {
	g.Meta `path:"/shop/seller/list" tags:"店铺" method:"get" summary:"搜索供应商列表接口"  auth:"res:SellerCustomer:r"`

	model.PaginationInput
	Sort string `json:"sort"  d:"desc"          v:"in:desc,asc"   dc:"排序条件"`
	Sidx string `json:"sidx"  d:"created_at"    v:"in:created_at" dc:"排序字段"`
	model.TimeRange

	Search string `json:"search"    v:"y_search"`
}

type SellerSearchSellerListRes model.GlobalStoreListOutput

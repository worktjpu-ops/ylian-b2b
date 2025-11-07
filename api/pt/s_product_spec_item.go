package pt

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/entity"
)

type SellerPtSpecItemAdd struct {
	SpecId         uint   `json:"spec_id"          d:"1000"`             // 规格分类编号
	SpecItemName   string `json:"spec_item_name"   v:"required#请输入规格名称"` // 规格值名称
	SpecItemEnable bool   `json:"spec_item_enable" d:"true"`             // 是否启用(BOOL):0-不显示;1-显示
}

// ---------------------------------------------------------------------------------------------------------------------
// 规格项目编辑
// ---------------------------------------------------------------------------------------------------------------------

type SellerPtSpecItemEditReq struct {
	g.Meta `path:"/pt/specItem/edit" tags:"规格项目管理" method:"post" summary:"规格项目编辑接口" auth:"res:SellerProduct:u"`

	SpecItemId uint `json:"spec_item_id"     v:"required#请输入规格编号"` // 商品规格值编号
	SellerPtSpecItemAdd
}

type SellerPtSpecItemEditRes entity.ProductSpecItem

// ---------------------------------------------------------------------------------------------------------------------
// 规格项目添加
// ---------------------------------------------------------------------------------------------------------------------

type SellerPtSpecItemAddReq struct {
	g.Meta `path:"/pt/specItem/add" tags:"规格项目管理" method:"post" summary:"规格项目编辑接口" auth:"res:SellerProduct:c"`

	SellerPtSpecItemAdd
}

// ---------------------------------------------------------------------------------------------------------------------
// 商品属性
// ---------------------------------------------------------------------------------------------------------------------

type SellerPtSpecItemRemoveReq struct {
	g.Meta `path:"/pt/specItem/remove" tags:"规格项目管理" method:"post" summary:"规格项目删除接口" auth:"res:SellerProduct:d"`
	Ids    []uint `json:"ids"   v:"required#请输入规格编号"` // 规格项目编号
}

type SellerPtSpecItemRemoveRes struct {
}

// ---------------------------------------------------------------------------------------------------------------------
// 商品属性
// ---------------------------------------------------------------------------------------------------------------------

type SellerPtSpecItemListReq struct {
	g.Meta `path:"/pt/specItem/list" tags:"规格项目管理" method:"get" summary:"规格项目列表接口" auth:"res:SellerProduct:r"`
	model.PaginationInput
	Sort string `json:"sort"  d:"desc"               v:"in:desc,asc" dc:"排序条件" `
	Sidx string `json:"sidx"  d:"spec_item_sort"     v:"required|in:spec_item_sort"            dc:"排序字段" `

	Search     string `json:"search"         v:"y_search"` // 搜索
	SpecItemId uint   `json:"spec_item_id"     `           // 商品规格值编号
	CategoryId []uint `json:"category_id"      `           // 商品分类编号,通过type决定规格，但是分类下的规格值都不同
	SpecId     []uint `json:"spec_id"          `           // 规格分类编号
}

type SellerPtSpecItemListRes model.SellerPtSpecItemOutput

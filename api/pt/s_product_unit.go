package pt

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/entity"
)

type SellerPtUnitAdd struct {
	UnitName string `json:"unit_name"   v:"required#请输入单位名称"` // 单位名称
}

// ---------------------------------------------------------------------------------------------------------------------
// 单位编辑
// ---------------------------------------------------------------------------------------------------------------------

type SellerPtUnitEditReq struct {
	g.Meta `path:"/pt/unit/edit" tags:"单位管理" method:"post" summary:"单位编辑接口" auth:"res:SellerProduct:u"`

	UnitId uint `json:"unit_id"     v:"required#请输入单位编号"` // 商品单位值编号
	SellerPtUnitAdd
}

type SellerPtUnitEditRes entity.ProductUnit

// ---------------------------------------------------------------------------------------------------------------------
// 单位添加
// ---------------------------------------------------------------------------------------------------------------------

type SellerPtUnitAddReq struct {
	g.Meta `path:"/pt/unit/add" tags:"单位管理" method:"post" summary:"单位编辑接口" auth:"res:SellerProduct:c"`

	SellerPtUnitAdd
}

// ---------------------------------------------------------------------------------------------------------------------
// 商品属性
// ---------------------------------------------------------------------------------------------------------------------

type SellerPtUnitRemoveReq struct {
	g.Meta `path:"/pt/unit/remove" tags:"单位管理" method:"post" summary:"单位删除接口" auth:"res:SellerProduct:d"`
	Ids    []uint `json:"ids"   v:"required#请输入单位编号"` // 单位编号
}

type SellerPtUnitRemoveRes struct {
}

type SellerPtUnitEnableReq struct {
	g.Meta `path:"/pt/unit/enable" tags:"单位管理" method:"post" summary:"启用禁用接口" auth:"res:SellerProduct:c"`

	Ids    []uint `json:"ids"   v:"required#请输入单位编号"` // 标签编号
	Enable bool   `json:"enable"   `                  // 是否启用
}

// ---------------------------------------------------------------------------------------------------------------------
// 商品属性
// ---------------------------------------------------------------------------------------------------------------------

type SellerPtUnitListReq struct {
	g.Meta `path:"/pt/unit/list" tags:"单位管理" method:"get" summary:"单位列表接口" auth:"res:SellerProduct:r"`
	model.PaginationInput
	Sort string `json:"sort"  d:"desc"               v:"in:desc,asc" dc:"排序条件" `
	Sidx string `json:"sidx"  d:"unit_sort"     v:"required|in:unit_sort"            dc:"排序字段" `

	Search string `json:"search"         v:"y_search"` // 搜索
	UnitId uint   `json:"unit_id"     `                // 商品单位值编号
}

type SellerPtUnitListRes model.SellerPtUnitOutput

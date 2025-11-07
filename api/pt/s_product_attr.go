package pt

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/entity"
)

// ---------------------------------------------------------------------------------------------------------------------
// 商品类型
// ---------------------------------------------------------------------------------------------------------------------

type SellerPtCategoryTreeReq struct {
	g.Meta `path:"/pt/product/treeCategory" tags:"商品" method:"get" summary:"商品分类列表接口" auth:"res:SellerMy:r"`

	CategoryParentId uint   `json:"category_parent_id" d:"0" description:"分类父编号"`
	CategoryName     string `json:"category_name"       description:"分类名称"`
	CategoryIsEnable bool   `json:"category_is_enable" d:"true"  description:"是否启用(BOOL):0-不显示;1-显示"`
}

type SellerPtCategoryTreeRes []*model.CategoryTreeNode

// ---------------------------------------------------------------------------------------------------------------------
// 商品属性
// ---------------------------------------------------------------------------------------------------------------------

// SellerProductAttrReq 商品分类关联信息
type SellerProductAttrReq struct {
	g.Meta `path:"/pt/product/attr" tags:"商品管理" method:"get" summary:"商品属性信息" auth:"res:SellerProduct:r"`

	CategoryId interface{} `json:"category_id"   v:"required#请输入商品分类编号" dc:"商品分类信息"`
}

// SellerProductAttrRes 商品分类关联信息响应
type SellerProductAttrRes model.ProductAttrOutput

// ---------------------------------------------------------------------------------------------------------------------
// 商品单位列表
// ---------------------------------------------------------------------------------------------------------------------

type SellerPtUnitSelectReq struct {
	g.Meta `path:"/pt/unit/select" tags:"商品" method:"get" summary:"商品分类列表接口" auth:"res:SellerProduct:r"`

	Search string `json:"search"         v:"y_search"`
	UnitId int64  `json:"unit_id"      ` // 规格值编号
}

type SellerPtUnitSelectRes []*entity.ProductUnit

// ---------------------------------------------------------------------------------------------------------------------
// 商品单位列表
// ---------------------------------------------------------------------------------------------------------------------

type SellerPtSpecItemSelectReq struct {
	g.Meta `path:"/pt/specItem/select" tags:"商品" method:"get" summary:"商品分类列表接口" auth:"res:SellerProduct:r"`

	Search     string `json:"search"         v:"y_search"`
	CategoryId uint   `json:"category_id"    v:"required#请输入商品分类编号"`
	SpecItemId uint   `json:"spec_item_id"     `
}

type SellerPtSpecItemSelectRes []*entity.ProductSpecItem

// ---------------------------------------------------------------------------------------------------------------------
// 生成商品编号
// ---------------------------------------------------------------------------------------------------------------------

type SellerPtGenSeqReq struct {
	g.Meta `path:"/pt/skuSeq/gen" tags:"商品" method:"post" summary:"生成商品编号接口" auth:"res:SellerProduct:r"`

	Num int `json:"num"`
}

type SellerPtGenSeqRes []string

// ---------------------------------------------------------------------------------------------------------------------
// 获取商品编号
// ---------------------------------------------------------------------------------------------------------------------

type SellerPtCheckSeqReq struct {
	g.Meta `path:"/pt/skuSeq/check" tags:"商品" method:"post" summary:"检查商品编号唯一性接口" auth:"res:SellerProduct:r"`

	SeqList []string `json:"seq_list"`
}

type SellerPtCheckSeqRes map[string]int

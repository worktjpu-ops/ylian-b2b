package model

import (
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

// ---------------------------------------------------------------------------------------------------------------------
// 商品规格
// ---------------------------------------------------------------------------------------------------------------------

type ISpecItemVo struct {
	Id   int64  `json:"id"      `   // 规格值编号
	Name string `json:"name"      ` // 规格值名称
}

type ISpecVo struct {
	Id   int64       `json:"id"      `   // 规格编号
	Name string      `json:"name"      ` // 规格名称
	Item ISpecItemVo `json:"item"     `  // 规格值
}

type SpecVo struct {
	entity.ProductSpec
	Items []*entity.ProductSpecItem `json:"items"    ` // 规格选项列表
}
type ProductItemUnitVo struct {
	entity.ProductItemUnit
}

type BuyerProductItemUnitVo struct {
	entity.ProductItemUnit
	SalePrice         float64                    `json:"sale_price" `
	SalePriceFromType uint64                     `json:"sale_price_from_type" `
	ProtocolPrice     *entity.StoreProtocolPrice `json:"protocol_price" `
	MemberPrice       *entity.StoreMemberPrice   `json:"member_price" `
}

type UnitVo struct {
	UnitId   int64  `json:"unit_id"       orm:"unit_id"       ` // 规格值编号
	UnitName string `json:"unit_name"     orm:"unit_name"     ` // 单位名称
}

type ProductItemVo struct {
	ItemId        int64   `json:"item_id"              ` // 商品SKU编号
	ItemName      string  `json:"item_name"            ` // 副标题(DOT):SKU名称
	ItemImage     string  `json:"item_image"           ` // 商品主图
	ItemCostPrice float64 `json:"item_cost_price"      ` // 成本价
	ItemUnitPrice float64 `json:"item_unit_price"      ` // 零售价
	ItemSpec      string  `json:"item_spec"            `
}

// ---------------------------------------------------------------------------------------------------------------------
// 商品属性
// ---------------------------------------------------------------------------------------------------------------------

type IAssistItemVo struct {
	Id   uint   `json:"id"      `   // 规格值编号
	Name string `json:"name"      ` // 规格值名称
}

type IAssistVo struct {
	Id         uint          `json:"id"      `         // 规格编号
	Name       string        `json:"name"      `       // 规格名称
	SpecFormat string        `json:"spec_format"     ` // 商品主图
	Item       IAssistItemVo `json:"item"     `        // 规格值
}

type ProductAssistTreeVo struct {
	AssistId   uint                    `json:"assist_id" dc:"属性分类编号"` // 属性分类编号
	AssistName string                  `json:"assist_name" dc:"属性名称"` // 属性名称
	Children   []*entity.ProductAssist `json:"children" dc:"属性数据"`    // 属性数据
}

type AssistVo struct {
	entity.ProductAssist
	Items []*entity.ProductAssistItem `json:"items"    ` // 属性选项列表
}

type ProductAssistOutput struct {
	entity.ProductAssist
	Items []*entity.ProductAssistItem `json:"items"`
}

// ---------------------------------------------------------------------------------------------------------------------
// 商品分类
// ---------------------------------------------------------------------------------------------------------------------

// CategoryTreeNode 无限级分类Vo
type CategoryTreeNode struct {
	entity.ProductCategory
	Children []*CategoryTreeNode `json:"children"` // 子菜单
}

type ProductAttrOutput struct {
	Brands  []*entity.ProductBrand `json:"brands"    `  // 品牌列表
	Assists []*AssistVo            `json:"assists"    ` // 属性列表
	Specs   []*SpecVo              `json:"specs"    `   // 规格列表
}

// ---------------------------------------------------------------------------------------------------------------------
// 商品分组
// ---------------------------------------------------------------------------------------------------------------------

type GroupTreeInput struct {
	StoreId uint   `json:"store_id"        ` //
	Search  string `json:"search"      `     // 分类名称
	Scope   string `json:"scope"      `      // 默认为空，ALL则表示返回内置分组+所有供应商
}

type GroupTreeInputForBuyer struct {
	StoreId uint   `json:"store_id"        ` //
	Search  string `json:"search"      `     // 分类名称
	Scope   string `json:"scope"      `      // 默认为空，ALL则表示返回内置分组+所有供应商
	GroupId int64  `json:"group_id"      `   // 分类Id
}

// GroupTreeNode 无限级分类Vo
type GroupTreeNode struct {
	entity.ProductGroup
	Children []*GroupTreeNode `json:"children"` // 子菜单
}

// ---------------------------------------------------------------------------------------------------------------------
// 商品data
// ---------------------------------------------------------------------------------------------------------------------

type PtUniqId struct {
	SpecItemKey string `json:"spec_item_key"     ` // 规格值编号
	ItemId      uint64 `json:"item_id" `           // 商品规格ID
}

type SearchWordVo struct {
	DefaultSearchLabel string `json:"default_search_label"`
	DefaultSearchWords string `json:"default_search_words"`
}

// ---------------------------------------------------------------------------------------------------------------------
// 商品Spec
// ---------------------------------------------------------------------------------------------------------------------

type SellerPtSpecInput struct {
}
type SellerPtSpecOutput ml.Pagination[*entity.ProductSpec]

type SellerPtSpecItemInput struct {
	ml.BaseList
	StoreId    uint   `json:"store_id"`     // 店铺编号
	Search     string `json:"search"`       // 搜索
	SpecItemId uint   `json:"spec_item_id"` // 商品规格值编号
	SpecId     []uint `json:"spec_id"`      // 规格分类编号
}

type SellerPtSpecItemVo struct {
	entity.ProductSpecItem
}
type SellerPtSpecItemOutput ml.Pagination[*SellerPtSpecItemVo]

// ---------------------------------------------------------------------------------------------------------------------
// 商品unit
// ---------------------------------------------------------------------------------------------------------------------

type SellerPtUnitInput struct {
	ml.BaseList
	StoreId uint   `json:"store_id"`      // 店铺编号
	Search  string `json:"search"`        // 搜索
	UnitId  int64  `json:"unit_id"      ` // 规格值编号
}
type SellerPtUnitVo struct {
	entity.ProductUnit
}
type SellerPtUnitOutput ml.Pagination[*SellerPtUnitVo]

// ---------------------------------------------------------------------------------------------------------------------
// 商品tag
// ---------------------------------------------------------------------------------------------------------------------

type SellerPtTagInput struct {
	ml.BaseList
	StoreId uint   `json:"store_id"` // 店铺编号
	Search  string `json:"search"`   // 搜索
	TagId   int64  `json:"tag_id"      `
}
type SellerPtTagVo struct {
	entity.ProductTag
}
type SellerPtTagOutput ml.Pagination[*SellerPtTagVo]

type BuyerPtTagInput struct {
	ml.BaseList
	StoreId uint   `json:"store_id"` // 店铺编号
	Search  string `json:"search"`   // 搜索
	TagId   int64  `json:"tag_id"      `
}

type BuyerPtTagVo struct {
	entity.ProductTag
}

type BuyerPtTagOutput ml.Pagination[*BuyerPtTagVo]

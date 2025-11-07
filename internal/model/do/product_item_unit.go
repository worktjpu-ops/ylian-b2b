// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

// ProductItemUnit is the golang structure of table pt_product_item_unit for DAO operations like Where/Data.
type ProductItemUnit struct {
	g.Meta            `orm:"table:pt_product_item_unit, do:true"`
	UnitId            interface{} // 单位编码
	UnitName          interface{} //
	ItemId            interface{} // 商品SKU编号
	ProductId         interface{} // 产品编号
	StoreId           interface{} // 店铺编号
	IsBase            interface{} // 是否基础单位
	UnitPrice         interface{} // 价格
	UnitRate          interface{} // 单位转化关系
	ItemBarcode       interface{} // 条形码
	IsSale            interface{} // 分销单位
	IsPurchase        interface{} // 采购单位
	IsSaleDefault     interface{} // 分销默认单位
	IsPurchaseDefault interface{} // 采购默认单位
	CostPrice         interface{} // 成本价
	MaxSalePrice      interface{} // 最高售价
	MinSalePrice      interface{} // 最低售价
}

type ProductItemUnitListInput struct {
	ml.BaseList
	Where ProductItemUnit // 查询条件
}

type ProductItemUnitListOutput struct {
	Items   []*entity.ProductItemUnit // 列表
	Page    int                       // 分页号码
	Total   int                       // 总页数
	Records int                       // 数据总数
	Size    int                       // 单页数量
}

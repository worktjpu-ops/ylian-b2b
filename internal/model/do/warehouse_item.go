// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// WarehouseItem is the golang structure of table invoicing_warehouse_item for DAO operations like Where/Data.
type WarehouseItem struct {
	g.Meta       `orm:"table:invoicing_warehouse_item, do:true"`
	Id           interface{} // 仓库商品编号
	ProductId    interface{} // 商品编号（冗余）
	UnitId       interface{} // 商品单位id（冗余）
	ItemId       interface{} // SKU
	CategoryId   interface{} // 所属分类
	WarehouseId  interface{} // 仓库编号
	Cost         interface{} // 成本
	Quantity     interface{} // 数量
	LockQuantity interface{} // 锁定库存:实际库存-锁定库存=可售库存
	QuantityMin  interface{} // 最小库存
	QuantityMax  interface{} // 最大库存
	StoreId      interface{} // 所属店铺
	ZoneCode     interface{} // 区域代码
	RowNum       interface{} // 排号（横向）
	ShelfNum     interface{} // 层号（纵向）
	ColumnNum    interface{} // 列号（深度）
	CreatedAt    *gtime.Time //
	UpdatedAt    *gtime.Time //
}

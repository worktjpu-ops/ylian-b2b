// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// WarehouseItem is the golang structure for table warehouse_item.
type WarehouseItem struct {
	Id           int64       `json:"id"            orm:"id"            ` // 仓库商品编号
	ProductId    int64       `json:"product_id"    orm:"product_id"    ` // 商品编号（冗余）
	UnitId       int         `json:"unit_id"       orm:"unit_id"       ` // 商品单位id（冗余）
	ItemId       int64       `json:"item_id"       orm:"item_id"       ` // SKU
	CategoryId   int64       `json:"category_id"   orm:"category_id"   ` // 所属分类
	WarehouseId  int         `json:"warehouse_id"  orm:"warehouse_id"  ` // 仓库编号
	Cost         float64     `json:"cost"          orm:"cost"          ` // 成本
	Quantity     float64     `json:"quantity"      orm:"quantity"      ` // 数量
	LockQuantity float64     `json:"lock_quantity" orm:"lock_quantity" ` // 锁定库存:实际库存-锁定库存=可售库存
	QuantityMin  float64     `json:"quantity_min"  orm:"quantity_min"  ` // 最小库存
	QuantityMax  float64     `json:"quantity_max"  orm:"quantity_max"  ` // 最大库存
	StoreId      uint        `json:"store_id"      orm:"store_id"      ` // 所属店铺
	ZoneCode     string      `json:"zone_code"     orm:"zone_code"     ` // 区域代码
	RowNum       string      `json:"row_num"       orm:"row_num"       ` // 排号（横向）
	ShelfNum     string      `json:"shelf_num"     orm:"shelf_num"     ` // 层号（纵向）
	ColumnNum    string      `json:"column_num"    orm:"column_num"    ` // 列号（深度）
	CreatedAt    *gtime.Time `json:"created_at"    orm:"created_at"    ` //
	UpdatedAt    *gtime.Time `json:"updated_at"    orm:"updated_at"    ` //
}

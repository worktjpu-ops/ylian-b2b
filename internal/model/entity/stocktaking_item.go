// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// StocktakingItem is the golang structure for table stocktaking_item.
type StocktakingItem struct {
	AuditItemId            string      `json:"audit_item_id"            orm:"audit_item_id"            ` // 库存盘点商品单号
	AuditId                string      `json:"audit_id"                 orm:"audit_id"                 ` // 库存盘点编号
	ProductId              int64       `json:"product_id"               orm:"product_id"               ` // 商品编号（冗余）
	ItemId                 int64       `json:"item_id"                  orm:"item_id"                  ` // SKU
	UnitId                 int         `json:"unit_id"                  orm:"unit_id"                  ` // 商品单位id（冗余）
	WarehouseId            int         `json:"warehouse_id"             orm:"warehouse_id"             ` // 仓库编号
	WarehouseQuantity      float64     `json:"warehouse_quantity"       orm:"warehouse_quantity"       ` // 库存数量
	AuditQuantity          float64     `json:"audit_quantity"           orm:"audit_quantity"           ` // 盘点数量
	DifferenceQuantity     float64     `json:"difference_quantity"      orm:"difference_quantity"      ` // 盈亏数量
	CostUnitPrice          float64     `json:"cost_unit_price"          orm:"cost_unit_price"          ` // 成本单价
	DifferenceProfitAmount float64     `json:"difference_profit_amount" orm:"difference_profit_amount" ` // 盈亏金额
	AuditRemark            string      `json:"audit_remark"             orm:"audit_remark"             ` // 备注
	StoreId                int64       `json:"store_id"                 orm:"store_id"                 ` // 所属店铺
	CreatedAt              *gtime.Time `json:"created_at"               orm:"created_at"               ` //
	UpdatedAt              *gtime.Time `json:"updated_at"               orm:"updated_at"               ` //
}

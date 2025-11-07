// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// StocktakingItem is the golang structure of table invoicing_stocktaking_item for DAO operations like Where/Data.
type StocktakingItem struct {
	g.Meta                 `orm:"table:invoicing_stocktaking_item, do:true"`
	AuditItemId            interface{} // 库存盘点商品单号
	AuditId                interface{} // 库存盘点编号
	ProductId              interface{} // 商品编号（冗余）
	ItemId                 interface{} // SKU
	UnitId                 interface{} // 商品单位id（冗余）
	WarehouseId            interface{} // 仓库编号
	WarehouseQuantity      interface{} // 库存数量
	AuditQuantity          interface{} // 盘点数量
	DifferenceQuantity     interface{} // 盈亏数量
	CostUnitPrice          interface{} // 成本单价
	DifferenceProfitAmount interface{} // 盈亏金额
	AuditRemark            interface{} // 备注
	StoreId                interface{} // 所属店铺
	CreatedAt              *gtime.Time //
	UpdatedAt              *gtime.Time //
}

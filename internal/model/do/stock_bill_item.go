// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// StockBillItem is the golang structure of table invoicing_stock_bill_item for DAO operations like Where/Data.
type StockBillItem struct {
	g.Meta                `orm:"table:invoicing_stock_bill_item, do:true"`
	StockBillItemId       interface{} // 编号
	StockBillId           interface{} // 订单编号
	SupplierId            interface{} // 供应商 id
	StoreId               interface{} // 店铺编号
	OrderId               interface{} // 源单号码
	OrderItemId           interface{} // 订单商品表编号
	CategoryId            interface{} // 产品分类
	ProductId             interface{} // 产品编号
	ItemId                interface{} // 货品编号
	UnitId                interface{} // 单位编号
	ItemName              interface{} // 商品名称
	State                 interface{} // 状态: 10-待审核;20-已审核；30-已删除；40-作废
	BillItemQuantity      interface{} // 商品数量
	BillItemUnitPrice     interface{} // 单价
	BillItemSubtotal      interface{} // 小计
	BaseUnitId            interface{} // 基本单位 id
	BaseUnitQuantity      interface{} // 基本单位数量
	WarehouseId           interface{} // 所属仓库
	WarehouseItemQuantity interface{} // 库存量
	BillTypeId            interface{} // 业务类别(ENUM):2750-入库;2700-出库
	TransportTypeId       interface{} // 库存类型(ENUM): StockTransportTypeId
	BillItemRemark        interface{} // 备注
	CreatedAt             *gtime.Time //
	UpdatedAt             *gtime.Time //
}

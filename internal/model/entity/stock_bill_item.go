// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// StockBillItem is the golang structure for table stock_bill_item.
type StockBillItem struct {
	StockBillItemId       int64       `json:"stock_bill_item_id"      orm:"stock_bill_item_id"      ` // 编号
	StockBillId           string      `json:"stock_bill_id"           orm:"stock_bill_id"           ` // 订单编号
	StoreId               int64       `json:"store_id"                orm:"store_id"                ` // 店铺编号
	SupplierId            int64       `json:"supplier_id"             orm:"supplier_id"             ` // 供应商 id
	OrderId               string      `json:"order_id"                orm:"order_id"                ` // 源单号码
	OrderItemId           uint64      `json:"order_item_id"           orm:"order_item_id"           ` // 订单商品表编号
	CategoryId            uint        `json:"category_id"             orm:"category_id"             ` // 产品分类
	ProductId             int64       `json:"product_id"              orm:"product_id"              ` // 产品编号
	ItemId                int64       `json:"item_id"                 orm:"item_id"                 ` // 货品编号
	UnitId                int64       `json:"unit_id"                 orm:"unit_id"                 ` // 单位编号
	ItemName              string      `json:"item_name"               orm:"item_name"               ` // 商品名称
	State                 int         `json:"state"                   orm:"state"                   ` // 状态: 10-待审核;20-已审核；30-已删除；40-作废
	BillItemQuantity      float64     `json:"bill_item_quantity"      orm:"bill_item_quantity"      ` // 商品数量
	BillItemUnitPrice     float64     `json:"bill_item_unit_price"    orm:"bill_item_unit_price"    ` // 单价
	BillItemSubtotal      float64     `json:"bill_item_subtotal"      orm:"bill_item_subtotal"      ` // 小计
	BaseUnitId            int64       `json:"base_unit_id"            orm:"base_unit_id"            ` // 基本单位 id
	BaseUnitQuantity      float64     `json:"base_unit_quantity"      orm:"base_unit_quantity"      ` // 基本单位数量
	WarehouseId           int64       `json:"warehouse_id"            orm:"warehouse_id"            ` // 所属仓库
	WarehouseItemQuantity float64     `json:"warehouse_item_quantity" orm:"warehouse_item_quantity" ` // 库存量
	BillTypeId            int         `json:"bill_type_id"            orm:"bill_type_id"            ` // 业务类别(ENUM):2750-入库;2700-出库
	TransportTypeId       int         `json:"transport_type_id"       orm:"transport_type_id"       ` // 库存类型(ENUM): StockTransportTypeId
	BillItemRemark        string      `json:"bill_item_remark"        orm:"bill_item_remark"        ` // 备注
	CreatedAt             *gtime.Time `json:"created_at"              orm:"created_at"              ` //
	UpdatedAt             *gtime.Time `json:"updated_at"              orm:"updated_at"              ` //
}

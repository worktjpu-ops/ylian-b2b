// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// PickReturnItem is the golang structure for table pick_return_item.
type PickReturnItem struct {
	Id              int64       `json:"id"                 orm:"id"                 ` // 出库退单详情编号
	PickReturnId    string      `json:"pick_return_id"     orm:"pick_return_id"     ` // 出库退单编号
	StockBillId     string      `json:"stock_bill_id"      orm:"stock_bill_id"      ` // 出库单编号
	OrderId         string      `json:"order_id"           orm:"order_id"           ` // 订单编号
	StoreId         int64       `json:"store_id"           orm:"store_id"           ` // 店铺编号
	StockBillItemId int64       `json:"stock_bill_item_id" orm:"stock_bill_item_id" ` //
	ProductId       uint64      `json:"product_id"         orm:"product_id"         ` // 产品编号
	ItemId          uint64      `json:"item_id"            orm:"item_id"            ` // 货品编号
	UnitId          int64       `json:"unit_id"            orm:"unit_id"            ` // 单位编号
	ItemName        string      `json:"item_name"          orm:"item_name"          ` // 商品名称
	Quantity        float64     `json:"quantity"           orm:"quantity"           ` // 商品数量
	Price           float64     `json:"price"              orm:"price"              ` // 单价
	Remark          string      `json:"remark"             orm:"remark"             ` //
	CreatedAt       *gtime.Time `json:"created_at"         orm:"created_at"         ` //
	UpdatedAt       *gtime.Time `json:"updated_at"         orm:"updated_at"         ` //
}

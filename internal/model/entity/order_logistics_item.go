// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// OrderLogisticsItem is the golang structure for table order_logistics_item.
type OrderLogisticsItem struct {
	LogisticsItemId int64       `json:"logistics_item_id" orm:"logistics_item_id" ` // 物流详情编号
	LogisticId      string      `json:"logistic_id"       orm:"logistic_id"       ` // 出货单编号
	StoreId         uint        `json:"store_id"          orm:"store_id"          ` //
	OrderId         string      `json:"order_id"          orm:"order_id"          ` // 订单编号
	OrderItemId     int64       `json:"order_item_id"     orm:"order_item_id"     ` // 订单项编号
	LogisticState   string      `json:"logistic_state"    orm:"logistic_state"    ` // 出货单状态：pending 待发货，shipped 已发货，cancel 废弃
	Remark          string      `json:"remark"            orm:"remark"            ` // 备注
	ShippingType    string      `json:"shipping_type"     orm:"shipping_type"     ` // 发货类型：all 全部发货；part 部分发货
	Quantity        float64     `json:"quantity"          orm:"quantity"          ` // 发货数量
	CreatedAt       *gtime.Time `json:"created_at"        orm:"created_at"        ` //
	UpdatedAt       *gtime.Time `json:"updated_at"        orm:"updated_at"        ` //
}

// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// OrderLogistics is the golang structure for table order_logistics.
type OrderLogistics struct {
	LogisticId      string      `json:"logistic_id"      orm:"logistic_id"      ` // 出货单编号
	StoreId         uint        `json:"store_id"         orm:"store_id"         ` //
	OrderId         string      `json:"order_id"         orm:"order_id"         ` // 订单编号
	LogisticState   string      `json:"logistic_state"   orm:"logistic_state"   ` // 出货单状态：pending 待发货，shipped 已发货，cancel 废弃
	DeliveryTypeId  int         `json:"delivery_type_id" orm:"delivery_type_id" ` // 配送方式
	ExpressNum      string      `json:"express_num"      orm:"express_num"      ` // 快递单号
	ExpressId       int         `json:"express_id"       orm:"express_id"       ` // 快递编号
	ExpressName     string      `json:"express_name"     orm:"express_name"     ` // 快递名称
	LogisticsSrv    string      `json:"logistics_srv"    orm:"logistics_srv"    ` // 物流查询服务公司：快递100
	LogisticsState  int         `json:"logistics_state"  orm:"logistics_state"  ` // 物流状态
	LogisticsRemark string      `json:"logistics_remark" orm:"logistics_remark" ` // 物流备注
	Other           string      `json:"other"            orm:"other"            ` //
	CreatedAt       *gtime.Time `json:"created_at"       orm:"created_at"       ` //
	UpdatedAt       *gtime.Time `json:"updated_at"       orm:"updated_at"       ` //
	StockBillId     string      `json:"stock_bill_id"    orm:"stock_bill_id"    ` // 出库单编号
}

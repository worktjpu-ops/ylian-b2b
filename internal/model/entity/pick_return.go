// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// PickReturn is the golang structure for table pick_return.
type PickReturn struct {
	PickReturnId   string      `json:"pick_return_id" orm:"pick_return_id" `   // 出库退单编号
	State          int         `json:"state"          orm:"state"          `   // 审核状态：100 待审核，200 已审核，300 不通过
	ReceiveState   int         `json:"receive_state"  orm:"receive_state"  `   // 收货状态：100 未收货，200 部分收货，300 已收货
	PayState       int         `json:"pay_state"      orm:"pay_state"      `   // 退款状态：100 未退款，200 部分退款，300 已退款
	ReturnSubtotal float64     `json:"return_subtotal" orm:"return_subtotal" ` // 退单金额
	StoreId        uint        `json:"store_id"       orm:"store_id"       `   // 卖家店铺
	BuyerStoreId   uint        `json:"buyer_store_id" orm:"buyer_store_id" `   // 买家店铺
	SellerId       int64       `json:"seller_id"      orm:"seller_id"      `   // 卖家编号
	EmployeeId     int64       `json:"employee_id"    orm:"employee_id"    `   // 业务员
	OrderId        string      `json:"order_id"       orm:"order_id"       `   // 订单编号
	StockBillId    string      `json:"stock_bill_id"  orm:"stock_bill_id"  `   // 出库单编号
	Address        string      `json:"address"        orm:"address"        `   // 地址
	Remark         string      `json:"remark"         orm:"remark"         `   // 备注
	CreatedAt      *gtime.Time `json:"created_at"     orm:"created_at"     `   //
	UpdatedAt      *gtime.Time `json:"updated_at"     orm:"updated_at"     `   //
}

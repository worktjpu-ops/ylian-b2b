// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// WalletOrder is the golang structure for table wallet_order.
type WalletOrder struct {
	Pid             int64       `json:"pid"               orm:"pid"               ` // 自增 id
	StoreId         int64       `json:"store_id"          orm:"store_id"          ` // 店铺编号
	UserId          int64       `json:"user_id"           orm:"user_id"           ` // 用户编号
	TradeTypeId     int         `json:"trade_type_id"     orm:"trade_type_id"     ` // 1203-充值; 1204-提现;
	OrderId         string      `json:"order_id"          orm:"order_id"          ` //
	RechargeLevelId int64       `json:"recharge_level_id" orm:"recharge_level_id" ` // 充值编号
	RechargeIsPaid  int         `json:"recharge_is_paid"  orm:"recharge_is_paid"  ` // 付款状态(ENUM):3010-未付款;3013-已付款
	RechargePayTime *gtime.Time `json:"recharge_pay_time" orm:"recharge_pay_time" ` // 支付完成时间
	Amount          float64     `json:"amount"            orm:"amount"            ` // 交易金额
	Title           string      `json:"title"             orm:"title"             ` // 标题
	WithdrawState   int         `json:"withdraw_state"    orm:"withdraw_state"    ` // 提现状态(ENUM):10-申请中;20-提现通过;30-驳回;40-打款完成
	WithdrawPayTime *gtime.Time `json:"withdraw_pay_time" orm:"withdraw_pay_time" ` // 提现完成时间
	CreatedAt       *gtime.Time `json:"created_at"        orm:"created_at"        ` // 创建时间
	UpdatedAt       *gtime.Time `json:"updated_at"        orm:"updated_at"        ` // 更新时间
}

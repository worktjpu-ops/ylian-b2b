// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// WalletWithdrawRecord is the golang structure for table wallet_withdraw_record.
type WalletWithdrawRecord struct {
	Pid             int64       `json:"pid"               orm:"pid"               ` // 自增 id
	StoreId         int64       `json:"store_id"          orm:"store_id"          ` // 店铺编号
	WithdrawId      string      `json:"withdraw_id"       orm:"withdraw_id"       ` // 提现申请号
	OrderId         string      `json:"order_id"          orm:"order_id"          ` // 原订单 id
	RefundRequestId string      `json:"refund_request_id" orm:"refund_request_id" ` // 请求 id
	OtherRefundNo   string      `json:"other_refund_no"   orm:"other_refund_no"   ` // 其他退款单号
	Amount          float64     `json:"amount"            orm:"amount"            ` // 交易金额
	State           int         `json:"state"             orm:"state"             ` // 提现状态:10：退款处理中 20：退款成功 30：退款失败 40:退款关闭,商户通知易宝结束该笔退款后返回该状态 50:退款中断,
	ExtInfo         string      `json:"ext_info"          orm:"ext_info"          ` // 扩展信息
	CreatedAt       *gtime.Time `json:"created_at"        orm:"created_at"        ` // 创建时间
	UpdatedAt       *gtime.Time `json:"updated_at"        orm:"updated_at"        ` // 更新时间
}

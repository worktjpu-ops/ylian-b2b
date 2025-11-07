// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// WalletWithdrawRecord is the golang structure of table pay_wallet_withdraw_record for DAO operations like Where/Data.
type WalletWithdrawRecord struct {
	g.Meta          `orm:"table:pay_wallet_withdraw_record, do:true"`
	Pid             interface{} // 自增 id
	StoreId         interface{} // 店铺编号
	WithdrawId      interface{} // 提现申请号
	OrderId         interface{} // 原订单 id
	RefundRequestId interface{} // 请求 id
	OtherRefundNo   interface{} // 其他退款单号
	Amount          interface{} // 交易金额
	State           interface{} // 提现状态:10：退款处理中 20：退款成功 30：退款失败 40:退款关闭,商户通知易宝结束该笔退款后返回该状态 50:退款中断,
	ExtInfo         interface{} // 扩展信息
	CreatedAt       *gtime.Time // 创建时间
	UpdatedAt       *gtime.Time // 更新时间
}

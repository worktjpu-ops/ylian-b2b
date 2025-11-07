// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// WalletOrder is the golang structure of table trade_wallet_order for DAO operations like Where/Data.
type WalletOrder struct {
	g.Meta          `orm:"table:trade_wallet_order, do:true"`
	Pid             interface{} // 自增 id
	StoreId         interface{} // 店铺编号
	UserId          interface{} // 用户编号
	TradeTypeId     interface{} // 1203-充值; 1204-提现;
	OrderId         interface{} //
	RechargeLevelId interface{} // 充值编号
	RechargeIsPaid  interface{} // 付款状态(ENUM):3010-未付款;3013-已付款
	RechargePayTime *gtime.Time // 支付完成时间
	Amount          interface{} // 交易金额
	Title           interface{} // 标题
	WithdrawState   interface{} // 提现状态(ENUM):10-申请中;20-提现通过;30-驳回;40-打款完成
	WithdrawPayTime *gtime.Time // 提现完成时间
	CreatedAt       *gtime.Time // 创建时间
	UpdatedAt       *gtime.Time // 更新时间
}

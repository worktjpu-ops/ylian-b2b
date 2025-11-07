// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// ConsumeWithdraw is the golang structure of table pay_consume_withdraw for DAO operations like Where/Data.
type ConsumeWithdraw struct {
	g.Meta            `orm:"table:pay_consume_withdraw, do:true"`
	WithdrawId        interface{} // 编号
	UserId            interface{} // 用户编号
	StoreId           interface{} // 所属店铺
	OrderId           interface{} // 关联订单 id
	OtherRefundNo     interface{} // 关联退款单号
	RequestAmount     interface{} // 申请金额
	ReceiveAmount     interface{} // 到账金额
	FeeAmount         interface{} // 手续费金额
	FeeRate           interface{} // 手续费
	Mobile            interface{} // 联系手机
	State             interface{} // 提现状态(ENUM):10 待审核 20 审核通过 30 审核拒绝 40 打款处理中 50 打款成功 60 打款失败 70 已取消
	Remark            interface{} // 用户备注
	FundAccountId     interface{} // 资金账户 id
	BankName          interface{} // 银行名称
	CardName          interface{} // 开户名称
	CardCode          interface{} // 银行账户
	CardType          interface{} // 银行卡类型 DEBIT_CARD:借记卡 CREDIT_CARD:贷记卡 QUASI_CREDIT_CARD:准贷卡 PASSBOOK:存折 UNIT_SETTLE_CARD:单位结算卡 PUBLIC_CARD:对公卡
	BankHeadCode      interface{} // 总行编码
	BankBranchCode    interface{} // 支行编码
	ReceiveType       interface{} // 到账类型 REAL_TIME:实时到账 TWO_HOUR: 2 小时到账 NEXT_DAY: 次日到账
	RequestId         interface{} // 请求号
	RequestTime       *gtime.Time // 请求时间
	OperatorUserId    interface{} // 审核人员
	OperatorTime      *gtime.Time // 审核时间
	OperatorRemark    interface{} // 审核备注
	ChannelState      interface{} // 提现渠道状态
	ChannelFailReason interface{} // 提现渠道失败原因
	Mode              interface{} // 提现方式(ENUM):1-店铺余额提现;2-氢钱包退款
	Notify            interface{} // 通知内容
	Version           interface{} // 乐观锁
	CreatedAt         *gtime.Time //
	UpdatedAt         *gtime.Time //
}

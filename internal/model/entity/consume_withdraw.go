// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// ConsumeWithdraw is the golang structure for table consume_withdraw.
type ConsumeWithdraw struct {
	WithdrawId        int64       `json:"withdraw_id"         orm:"withdraw_id"         ` // 编号
	UserId            uint        `json:"user_id"             orm:"user_id"             ` // 用户编号
	StoreId           uint        `json:"store_id"            orm:"store_id"            ` // 所属店铺
	OrderId           string      `json:"order_id"            orm:"order_id"            ` // 关联订单 id
	OtherRefundNo     string      `json:"other_refund_no"     orm:"other_refund_no"     ` // 关联退款单号
	RequestAmount     float64     `json:"request_amount"      orm:"request_amount"      ` // 申请金额
	ReceiveAmount     float64     `json:"receive_amount"      orm:"receive_amount"      ` // 到账金额
	FeeAmount         float64     `json:"fee_amount"          orm:"fee_amount"          ` // 手续费金额
	FeeRate           float64     `json:"fee_rate"            orm:"fee_rate"            ` // 手续费
	Mobile            string      `json:"mobile"              orm:"mobile"              ` // 联系手机
	State             int         `json:"state"               orm:"state"               ` // 提现状态(ENUM):10 待审核 20 审核通过 30 审核拒绝 40 打款处理中 50 打款成功 60 打款失败 70 已取消
	Remark            string      `json:"remark"              orm:"remark"              ` // 用户备注
	FundAccountId     int64       `json:"fund_account_id"     orm:"fund_account_id"     ` // 资金账户 id
	BankName          string      `json:"bank_name"           orm:"bank_name"           ` // 银行名称
	CardName          string      `json:"card_name"           orm:"card_name"           ` // 开户名称
	CardCode          string      `json:"card_code"           orm:"card_code"           ` // 银行账户
	CardType          string      `json:"card_type"           orm:"card_type"           ` // 银行卡类型 DEBIT_CARD:借记卡 CREDIT_CARD:贷记卡 QUASI_CREDIT_CARD:准贷卡 PASSBOOK:存折 UNIT_SETTLE_CARD:单位结算卡 PUBLIC_CARD:对公卡
	BankHeadCode      string      `json:"bank_head_code"      orm:"bank_head_code"      ` // 总行编码
	BankBranchCode    string      `json:"bank_branch_code"    orm:"bank_branch_code"    ` // 支行编码
	ReceiveType       string      `json:"receive_type"        orm:"receive_type"        ` // 到账类型 REAL_TIME:实时到账 TWO_HOUR: 2 小时到账 NEXT_DAY: 次日到账
	RequestId         string      `json:"request_id"          orm:"request_id"          ` // 请求号
	RequestTime       *gtime.Time `json:"request_time"        orm:"request_time"        ` // 请求时间
	OperatorUserId    int64       `json:"operator_user_id"    orm:"operator_user_id"    ` // 审核人员
	OperatorTime      *gtime.Time `json:"operator_time"       orm:"operator_time"       ` // 审核时间
	OperatorRemark    string      `json:"operator_remark"     orm:"operator_remark"     ` // 审核备注
	ChannelState      string      `json:"channel_state"       orm:"channel_state"       ` // 提现渠道状态
	ChannelFailReason string      `json:"channel_fail_reason" orm:"channel_fail_reason" ` // 提现渠道失败原因
	Mode              int         `json:"mode"                orm:"mode"                ` // 提现方式(ENUM):1-店铺余额提现;2-氢钱包退款
	Notify            string      `json:"notify"              orm:"notify"              ` // 通知内容
	Version           int64       `json:"version"             orm:"version"             ` // 乐观锁
	CreatedAt         *gtime.Time `json:"created_at"          orm:"created_at"          ` //
	UpdatedAt         *gtime.Time `json:"updated_at"          orm:"updated_at"          ` //
}

// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// ConsumeWithdrawDao is the data access object for table pay_consume_withdraw.
type ConsumeWithdrawDao struct {
	table   string                 // table is the underlying table name of the DAO.
	group   string                 // group is the database configuration group name of current DAO.
	columns ConsumeWithdrawColumns // columns contains all the column names of Table for convenient usage.
}

// ConsumeWithdrawColumns defines and stores column names for table pay_consume_withdraw.
type ConsumeWithdrawColumns struct {
	WithdrawId        string // 编号
	UserId            string // 用户编号
	StoreId           string // 所属店铺
	OrderId           string // 关联订单 id
	OtherRefundNo     string // 关联退款单号
	RequestAmount     string // 申请金额
	ReceiveAmount     string // 到账金额
	FeeAmount         string // 手续费金额
	FeeRate           string // 手续费
	Mobile            string // 联系手机
	State             string // 提现状态(ENUM):10 待审核 20 审核通过 30 审核拒绝 40 打款处理中 50 打款成功 60 打款失败 70 已取消
	Remark            string // 用户备注
	FundAccountId     string // 资金账户 id
	BankName          string // 银行名称
	CardName          string // 开户名称
	CardCode          string // 银行账户
	CardType          string // 银行卡类型 DEBIT_CARD:借记卡 CREDIT_CARD:贷记卡 QUASI_CREDIT_CARD:准贷卡 PASSBOOK:存折 UNIT_SETTLE_CARD:单位结算卡 PUBLIC_CARD:对公卡
	BankHeadCode      string // 总行编码
	BankBranchCode    string // 支行编码
	ReceiveType       string // 到账类型 REAL_TIME:实时到账 TWO_HOUR: 2 小时到账 NEXT_DAY: 次日到账
	RequestId         string // 请求号
	RequestTime       string // 请求时间
	OperatorUserId    string // 审核人员
	OperatorTime      string // 审核时间
	OperatorRemark    string // 审核备注
	ChannelState      string // 提现渠道状态
	ChannelFailReason string // 提现渠道失败原因
	Mode              string // 提现方式(ENUM):1-店铺余额提现;2-氢钱包退款
	Notify            string // 通知内容
	Version           string // 乐观锁
	CreatedAt         string //
	UpdatedAt         string //
}

// consumeWithdrawColumns holds the columns for table pay_consume_withdraw.
var consumeWithdrawColumns = ConsumeWithdrawColumns{
	WithdrawId:        "withdraw_id",
	UserId:            "user_id",
	StoreId:           "store_id",
	OrderId:           "order_id",
	OtherRefundNo:     "other_refund_no",
	RequestAmount:     "request_amount",
	ReceiveAmount:     "receive_amount",
	FeeAmount:         "fee_amount",
	FeeRate:           "fee_rate",
	Mobile:            "mobile",
	State:             "state",
	Remark:            "remark",
	FundAccountId:     "fund_account_id",
	BankName:          "bank_name",
	CardName:          "card_name",
	CardCode:          "card_code",
	CardType:          "card_type",
	BankHeadCode:      "bank_head_code",
	BankBranchCode:    "bank_branch_code",
	ReceiveType:       "receive_type",
	RequestId:         "request_id",
	RequestTime:       "request_time",
	OperatorUserId:    "operator_user_id",
	OperatorTime:      "operator_time",
	OperatorRemark:    "operator_remark",
	ChannelState:      "channel_state",
	ChannelFailReason: "channel_fail_reason",
	Mode:              "mode",
	Notify:            "notify",
	Version:           "version",
	CreatedAt:         "created_at",
	UpdatedAt:         "updated_at",
}

// NewConsumeWithdrawDao creates and returns a new DAO object for table data access.
func NewConsumeWithdrawDao() *ConsumeWithdrawDao {
	return &ConsumeWithdrawDao{
		group:   "pay",
		table:   "pay_consume_withdraw",
		columns: consumeWithdrawColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *ConsumeWithdrawDao) DB() gdb.DB {
	return g.DB("default")
}

// Table returns the table name of current dao.
func (dao *ConsumeWithdrawDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *ConsumeWithdrawDao) Columns() ConsumeWithdrawColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *ConsumeWithdrawDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *ConsumeWithdrawDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *ConsumeWithdrawDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}

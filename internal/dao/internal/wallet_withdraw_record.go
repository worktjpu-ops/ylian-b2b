// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// WalletWithdrawRecordDao is the data access object for table pay_wallet_withdraw_record.
type WalletWithdrawRecordDao struct {
	table   string                      // table is the underlying table name of the DAO.
	group   string                      // group is the database configuration group name of current DAO.
	columns WalletWithdrawRecordColumns // columns contains all the column names of Table for convenient usage.
}

// WalletWithdrawRecordColumns defines and stores column names for table pay_wallet_withdraw_record.
type WalletWithdrawRecordColumns struct {
	Pid             string // 自增 id
	StoreId         string // 店铺编号
	WithdrawId      string // 提现申请号
	OrderId         string // 原订单 id
	RefundRequestId string // 请求 id
	OtherRefundNo   string // 其他退款单号
	Amount          string // 交易金额
	State           string // 提现状态:10：退款处理中 20：退款成功 30：退款失败 40:退款关闭,商户通知易宝结束该笔退款后返回该状态 50:退款中断,
	ExtInfo         string // 扩展信息
	CreatedAt       string // 创建时间
	UpdatedAt       string // 更新时间
}

// walletWithdrawRecordColumns holds the columns for table pay_wallet_withdraw_record.
var walletWithdrawRecordColumns = WalletWithdrawRecordColumns{
	Pid:             "pid",
	StoreId:         "store_id",
	WithdrawId:      "withdraw_id",
	OrderId:         "order_id",
	RefundRequestId: "refund_request_id",
	OtherRefundNo:   "other_refund_no",
	Amount:          "amount",
	State:           "state",
	ExtInfo:         "ext_info",
	CreatedAt:       "created_at",
	UpdatedAt:       "updated_at",
}

// NewWalletWithdrawRecordDao creates and returns a new DAO object for table data access.
func NewWalletWithdrawRecordDao() *WalletWithdrawRecordDao {
	return &WalletWithdrawRecordDao{
		group:   "pay",
		table:   "pay_wallet_withdraw_record",
		columns: walletWithdrawRecordColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *WalletWithdrawRecordDao) DB() gdb.DB {
	return g.DB("default")
}

// Table returns the table name of current dao.
func (dao *WalletWithdrawRecordDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *WalletWithdrawRecordDao) Columns() WalletWithdrawRecordColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *WalletWithdrawRecordDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *WalletWithdrawRecordDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *WalletWithdrawRecordDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}

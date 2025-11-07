// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// StoreSetupDao is the data access object for table shop_store_setup.
type StoreSetupDao struct {
	table   string            // table is the underlying table name of the DAO.
	group   string            // group is the database configuration group name of current DAO.
	columns StoreSetupColumns // columns contains all the column names of Table for convenient usage.
}

// StoreSetupColumns defines and stores column names for table shop_store_setup.
type StoreSetupColumns struct {
	StoreId             string // 店铺编号
	IsEnableAudit       string // 是否开启审核功能
	OrderProcess        string // 订单流程
	ReturnProcess       string // 退货流程
	OrderFullPayAudit   string // 订单支付全款时自动审核通过
	OrderFullPayFinance string // 订单支付全款时自动审核通过
	SplitOrder          string // 是否自动拆单
	ShippedExpired      string // 订单发货超时
	ShippedWillExpired  string // 订单发货即将超时
	FriendApplyAudit    string // 好友申请自动通过
	IsWts               string // 是否开启wts
}

// storeSetupColumns holds the columns for table shop_store_setup.
var storeSetupColumns = StoreSetupColumns{
	StoreId:             "store_id",
	IsEnableAudit:       "is_enable_audit",
	OrderProcess:        "order_process",
	ReturnProcess:       "return_process",
	OrderFullPayAudit:   "order_full_pay_audit",
	OrderFullPayFinance: "order_full_pay_finance",
	SplitOrder:          "split_order",
	ShippedExpired:      "shipped_expired",
	ShippedWillExpired:  "shipped_will_expired",
	FriendApplyAudit:    "friend_apply_audit",
	IsWts:               "is_wts",
}

// NewStoreSetupDao creates and returns a new DAO object for table data access.
func NewStoreSetupDao() *StoreSetupDao {
	return &StoreSetupDao{
		group:   "shop",
		table:   "shop_store_setup",
		columns: storeSetupColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *StoreSetupDao) DB() gdb.DB {
	return g.DB("default")
}

// Table returns the table name of current dao.
func (dao *StoreSetupDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *StoreSetupDao) Columns() StoreSetupColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *StoreSetupDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *StoreSetupDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *StoreSetupDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}

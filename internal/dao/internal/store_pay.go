// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// StorePayDao is the data access object for table pay_store_pay.
type StorePayDao struct {
	table   string          // table is the underlying table name of the DAO.
	group   string          // group is the database configuration group name of current DAO.
	columns StorePayColumns // columns contains all the column names of Table for convenient usage.
}

// StorePayColumns defines and stores column names for table pay_store_pay.
type StorePayColumns struct {
	StoreId       string // 店铺编号
	UserPayPasswd string // 支付确认密码
	UserPaySalt   string // salt
}

// storePayColumns holds the columns for table pay_store_pay.
var storePayColumns = StorePayColumns{
	StoreId:       "store_id",
	UserPayPasswd: "user_pay_passwd",
	UserPaySalt:   "user_pay_salt",
}

// NewStorePayDao creates and returns a new DAO object for table data access.
func NewStorePayDao() *StorePayDao {
	return &StorePayDao{
		group:   "pay",
		table:   "pay_store_pay",
		columns: storePayColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *StorePayDao) DB() gdb.DB {
	return g.DB("default")
}

// Table returns the table name of current dao.
func (dao *StorePayDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *StorePayDao) Columns() StorePayColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *StorePayDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *StorePayDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *StorePayDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}

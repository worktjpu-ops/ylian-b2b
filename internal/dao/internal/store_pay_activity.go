// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// StorePayActivityDao is the data access object for table shop_store_pay_activity.
type StorePayActivityDao struct {
	table   string                  // table is the underlying table name of the DAO.
	group   string                  // group is the database configuration group name of current DAO.
	columns StorePayActivityColumns // columns contains all the column names of Table for convenient usage.
}

// StorePayActivityColumns defines and stores column names for table shop_store_pay_activity.
type StorePayActivityColumns struct {
	PayActivityId string //
	StoreId       string //
	PaymentTypeId string //
	CashDiscount  string //
	CreatedAt     string //
	UpdatedAt     string //
}

// storePayActivityColumns holds the columns for table shop_store_pay_activity.
var storePayActivityColumns = StorePayActivityColumns{
	PayActivityId: "pay_activity_id",
	StoreId:       "store_id",
	PaymentTypeId: "payment_type_id",
	CashDiscount:  "cash_discount",
	CreatedAt:     "created_at",
	UpdatedAt:     "updated_at",
}

// NewStorePayActivityDao creates and returns a new DAO object for table data access.
func NewStorePayActivityDao() *StorePayActivityDao {
	return &StorePayActivityDao{
		group:   "shop",
		table:   "shop_store_pay_activity",
		columns: storePayActivityColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *StorePayActivityDao) DB() gdb.DB {
	return g.DB("default")
}

// Table returns the table name of current dao.
func (dao *StorePayActivityDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *StorePayActivityDao) Columns() StorePayActivityColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *StorePayActivityDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *StorePayActivityDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *StorePayActivityDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}

// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// StoreCustomerScopeDao is the data access object for table shop_store_customer_scope.
type StoreCustomerScopeDao struct {
	table   string                    // table is the underlying table name of the DAO.
	group   string                    // group is the database configuration group name of current DAO.
	columns StoreCustomerScopeColumns // columns contains all the column names of Table for convenient usage.
}

// StoreCustomerScopeColumns defines and stores column names for table shop_store_customer_scope.
type StoreCustomerScopeColumns struct {
	ScopeId      string // 主键
	StoreId      string // 供应商编码
	BuyerStoreId string // 客户编码
	ScopeObj     string // 可见范围对象：tag 标签；store 店铺
	ScopeVal     string // 可见范围对象值
}

// storeCustomerScopeColumns holds the columns for table shop_store_customer_scope.
var storeCustomerScopeColumns = StoreCustomerScopeColumns{
	ScopeId:      "scope_id",
	StoreId:      "store_id",
	BuyerStoreId: "buyer_store_id",
	ScopeObj:     "scope_obj",
	ScopeVal:     "scope_val",
}

// NewStoreCustomerScopeDao creates and returns a new DAO object for table data access.
func NewStoreCustomerScopeDao() *StoreCustomerScopeDao {
	return &StoreCustomerScopeDao{
		group:   "shop",
		table:   "shop_store_customer_scope",
		columns: storeCustomerScopeColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *StoreCustomerScopeDao) DB() gdb.DB {
	return g.DB("default")
}

// Table returns the table name of current dao.
func (dao *StoreCustomerScopeDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *StoreCustomerScopeDao) Columns() StoreCustomerScopeColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *StoreCustomerScopeDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *StoreCustomerScopeDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *StoreCustomerScopeDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}

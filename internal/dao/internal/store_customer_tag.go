// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// StoreCustomerTagDao is the data access object for table shop_store_customer_tag.
type StoreCustomerTagDao struct {
	table   string                  // table is the underlying table name of the DAO.
	group   string                  // group is the database configuration group name of current DAO.
	columns StoreCustomerTagColumns // columns contains all the column names of Table for convenient usage.
}

// StoreCustomerTagColumns defines and stores column names for table shop_store_customer_tag.
type StoreCustomerTagColumns struct {
	StoreId      string // 供应商编号
	BuyerStoreId string // 采购商编号
	TagId        string // 分组编号
	CreatedAt    string //
	UpdatedAt    string //
}

// storeCustomerTagColumns holds the columns for table shop_store_customer_tag.
var storeCustomerTagColumns = StoreCustomerTagColumns{
	StoreId:      "store_id",
	BuyerStoreId: "buyer_store_id",
	TagId:        "tag_id",
	CreatedAt:    "created_at",
	UpdatedAt:    "updated_at",
}

// NewStoreCustomerTagDao creates and returns a new DAO object for table data access.
func NewStoreCustomerTagDao() *StoreCustomerTagDao {
	return &StoreCustomerTagDao{
		group:   "shop",
		table:   "shop_store_customer_tag",
		columns: storeCustomerTagColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *StoreCustomerTagDao) DB() gdb.DB {
	return g.DB("default")
}

// Table returns the table name of current dao.
func (dao *StoreCustomerTagDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *StoreCustomerTagDao) Columns() StoreCustomerTagColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *StoreCustomerTagDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *StoreCustomerTagDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *StoreCustomerTagDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}

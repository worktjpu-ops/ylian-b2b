// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// StoreAdminUserTagDao is the data access object for table shop_store_admin_user_tag.
type StoreAdminUserTagDao struct {
	table   string                   // table is the underlying table name of the DAO.
	group   string                   // group is the database configuration group name of current DAO.
	columns StoreAdminUserTagColumns // columns contains all the column names of Table for convenient usage.
}

// StoreAdminUserTagColumns defines and stores column names for table shop_store_admin_user_tag.
type StoreAdminUserTagColumns struct {
	StoreId   string // 供应商/采购商的ID
	TagId     string // 标签序号
	CreatedAt string //
	UpdatedAt string //
}

// storeAdminUserTagColumns holds the columns for table shop_store_admin_user_tag.
var storeAdminUserTagColumns = StoreAdminUserTagColumns{
	StoreId:   "store_id",
	TagId:     "tag_id",
	CreatedAt: "created_at",
	UpdatedAt: "updated_at",
}

// NewStoreAdminUserTagDao creates and returns a new DAO object for table data access.
func NewStoreAdminUserTagDao() *StoreAdminUserTagDao {
	return &StoreAdminUserTagDao{
		group:   "shop",
		table:   "shop_store_admin_user_tag",
		columns: storeAdminUserTagColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *StoreAdminUserTagDao) DB() gdb.DB {
	return g.DB("default")
}

// Table returns the table name of current dao.
func (dao *StoreAdminUserTagDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *StoreAdminUserTagDao) Columns() StoreAdminUserTagColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *StoreAdminUserTagDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *StoreAdminUserTagDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *StoreAdminUserTagDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}

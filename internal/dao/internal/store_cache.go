// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// StoreCacheDao is the data access object for table shop_store_cache.
type StoreCacheDao struct {
	table   string            // table is the underlying table name of the DAO.
	group   string            // group is the database configuration group name of current DAO.
	columns StoreCacheColumns // columns contains all the column names of Table for convenient usage.
}

// StoreCacheColumns defines and stores column names for table shop_store_cache.
type StoreCacheColumns struct {
	Key       string // 缓存key
	Cache     string // 缓存数据
	CreatedAt string //
	UpdatedAt string //
}

// storeCacheColumns holds the columns for table shop_store_cache.
var storeCacheColumns = StoreCacheColumns{
	Key:       "key",
	Cache:     "cache",
	CreatedAt: "created_at",
	UpdatedAt: "updated_at",
}

// NewStoreCacheDao creates and returns a new DAO object for table data access.
func NewStoreCacheDao() *StoreCacheDao {
	return &StoreCacheDao{
		group:   "shop",
		table:   "shop_store_cache",
		columns: storeCacheColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *StoreCacheDao) DB() gdb.DB {
	return g.DB("default")
}

// Table returns the table name of current dao.
func (dao *StoreCacheDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *StoreCacheDao) Columns() StoreCacheColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *StoreCacheDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *StoreCacheDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *StoreCacheDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}

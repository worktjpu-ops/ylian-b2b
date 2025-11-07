// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// StoreAdminTagDao is the data access object for table shop_store_admin_tag.
type StoreAdminTagDao struct {
	table   string               // table is the underlying table name of the DAO.
	group   string               // group is the database configuration group name of current DAO.
	columns StoreAdminTagColumns // columns contains all the column names of Table for convenient usage.
}

// StoreAdminTagColumns defines and stores column names for table shop_store_admin_tag.
type StoreAdminTagColumns struct {
	TagId     string // 标签序号
	TagName   string // 标签名称
	TagState  string // 标签状态(BOOL)： true-启用中 false-已禁用
	StoreType string // 标签类型(ENUM)： 1-采购商店铺; 2-供应商店铺
	CreatedAt string //
	UpdatedAt string //
}

// storeAdminTagColumns holds the columns for table shop_store_admin_tag.
var storeAdminTagColumns = StoreAdminTagColumns{
	TagId:     "tag_id",
	TagName:   "tag_name",
	TagState:  "tag_state",
	StoreType: "store_type",
	CreatedAt: "created_at",
	UpdatedAt: "updated_at",
}

// NewStoreAdminTagDao creates and returns a new DAO object for table data access.
func NewStoreAdminTagDao() *StoreAdminTagDao {
	return &StoreAdminTagDao{
		group:   "shop",
		table:   "shop_store_admin_tag",
		columns: storeAdminTagColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *StoreAdminTagDao) DB() gdb.DB {
	return g.DB("default")
}

// Table returns the table name of current dao.
func (dao *StoreAdminTagDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *StoreAdminTagDao) Columns() StoreAdminTagColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *StoreAdminTagDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *StoreAdminTagDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *StoreAdminTagDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}

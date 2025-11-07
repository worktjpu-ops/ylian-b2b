// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// StoreTagDao is the data access object for table shop_store_tag.
type StoreTagDao struct {
	table   string          // table is the underlying table name of the DAO.
	group   string          // group is the database configuration group name of current DAO.
	columns StoreTagColumns // columns contains all the column names of Table for convenient usage.
}

// StoreTagColumns defines and stores column names for table shop_store_tag.
type StoreTagColumns struct {
	TagId     string // 分组编号
	TagName   string // 分组名称
	StoreId   string // 供应商编号
	SellerId  string // 供应商用户
	TagState  string // 标签状态： 10启用中 20已禁用
	CreatedAt string //
	UpdatedAt string //
	FreeState string // 权益类型：0 无；10 包邮
}

// storeTagColumns holds the columns for table shop_store_tag.
var storeTagColumns = StoreTagColumns{
	TagId:     "tag_id",
	TagName:   "tag_name",
	StoreId:   "store_id",
	SellerId:  "seller_id",
	TagState:  "tag_state",
	CreatedAt: "created_at",
	UpdatedAt: "updated_at",
	FreeState: "free_state",
}

// NewStoreTagDao creates and returns a new DAO object for table data access.
func NewStoreTagDao() *StoreTagDao {
	return &StoreTagDao{
		group:   "shop",
		table:   "shop_store_tag",
		columns: storeTagColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *StoreTagDao) DB() gdb.DB {
	return g.DB("default")
}

// Table returns the table name of current dao.
func (dao *StoreTagDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *StoreTagDao) Columns() StoreTagColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *StoreTagDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *StoreTagDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *StoreTagDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}

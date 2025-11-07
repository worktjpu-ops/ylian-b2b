// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// StoreCartTplDao is the data access object for table shop_store_cart_tpl.
type StoreCartTplDao struct {
	table   string              // table is the underlying table name of the DAO.
	group   string              // group is the database configuration group name of current DAO.
	columns StoreCartTplColumns // columns contains all the column names of Table for convenient usage.
}

// StoreCartTplColumns defines and stores column names for table shop_store_cart_tpl.
type StoreCartTplColumns struct {
	TplId        string // 采购模板编号
	TplName      string // 采购模板名称
	BuyerStoreId string // 卖家店铺编号
	BuyerId      string // 卖家用户
	CreatedAt    string // 创建时间
	UpdatedAt    string // 跟新时间
}

// storeCartTplColumns holds the columns for table shop_store_cart_tpl.
var storeCartTplColumns = StoreCartTplColumns{
	TplId:        "tpl_id",
	TplName:      "tpl_name",
	BuyerStoreId: "buyer_store_id",
	BuyerId:      "buyer_id",
	CreatedAt:    "created_at",
	UpdatedAt:    "updated_at",
}

// NewStoreCartTplDao creates and returns a new DAO object for table data access.
func NewStoreCartTplDao() *StoreCartTplDao {
	return &StoreCartTplDao{
		group:   "shop",
		table:   "shop_store_cart_tpl",
		columns: storeCartTplColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *StoreCartTplDao) DB() gdb.DB {
	return g.DB("default")
}

// Table returns the table name of current dao.
func (dao *StoreCartTplDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *StoreCartTplDao) Columns() StoreCartTplColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *StoreCartTplDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *StoreCartTplDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *StoreCartTplDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}

// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// StoreCartItemDao is the data access object for table trade_store_cart_item.
type StoreCartItemDao struct {
	table   string               // table is the underlying table name of the DAO.
	group   string               // group is the database configuration group name of current DAO.
	columns StoreCartItemColumns // columns contains all the column names of Table for convenient usage.
}

// StoreCartItemColumns defines and stores column names for table trade_store_cart_item.
type StoreCartItemColumns struct {
	StoreId      string // 店铺编号
	ProductId    string // 产品编号
	ItemId       string // 商品编号
	UserId       string // 用户编号
	CartQuantity string // 购买商品数量
	UnitId       string // 单位编码
	CreatedAt    string // 创建时间
	UpdatedAt    string // 跟新时间
}

// storeCartItemColumns holds the columns for table trade_store_cart_item.
var storeCartItemColumns = StoreCartItemColumns{
	StoreId:      "store_id",
	ProductId:    "product_id",
	ItemId:       "item_id",
	UserId:       "user_id",
	CartQuantity: "cart_quantity",
	UnitId:       "unit_id",
	CreatedAt:    "created_at",
	UpdatedAt:    "updated_at",
}

// NewStoreCartItemDao creates and returns a new DAO object for table data access.
func NewStoreCartItemDao() *StoreCartItemDao {
	return &StoreCartItemDao{
		group:   "shop",
		table:   "shop_store_cart_item",
		columns: storeCartItemColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *StoreCartItemDao) DB() gdb.DB {
	return g.DB("default")
}

// Table returns the table name of current dao.
func (dao *StoreCartItemDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *StoreCartItemDao) Columns() StoreCartItemColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *StoreCartItemDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *StoreCartItemDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *StoreCartItemDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}

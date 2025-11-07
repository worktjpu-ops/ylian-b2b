// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// StoreCartTplItemDao is the data access object for table shop_store_cart_tpl_item.
type StoreCartTplItemDao struct {
	table   string                  // table is the underlying table name of the DAO.
	group   string                  // group is the database configuration group name of current DAO.
	columns StoreCartTplItemColumns // columns contains all the column names of Table for convenient usage.
}

// StoreCartTplItemColumns defines and stores column names for table shop_store_cart_tpl_item.
type StoreCartTplItemColumns struct {
	TplItemId    string //
	TplId        string // 采购模板编号
	BuyerStoreId string // 卖家店铺编号
	BuyerId      string // 卖家用户
	ProductId    string // 产品编号
	ItemId       string // 商品编号
	CartQuantity string // 购买商品数量
	CreatedAt    string // 创建时间
	UpdatedAt    string // 跟新时间
}

// storeCartTplItemColumns holds the columns for table shop_store_cart_tpl_item.
var storeCartTplItemColumns = StoreCartTplItemColumns{
	TplItemId:    "tpl_item_id",
	TplId:        "tpl_id",
	BuyerStoreId: "buyer_store_id",
	BuyerId:      "buyer_id",
	ProductId:    "product_id",
	ItemId:       "item_id",
	CartQuantity: "cart_quantity",
	CreatedAt:    "created_at",
	UpdatedAt:    "updated_at",
}

// NewStoreCartTplItemDao creates and returns a new DAO object for table data access.
func NewStoreCartTplItemDao() *StoreCartTplItemDao {
	return &StoreCartTplItemDao{
		group:   "shop",
		table:   "shop_store_cart_tpl_item",
		columns: storeCartTplItemColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *StoreCartTplItemDao) DB() gdb.DB {
	return g.DB("default")
}

// Table returns the table name of current dao.
func (dao *StoreCartTplItemDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *StoreCartTplItemDao) Columns() StoreCartTplItemColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *StoreCartTplItemDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *StoreCartTplItemDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *StoreCartTplItemDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}

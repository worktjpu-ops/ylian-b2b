// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// OrderSubDao is the data access object for table trade_order_sub.
type OrderSubDao struct {
	table   string          // table is the underlying table name of the DAO.
	group   string          // group is the database configuration group name of current DAO.
	columns OrderSubColumns // columns contains all the column names of Table for convenient usage.
}

// OrderSubColumns defines and stores column names for table trade_order_sub.
type OrderSubColumns struct {
	OrderSubId   string // 子订单编号
	OrderId      string // 订单编号
	BuyerId      string // 买家编号
	BuyerStoreId string // 买家店铺编号
	StoreId      string // 卖家店铺编号
	CreatedAt    string // 创建时间
	UpdatedAt    string // 更新时间
}

// orderSubColumns holds the columns for table trade_order_sub.
var orderSubColumns = OrderSubColumns{
	OrderSubId:   "order_sub_id",
	OrderId:      "order_id",
	BuyerId:      "buyer_id",
	BuyerStoreId: "buyer_store_id",
	StoreId:      "store_id",
	CreatedAt:    "created_at",
	UpdatedAt:    "updated_at",
}

// NewOrderSubDao creates and returns a new DAO object for table data access.
func NewOrderSubDao() *OrderSubDao {
	return &OrderSubDao{
		group:   "trade",
		table:   "trade_order_sub",
		columns: orderSubColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *OrderSubDao) DB() gdb.DB {
	return g.DB("default")
}

// Table returns the table name of current dao.
func (dao *OrderSubDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *OrderSubDao) Columns() OrderSubColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *OrderSubDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *OrderSubDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *OrderSubDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}

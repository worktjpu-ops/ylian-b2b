// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// OrderItemInfoDao is the data access object for table trade_order_item_info.
type OrderItemInfoDao struct {
	table   string               // table is the underlying table name of the DAO.
	group   string               // group is the database configuration group name of current DAO.
	columns OrderItemInfoColumns // columns contains all the column names of Table for convenient usage.
}

// OrderItemInfoColumns defines and stores column names for table trade_order_item_info.
type OrderItemInfoColumns struct {
	OrderItemId string // 会员价编号
	SkuSpec     string // 商品规格
	ItemUnit    string // 商品单位
	UnitName    string // 单位名称
}

// orderItemInfoColumns holds the columns for table trade_order_item_info.
var orderItemInfoColumns = OrderItemInfoColumns{
	OrderItemId: "order_item_id",
	SkuSpec:     "sku_spec",
	ItemUnit:    "item_unit",
	UnitName:    "unit_name",
}

// NewOrderItemInfoDao creates and returns a new DAO object for table data access.
func NewOrderItemInfoDao() *OrderItemInfoDao {
	return &OrderItemInfoDao{
		group:   "trade",
		table:   "trade_order_item_info",
		columns: orderItemInfoColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *OrderItemInfoDao) DB() gdb.DB {
	return g.DB("default")
}

// Table returns the table name of current dao.
func (dao *OrderItemInfoDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *OrderItemInfoDao) Columns() OrderItemInfoColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *OrderItemInfoDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *OrderItemInfoDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *OrderItemInfoDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}

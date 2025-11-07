// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// OrderItemReceiveDao is the data access object for table trade_order_item_receive.
type OrderItemReceiveDao struct {
	table   string                  // table is the underlying table name of the DAO.
	group   string                  // group is the database configuration group name of current DAO.
	columns OrderItemReceiveColumns // columns contains all the column names of Table for convenient usage.
}

// OrderItemReceiveColumns defines and stores column names for table trade_order_item_receive.
type OrderItemReceiveColumns struct {
	ReceiveItemId     string // 收货编号
	OrderId           string // 订单编号
	OrderItemId       string // 订单编号
	BuyerId           string // 收货人编号
	BuyerStoreId      string // 买家店铺编号
	StoreId           string // 卖家店铺编号
	ProductId         string // 产品编号
	ProductName       string // 商品名称
	ItemId            string // 货品编号
	ItemName          string // 商品名称
	OrderItemQuantity string // 商品数量
	ReceiveQuantity   string // 商品收货数量
	CreatedAt         string //
	UpdatedAt         string //
}

// orderItemReceiveColumns holds the columns for table trade_order_item_receive.
var orderItemReceiveColumns = OrderItemReceiveColumns{
	ReceiveItemId:     "receive_item_id",
	OrderId:           "order_id",
	OrderItemId:       "order_item_id",
	BuyerId:           "buyer_id",
	BuyerStoreId:      "buyer_store_id",
	StoreId:           "store_id",
	ProductId:         "product_id",
	ProductName:       "product_name",
	ItemId:            "item_id",
	ItemName:          "item_name",
	OrderItemQuantity: "order_item_quantity",
	ReceiveQuantity:   "receive_quantity",
	CreatedAt:         "created_at",
	UpdatedAt:         "updated_at",
}

// NewOrderItemReceiveDao creates and returns a new DAO object for table data access.
func NewOrderItemReceiveDao() *OrderItemReceiveDao {
	return &OrderItemReceiveDao{
		group:   "trade",
		table:   "trade_order_item_receive",
		columns: orderItemReceiveColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *OrderItemReceiveDao) DB() gdb.DB {
	return g.DB("default")
}

// Table returns the table name of current dao.
func (dao *OrderItemReceiveDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *OrderItemReceiveDao) Columns() OrderItemReceiveColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *OrderItemReceiveDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *OrderItemReceiveDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *OrderItemReceiveDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}

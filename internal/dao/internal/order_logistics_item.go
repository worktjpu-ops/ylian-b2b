// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// OrderLogisticsItemDao is the data access object for table trade_order_logistics_item.
type OrderLogisticsItemDao struct {
	table   string                    // table is the underlying table name of the DAO.
	group   string                    // group is the database configuration group name of current DAO.
	columns OrderLogisticsItemColumns // columns contains all the column names of Table for convenient usage.
}

// OrderLogisticsItemColumns defines and stores column names for table trade_order_logistics_item.
type OrderLogisticsItemColumns struct {
	LogisticsItemId string // 物流详情编号
	LogisticId      string // 出货单编号
	StoreId         string //
	OrderId         string // 订单编号
	OrderItemId     string // 订单项编号
	LogisticState   string // 出货单状态：pending 待发货，shipped 已发货，cancel 废弃
	Remark          string // 备注
	ShippingType    string // 发货类型：all 全部发货；part 部分发货
	Quantity        string // 发货数量
	CreatedAt       string //
	UpdatedAt       string //
}

// orderLogisticsItemColumns holds the columns for table trade_order_logistics_item.
var orderLogisticsItemColumns = OrderLogisticsItemColumns{
	LogisticsItemId: "logistics_item_id",
	LogisticId:      "logistic_id",
	StoreId:         "store_id",
	OrderId:         "order_id",
	OrderItemId:     "order_item_id",
	LogisticState:   "logistic_state",
	Remark:          "remark",
	ShippingType:    "shipping_type",
	Quantity:        "quantity",
	CreatedAt:       "created_at",
	UpdatedAt:       "updated_at",
}

// NewOrderLogisticsItemDao creates and returns a new DAO object for table data access.
func NewOrderLogisticsItemDao() *OrderLogisticsItemDao {
	return &OrderLogisticsItemDao{
		group:   "trade",
		table:   "trade_order_logistics_item",
		columns: orderLogisticsItemColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *OrderLogisticsItemDao) DB() gdb.DB {
	return g.DB("default")
}

// Table returns the table name of current dao.
func (dao *OrderLogisticsItemDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *OrderLogisticsItemDao) Columns() OrderLogisticsItemColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *OrderLogisticsItemDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *OrderLogisticsItemDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *OrderLogisticsItemDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}

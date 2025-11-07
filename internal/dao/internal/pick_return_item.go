// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// PickReturnItemDao is the data access object for table trade_pick_return_item.
type PickReturnItemDao struct {
	table   string                // table is the underlying table name of the DAO.
	group   string                // group is the database configuration group name of current DAO.
	columns PickReturnItemColumns // columns contains all the column names of Table for convenient usage.
}

// PickReturnItemColumns defines and stores column names for table trade_pick_return_item.
type PickReturnItemColumns struct {
	Id              string // 出库退单详情编号
	PickReturnId    string // 出库退单编号
	StockBillId     string // 出库单编号
	OrderId         string // 订单编号
	StoreId         string // 店铺编号
	StockBillItemId string //
	ProductId       string // 产品编号
	ItemId          string // 货品编号
	UnitId          string // 单位编号
	ItemName        string // 商品名称
	Quantity        string // 商品数量
	Price           string // 单价
	Remark          string //
	CreatedAt       string //
	UpdatedAt       string //
}

// pickReturnItemColumns holds the columns for table trade_pick_return_item.
var pickReturnItemColumns = PickReturnItemColumns{
	Id:              "id",
	PickReturnId:    "pick_return_id",
	StockBillId:     "stock_bill_id",
	OrderId:         "order_id",
	StoreId:         "store_id",
	StockBillItemId: "stock_bill_item_id",
	ProductId:       "product_id",
	ItemId:          "item_id",
	UnitId:          "unit_id",
	ItemName:        "item_name",
	Quantity:        "quantity",
	Price:           "price",
	Remark:          "remark",
	CreatedAt:       "created_at",
	UpdatedAt:       "updated_at",
}

// NewPickReturnItemDao creates and returns a new DAO object for table data access.
func NewPickReturnItemDao() *PickReturnItemDao {
	return &PickReturnItemDao{
		group:   "trade",
		table:   "trade_pick_return_item",
		columns: pickReturnItemColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *PickReturnItemDao) DB() gdb.DB {
	return g.DB("default")
}

// Table returns the table name of current dao.
func (dao *PickReturnItemDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *PickReturnItemDao) Columns() PickReturnItemColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *PickReturnItemDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *PickReturnItemDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *PickReturnItemDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}

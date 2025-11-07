// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// TransferBillItemDao is the data access object for table stock_transfer_bill_item.
type TransferBillItemDao struct {
	table   string                  // table is the underlying table name of the DAO.
	group   string                  // group is the database configuration group name of current DAO.
	columns TransferBillItemColumns // columns contains all the column names of Table for convenient usage.
}

// TransferBillItemColumns defines and stores column names for table stock_transfer_bill_item.
type TransferBillItemColumns struct {
	BillPriId       string //
	BillId          string // 转仓单
	FromWarehouseId string // 转出仓库
	ToWarehouseId   string // 转入仓库
	StoreId         string // 店铺编号
	CategoryId      string // 产品分类
	ProductId       string // 产品编号
	ItemId          string // 货品编号
	UnitId          string // 单位编号
	ItemName        string // 商品名称
	State           string // 状态: 10-待审核;20-已转出审核；30-已转入审核40-已删除；50-作废
	Quantity        string // 商品数量
	UnitPrice       string // 单价
	Subtotal        string // 小计
	Remark          string // 备注
	CreatedAt       string //
	UpdatedAt       string //
}

// transferBillItemColumns holds the columns for table stock_transfer_bill_item.
var transferBillItemColumns = TransferBillItemColumns{
	BillPriId:       "bill_pri_id",
	BillId:          "bill_id",
	FromWarehouseId: "from_warehouse_id",
	ToWarehouseId:   "to_warehouse_id",
	StoreId:         "store_id",
	CategoryId:      "category_id",
	ProductId:       "product_id",
	ItemId:          "item_id",
	UnitId:          "unit_id",
	ItemName:        "item_name",
	State:           "state",
	Quantity:        "quantity",
	UnitPrice:       "unit_price",
	Subtotal:        "subtotal",
	Remark:          "remark",
	CreatedAt:       "created_at",
	UpdatedAt:       "updated_at",
}

// NewTransferBillItemDao creates and returns a new DAO object for table data access.
func NewTransferBillItemDao() *TransferBillItemDao {
	return &TransferBillItemDao{
		group:   "invoicing",
		table:   "stock_transfer_bill_item",
		columns: transferBillItemColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *TransferBillItemDao) DB() gdb.DB {
	return g.DB("default")
}

// Table returns the table name of current dao.
func (dao *TransferBillItemDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *TransferBillItemDao) Columns() TransferBillItemColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *TransferBillItemDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *TransferBillItemDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *TransferBillItemDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}

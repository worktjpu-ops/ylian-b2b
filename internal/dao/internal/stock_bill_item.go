// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// StockBillItemDao is the data access object for table invoicing_stock_bill_item.
type StockBillItemDao struct {
	table   string               // table is the underlying table name of the DAO.
	group   string               // group is the database configuration group name of current DAO.
	columns StockBillItemColumns // columns contains all the column names of Table for convenient usage.
}

// StockBillItemColumns defines and stores column names for table invoicing_stock_bill_item.
type StockBillItemColumns struct {
	StockBillItemId       string // 编号
	StockBillId           string // 订单编号
	StoreId               string // 店铺编号
	SupplierId            string // 供应商 id
	OrderId               string // 源单号码
	OrderItemId           string // 订单商品表编号
	CategoryId            string // 产品分类
	ProductId             string // 产品编号
	ItemId                string // 货品编号
	UnitId                string // 单位编号
	ItemName              string // 商品名称
	State                 string // 状态: 10-待审核;20-已审核；30-已删除；40-作废
	BillItemQuantity      string // 商品数量
	BillItemUnitPrice     string // 单价
	BillItemSubtotal      string // 小计
	BaseUnitId            string // 基本单位 id
	BaseUnitQuantity      string // 基本单位数量
	WarehouseId           string // 所属仓库
	WarehouseItemQuantity string // 库存量
	BillTypeId            string // 业务类别(ENUM):2750-入库;2700-出库
	TransportTypeId       string // 库存类型(ENUM): StockTransportTypeId
	BillItemRemark        string // 备注
	CreatedAt             string //
	UpdatedAt             string //
}

// stockBillItemColumns holds the columns for table invoicing_stock_bill_item.
var stockBillItemColumns = StockBillItemColumns{
	StockBillItemId:   "stock_bill_item_id",
	StockBillId:       "stock_bill_id",
	StoreId:           "store_id",
	SupplierId:        "supplier_id",
	OrderId:           "order_id",
	OrderItemId:       "order_item_id",
	CategoryId:        "category_id",
	ProductId:         "product_id",
	ItemId:            "item_id",
	UnitId:            "unit_id",
	ItemName:          "item_name",
	State:             "state",
	BillItemQuantity:  "bill_item_quantity",
	BillItemUnitPrice: "bill_item_unit_price",
	BillItemSubtotal:  "bill_item_subtotal",
	BaseUnitId:        "base_unit_id",
	BaseUnitQuantity:  "base_unit_quantity", WarehouseId: "warehouse_id",
	WarehouseItemQuantity: "warehouse_item_quantity",
	BillTypeId:            "bill_type_id",
	TransportTypeId:       "transport_type_id",
	BillItemRemark:        "bill_item_remark",
	CreatedAt:             "created_at",
	UpdatedAt:             "updated_at",
}

// NewStockBillItemDao creates and returns a new DAO object for table data access.
func NewStockBillItemDao() *StockBillItemDao {
	return &StockBillItemDao{
		group:   "invoicing",
		table:   "invoicing_stock_bill_item",
		columns: stockBillItemColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *StockBillItemDao) DB() gdb.DB {
	return g.DB("default")
}

// Table returns the table name of current dao.
func (dao *StockBillItemDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *StockBillItemDao) Columns() StockBillItemColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *StockBillItemDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *StockBillItemDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *StockBillItemDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}

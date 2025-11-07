// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// StocktakingItemDao is the data access object for table invoicing_stocktaking_item.
type StocktakingItemDao struct {
	table   string                 // table is the underlying table name of the DAO.
	group   string                 // group is the database configuration group name of current DAO.
	columns StocktakingItemColumns // columns contains all the column names of Table for convenient usage.
}

// StocktakingItemColumns defines and stores column names for table invoicing_stocktaking_item.
type StocktakingItemColumns struct {
	AuditItemId            string // 库存盘点商品单号
	AuditId                string // 库存盘点编号
	ProductId              string // 商品编号（冗余）
	ItemId                 string // SKU
	UnitId                 string // 商品单位id（冗余）
	WarehouseId            string // 仓库编号
	WarehouseQuantity      string // 库存数量
	AuditQuantity          string // 盘点数量
	DifferenceQuantity     string // 盈亏数量
	CostUnitPrice          string // 成本单价
	DifferenceProfitAmount string // 盈亏金额
	AuditRemark            string // 备注
	StoreId                string // 所属店铺
	CreatedAt              string //
	UpdatedAt              string //
}

// stocktakingItemColumns holds the columns for table invoicing_stocktaking_item.
var stocktakingItemColumns = StocktakingItemColumns{
	AuditItemId:            "audit_item_id",
	AuditId:                "audit_id",
	ProductId:              "product_id",
	ItemId:                 "item_id",
	UnitId:                 "unit_id",
	WarehouseId:            "warehouse_id",
	WarehouseQuantity:      "warehouse_quantity",
	AuditQuantity:          "audit_quantity",
	DifferenceQuantity:     "difference_quantity",
	CostUnitPrice:          "cost_unit_price",
	DifferenceProfitAmount: "difference_profit_amount",
	AuditRemark:            "audit_remark",
	StoreId:                "store_id",
	CreatedAt:              "created_at",
	UpdatedAt:              "updated_at",
}

// NewStocktakingItemDao creates and returns a new DAO object for table data access.
func NewStocktakingItemDao() *StocktakingItemDao {
	return &StocktakingItemDao{
		group:   "invoicing",
		table:   "invoicing_stocktaking_item",
		columns: stocktakingItemColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *StocktakingItemDao) DB() gdb.DB {
	return g.DB("default")
}

// Table returns the table name of current dao.
func (dao *StocktakingItemDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *StocktakingItemDao) Columns() StocktakingItemColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *StocktakingItemDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *StocktakingItemDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *StocktakingItemDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}

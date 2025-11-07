// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// WarehouseItemDao is the data access object for table invoicing_warehouse_item.
type WarehouseItemDao struct {
	table   string               // table is the underlying table name of the DAO.
	group   string               // group is the database configuration group name of current DAO.
	columns WarehouseItemColumns // columns contains all the column names of Table for convenient usage.
}

// WarehouseItemColumns defines and stores column names for table invoicing_warehouse_item.
type WarehouseItemColumns struct {
	Id           string // 仓库商品编号
	ProductId    string // 商品编号（冗余）
	UnitId       string // 商品单位id（冗余）
	ItemId       string // SKU
	CategoryId   string // 所属分类
	WarehouseId  string // 仓库编号
	Cost         string // 成本
	Quantity     string // 数量
	LockQuantity string // 锁定库存:实际库存-锁定库存=可售库存
	QuantityMin  string // 最小库存
	QuantityMax  string // 最大库存
	StoreId      string // 所属店铺
	ZoneCode     string // 区域代码
	RowNum       string // 排号（横向）
	ShelfNum     string // 层号（纵向）
	ColumnNum    string // 列号（深度）
	CreatedAt    string //
	UpdatedAt    string //
}

// warehouseItemColumns holds the columns for table invoicing_warehouse_item.
var warehouseItemColumns = WarehouseItemColumns{
	Id:           "id",
	ProductId:    "product_id",
	UnitId:       "unit_id",
	ItemId:       "item_id",
	CategoryId:   "category_id",
	WarehouseId:  "warehouse_id",
	Cost:         "cost",
	Quantity:     "quantity",
	LockQuantity: "lock_quantity",
	QuantityMin:  "quantity_min",
	QuantityMax:  "quantity_max",
	StoreId:      "store_id",
	ZoneCode:     "zone_code",
	RowNum:       "row_num",
	ShelfNum:     "shelf_num",
	ColumnNum:    "column_num",
	CreatedAt:    "created_at",
	UpdatedAt:    "updated_at",
}

// NewWarehouseItemDao creates and returns a new DAO object for table data access.
func NewWarehouseItemDao() *WarehouseItemDao {
	return &WarehouseItemDao{
		group:   "invoicing",
		table:   "invoicing_warehouse_item",
		columns: warehouseItemColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *WarehouseItemDao) DB() gdb.DB {
	return g.DB("default")
}

// Table returns the table name of current dao.
func (dao *WarehouseItemDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *WarehouseItemDao) Columns() WarehouseItemColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *WarehouseItemDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *WarehouseItemDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *WarehouseItemDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}

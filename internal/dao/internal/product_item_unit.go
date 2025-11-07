// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// ProductItemUnitDao is the data access object for table pt_product_item_unit.
type ProductItemUnitDao struct {
	table   string                 // table is the underlying table name of the DAO.
	group   string                 // group is the database configuration group name of current DAO.
	columns ProductItemUnitColumns // columns contains all the column names of Table for convenient usage.
}

// ProductItemUnitColumns defines and stores column names for table pt_product_item_unit.
type ProductItemUnitColumns struct {
	UnitId            string // 单位编码
	UnitName          string //
	ItemId            string // 商品SKU编号
	ProductId         string // 产品编号
	StoreId           string // 店铺编号
	IsBase            string // 是否基础单位
	UnitPrice         string // 价格
	UnitRate          string // 单位转化关系
	ItemBarcode       string // 条形码
	IsSale            string // 分销单位
	IsPurchase        string // 采购单位
	IsSaleDefault     string // 分销默认单位
	IsPurchaseDefault string // 采购默认单位
	CostPrice         string // 成本价
	MaxSalePrice      string // 最高售价
	MinSalePrice      string // 最低售价
}

// productItemUnitColumns holds the columns for table pt_product_item_unit.
var productItemUnitColumns = ProductItemUnitColumns{
	UnitId:            "unit_id",
	UnitName:          "unit_name",
	ItemId:            "item_id",
	ProductId:         "product_id",
	StoreId:           "store_id",
	IsBase:            "is_base",
	UnitPrice:         "unit_price",
	UnitRate:          "unit_rate",
	ItemBarcode:       "item_barcode",
	IsSale:            "is_sale",
	IsPurchase:        "is_purchase",
	IsSaleDefault:     "is_sale_default",
	IsPurchaseDefault: "is_purchase_default",
	CostPrice:         "cost_price",
	MaxSalePrice:      "max_sale_price",
	MinSalePrice:      "min_sale_price",
}

// NewProductItemUnitDao creates and returns a new DAO object for table data access.
func NewProductItemUnitDao() *ProductItemUnitDao {
	return &ProductItemUnitDao{
		group:   "pt",
		table:   "pt_product_item_unit",
		columns: productItemUnitColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *ProductItemUnitDao) DB() gdb.DB {
	return g.DB("default")
}

// Table returns the table name of current dao.
func (dao *ProductItemUnitDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *ProductItemUnitDao) Columns() ProductItemUnitColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *ProductItemUnitDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *ProductItemUnitDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *ProductItemUnitDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}

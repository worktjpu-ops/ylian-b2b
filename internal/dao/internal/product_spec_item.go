package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// ProductSpecItemDao is the data access object for table pt_product_spec_item.
type ProductSpecItemDao struct {
	table   string                 // table is the underlying table name of the DAO.
	group   string                 // group is the database configuration group name of current DAO.
	columns ProductSpecItemColumns // columns contains all the column names of Table for convenient usage.
}

// ProductSpecItemColumns defines and stores column names for table pt_product_spec_item.
type ProductSpecItemColumns struct {
	SpecItemId   string // 规格值编号
	ItemId       string // 商品SKU编号
	ProductId    string // 产品编号
	StoreId      string // 店铺编号
	SpecId       string // 规格编号
	SpecItemName string // 规格值名称
}

// productSpecItemColumns holds the columns for table pt_product_spec_item.
var productSpecItemColumns = ProductSpecItemColumns{
	SpecItemId:   "spec_item_id",
	ItemId:       "item_id",
	ProductId:    "product_id",
	StoreId:      "store_id",
	SpecId:       "spec_id",
	SpecItemName: "spec_item_name",
}

// NewProductSpecItemDao creates and returns a new DAO object for table data access.
func NewProductSpecItemDao() *ProductSpecItemDao {
	return &ProductSpecItemDao{
		group:   "pt",
		table:   "pt_product_spec_item",
		columns: productSpecItemColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *ProductSpecItemDao) DB() gdb.DB {
	return g.DB("default")
}

// Table returns the table name of current dao.
func (dao *ProductSpecItemDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *ProductSpecItemDao) Columns() ProductSpecItemColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *ProductSpecItemDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *ProductSpecItemDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *ProductSpecItemDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// ProductSpecDao is the data access object for table pt_product_spec.
type ProductSpecDao struct {
	table   string             // table is the underlying table name of the DAO.
	group   string             // group is the database configuration group name of current DAO.
	columns ProductSpecColumns // columns contains all the column names of Table for convenient usage.
}

// ProductSpecColumns defines and stores column names for table pt_product_spec.
type ProductSpecColumns struct {
	SpecId    string // 规格编号
	ProductId string // 商品编号
	StoreId   string // 店铺编号
	SpecName  string // 规格名称
}

// productSpecColumns holds the columns for table pt_product_spec.
var productSpecColumns = ProductSpecColumns{
	SpecId:    "spec_id",
	ProductId: "product_id",
	StoreId:   "store_id",
	SpecName:  "spec_name",
}

// NewProductSpecDao creates and returns a new DAO object for table data access.
func NewProductSpecDao() *ProductSpecDao {
	return &ProductSpecDao{
		group:   "pt",
		table:   "pt_product_spec",
		columns: productSpecColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *ProductSpecDao) DB() gdb.DB {
	return g.DB("default")
}

// Table returns the table name of current dao.
func (dao *ProductSpecDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *ProductSpecDao) Columns() ProductSpecColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *ProductSpecDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *ProductSpecDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *ProductSpecDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}

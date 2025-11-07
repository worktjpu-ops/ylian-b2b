// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// ProductBindTagDao is the data access object for table pt_product_bind_tag.
type ProductBindTagDao struct {
	table   string                // table is the underlying table name of the DAO.
	group   string                // group is the database configuration group name of current DAO.
	columns ProductBindTagColumns // columns contains all the column names of Table for convenient usage.
}

// ProductBindTagColumns defines and stores column names for table pt_product_bind_tag.
type ProductBindTagColumns struct {
	ProductId string // 商品编码
	TagId     string // 标签编码
}

// productBindTagColumns holds the columns for table pt_product_bind_tag.
var productBindTagColumns = ProductBindTagColumns{
	ProductId: "product_id",
	TagId:     "tag_id",
}

// NewProductBindTagDao creates and returns a new DAO object for table data access.
func NewProductBindTagDao() *ProductBindTagDao {
	return &ProductBindTagDao{
		group:   "pt",
		table:   "pt_product_bind_tag",
		columns: productBindTagColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *ProductBindTagDao) DB() gdb.DB {
	return g.DB("default")
}

// Table returns the table name of current dao.
func (dao *ProductBindTagDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *ProductBindTagDao) Columns() ProductBindTagColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *ProductBindTagDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *ProductBindTagDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *ProductBindTagDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}

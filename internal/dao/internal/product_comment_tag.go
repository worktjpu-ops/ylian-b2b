// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// ProductCommentTagDao is the data access object for table pt_product_comment_tag.
type ProductCommentTagDao struct {
	table   string                   // table is the underlying table name of the DAO.
	group   string                   // group is the database configuration group name of current DAO.
	columns ProductCommentTagColumns // columns contains all the column names of Table for convenient usage.
}

// ProductCommentTagColumns defines and stores column names for table pt_product_comment_tag.
type ProductCommentTagColumns struct {
	TagId      string // 标签编码
	TagTitle   string // 标签标题
	TagSort    string // 配置排序:从小到大
	TagEnable  string // 是否启用(BOOL):0-禁用;1-启用
	TagBuildin string // 系统内置(BOOL):1-是; 0-否
}

// productCommentTagColumns holds the columns for table pt_product_comment_tag.
var productCommentTagColumns = ProductCommentTagColumns{
	TagId:      "tag_id",
	TagTitle:   "tag_title",
	TagSort:    "tag_sort",
	TagEnable:  "tag_enable",
	TagBuildin: "tag_buildin",
}

// NewProductCommentTagDao creates and returns a new DAO object for table data access.
func NewProductCommentTagDao() *ProductCommentTagDao {
	return &ProductCommentTagDao{
		group:   "pt",
		table:   "pt_product_comment_tag",
		columns: productCommentTagColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *ProductCommentTagDao) DB() gdb.DB {
	return g.DB("default")
}

// Table returns the table name of current dao.
func (dao *ProductCommentTagDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *ProductCommentTagDao) Columns() ProductCommentTagColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *ProductCommentTagDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *ProductCommentTagDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *ProductCommentTagDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}

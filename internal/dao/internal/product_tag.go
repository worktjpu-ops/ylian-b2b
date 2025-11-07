package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// ProductTagDao is the data access object for table pt_product_tag.
type ProductTagDao struct {
	table   string            // table is the underlying table name of the DAO.
	group   string            // group is the database configuration group name of current DAO.
	columns ProductTagColumns // columns contains all the column names of Table for convenient usage.
}

// ProductTagColumns defines and stores column names for table pt_product_tag.
type ProductTagColumns struct {
	Id        string // 标签编号
	StoreId   string // 店铺编号
	TagName   string // 标签名称
	TagSort   string // 排序
	Enable    string // 是否启用
	BuildIn   string // 是否内置
	CreatedAt string //
	UpdatedAt string //
}

// productTagColumns holds the columns for table pt_product_tag.
var productTagColumns = ProductTagColumns{
	Id:        "id",
	StoreId:   "store_id",
	TagName:   "tag_name",
	TagSort:   "tag_sort",
	Enable:    "enable",
	BuildIn:   "build_in",
	CreatedAt: "created_at",
	UpdatedAt: "updated_at",
}

// NewProductTagDao creates and returns a new DAO object for table data access.
func NewProductTagDao() *ProductTagDao {
	return &ProductTagDao{
		group:   "pt",
		table:   "pt_product_tag",
		columns: productTagColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *ProductTagDao) DB() gdb.DB {
	return g.DB("default")
}

// Table returns the table name of current dao.
func (dao *ProductTagDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *ProductTagDao) Columns() ProductTagColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *ProductTagDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *ProductTagDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *ProductTagDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}

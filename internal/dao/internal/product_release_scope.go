// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// ProductReleaseScopeDao is the data access object for table pt_product_release_scope.
type ProductReleaseScopeDao struct {
	table   string                     // table is the underlying table name of the DAO.
	group   string                     // group is the database configuration group name of current DAO.
	columns ProductReleaseScopeColumns // columns contains all the column names of Table for convenient usage.
}

// ProductReleaseScopeColumns defines and stores column names for table pt_product_release_scope.
type ProductReleaseScopeColumns struct {
	ItemScopeId string // 商品sku发布范围编号
	StoreId     string // 供应商编号
	ItemId      string // 商品SKU编号
	ProductId   string // 商品S编号
	ScopeOpt    string // 可见范围运算：IN 当前分组可见；NOT 当前分组不可见
	ScopeObj    string // 可见范围对象：tag 标签；store 店铺
	ScopeVal    string // 可见范围对象值
	CreatedAt   string //
	UpdatedAt   string //
}

// productReleaseScopeColumns holds the columns for table pt_product_release_scope.
var productReleaseScopeColumns = ProductReleaseScopeColumns{
	ItemScopeId: "item_scope_id",
	StoreId:     "store_id",
	ItemId:      "item_id",
	ProductId:   "product_id",
	ScopeOpt:    "scope_opt",
	ScopeObj:    "scope_obj",
	ScopeVal:    "scope_val",
	CreatedAt:   "created_at",
	UpdatedAt:   "updated_at",
}

// NewProductReleaseScopeDao creates and returns a new DAO object for table data access.
func NewProductReleaseScopeDao() *ProductReleaseScopeDao {
	return &ProductReleaseScopeDao{
		group:   "pt",
		table:   "pt_product_release_scope",
		columns: productReleaseScopeColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *ProductReleaseScopeDao) DB() gdb.DB {
	return g.DB("default")
}

// Table returns the table name of current dao.
func (dao *ProductReleaseScopeDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *ProductReleaseScopeDao) Columns() ProductReleaseScopeColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *ProductReleaseScopeDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *ProductReleaseScopeDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *ProductReleaseScopeDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}

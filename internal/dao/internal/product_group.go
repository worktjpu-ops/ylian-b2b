// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// ProductGroupDao is the data access object for table pt_product_group.
type ProductGroupDao struct {
	table   string              // table is the underlying table name of the DAO.
	group   string              // group is the database configuration group name of current DAO.
	columns ProductGroupColumns // columns contains all the column names of Table for convenient usage.
}

// ProductGroupColumns defines and stores column names for table pt_product_group.
type ProductGroupColumns struct {
	GroupId       string // 分类编号
	StoreId       string //
	GroupParentId string // 分类父编号
	GroupName     string // 分类名称
	GroupImage    string // 分类图片
	GroupSort     string // 排序
	GroupIsEnable string // 是否启用(BOOL):0-不显示;1-显示
	CreatedAt     string //
	UpdatedAt     string //
	IsBuiltIn     string // 是否内置分组
}

// productGroupColumns holds the columns for table pt_product_group.
var productGroupColumns = ProductGroupColumns{
	GroupId:       "group_id",
	StoreId:       "store_id",
	GroupParentId: "group_parent_id",
	GroupName:     "group_name",
	GroupImage:    "group_image",
	GroupSort:     "group_sort",
	GroupIsEnable: "group_is_enable",
	CreatedAt:     "created_at",
	UpdatedAt:     "updated_at",
	IsBuiltIn:     "is_built_in",
}

// NewProductGroupDao creates and returns a new DAO object for table data access.
func NewProductGroupDao() *ProductGroupDao {
	return &ProductGroupDao{
		group:   "pt",
		table:   "pt_product_group",
		columns: productGroupColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *ProductGroupDao) DB() gdb.DB {
	return g.DB("default")
}

// Table returns the table name of current dao.
func (dao *ProductGroupDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *ProductGroupDao) Columns() ProductGroupColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *ProductGroupDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *ProductGroupDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *ProductGroupDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}

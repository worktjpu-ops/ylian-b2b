// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// StoreBusCategoryDao is the data access object for table shop_store_bus_category.
type StoreBusCategoryDao struct {
	table   string                  // table is the underlying table name of the DAO.
	group   string                  // group is the database configuration group name of current DAO.
	columns StoreBusCategoryColumns // columns contains all the column names of Table for convenient usage.
}

// StoreBusCategoryColumns defines and stores column names for table shop_store_bus_category.
type StoreBusCategoryColumns struct {
	CoId       string // 合作城市编号
	StoreId    string // 店铺编号
	CategoryId string // 经营平类编号
	CreatedAt  string //
	UpdatedAt  string //
}

// storeBusCategoryColumns holds the columns for table shop_store_bus_category.
var storeBusCategoryColumns = StoreBusCategoryColumns{
	CoId:       "co_id",
	StoreId:    "store_id",
	CategoryId: "category_id",
	CreatedAt:  "created_at",
	UpdatedAt:  "updated_at",
}

// NewStoreBusCategoryDao creates and returns a new DAO object for table data access.
func NewStoreBusCategoryDao() *StoreBusCategoryDao {
	return &StoreBusCategoryDao{
		group:   "shop",
		table:   "shop_store_bus_category",
		columns: storeBusCategoryColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *StoreBusCategoryDao) DB() gdb.DB {
	return g.DB("default")
}

// Table returns the table name of current dao.
func (dao *StoreBusCategoryDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *StoreBusCategoryDao) Columns() StoreBusCategoryColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *StoreBusCategoryDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *StoreBusCategoryDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *StoreBusCategoryDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}

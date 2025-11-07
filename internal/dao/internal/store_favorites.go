// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// StoreFavoritesDao is the data access object for table shop_store_favorites.
type StoreFavoritesDao struct {
	table   string                // table is the underlying table name of the DAO.
	group   string                // group is the database configuration group name of current DAO.
	columns StoreFavoritesColumns // columns contains all the column names of Table for convenient usage.
}

// StoreFavoritesColumns defines and stores column names for table shop_store_favorites.
type StoreFavoritesColumns struct {
	FStoreId   string // 收藏的店铺编号
	FStoreType string // 店铺类型(ENUM): 1-采购商; 2-供应商店铺
	StoreId    string // 店铺编号
	StoreType  string // 店铺类型(ENUM): 1-采购商; 2-供应商店铺
	UserId     string // 用户编号
	CreatedAt  string // 创建时间
	UpdatedAt  string // 跟新时间
}

// storeFavoritesColumns holds the columns for table shop_store_favorites.
var storeFavoritesColumns = StoreFavoritesColumns{
	FStoreId:   "f_store_id",
	FStoreType: "f_store_type",
	StoreId:    "store_id",
	StoreType:  "store_type",
	UserId:     "user_id",
	CreatedAt:  "created_at",
	UpdatedAt:  "updated_at",
}

// NewStoreFavoritesDao creates and returns a new DAO object for table data access.
func NewStoreFavoritesDao() *StoreFavoritesDao {
	return &StoreFavoritesDao{
		group:   "shop",
		table:   "shop_store_favorites",
		columns: storeFavoritesColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *StoreFavoritesDao) DB() gdb.DB {
	return g.DB("default")
}

// Table returns the table name of current dao.
func (dao *StoreFavoritesDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *StoreFavoritesDao) Columns() StoreFavoritesColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *StoreFavoritesDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *StoreFavoritesDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *StoreFavoritesDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}

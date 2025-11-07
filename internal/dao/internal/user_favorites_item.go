package internal

import (
	"context"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// UserFavoritesItemDao is the data access object for table shop_user_favorites_item.
type UserFavoritesItemDao struct {
	table   string                   // table is the underlying table name of the DAO.
	group   string                   // group is the database configuration group name of current DAO.
	columns UserFavoritesItemColumns // columns contains all the column names of Table for convenient usage.
}

// UserFavoritesItemColumns defines and stores column names for table shop_user_favorites_item.
type UserFavoritesItemColumns struct {
	FavoritesItemId   string // 收藏编号
	UserId            string // 用户编号
	ItemId            string // 商品编号
	FavoritesItemTime string // 收藏时间
	PrimaryKey        string // 主键
}

// userFavoritesItemColumns holds the columns for table shop_user_favorites_item.
var userFavoritesItemColumns = UserFavoritesItemColumns{
	FavoritesItemId:   "favorites_item_id",
	UserId:            "user_id",
	ItemId:            "item_id",
	FavoritesItemTime: "favorites_item_time",
	PrimaryKey:        "favorites_item_id",
}

// NewUserFavoritesItemDao creates and returns a new DAO object for table data access.
func NewUserFavoritesItemDao() *UserFavoritesItemDao {
	return &UserFavoritesItemDao{
		group:   "shop",
		table:   "shop_user_favorites_item",
		columns: userFavoritesItemColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *UserFavoritesItemDao) DB() gdb.DB {
	return g.DB("default")
}

// Table returns the table name of current dao.
func (dao *UserFavoritesItemDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *UserFavoritesItemDao) Columns() UserFavoritesItemColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *UserFavoritesItemDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *UserFavoritesItemDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *UserFavoritesItemDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}

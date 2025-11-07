package internal

import (
	"context"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// UserProductBrowseDao is the data access object for table shop_user_product_browse.
type UserProductBrowseDao struct {
	table   string                   // table is the underlying table name of the DAO.
	group   string                   // group is the database configuration group name of current DAO.
	columns UserProductBrowseColumns // columns contains all the column names of Table for convenient usage.
}

// UserProductBrowseColumns defines and stores column names for table shop_user_product_browse.
type UserProductBrowseColumns struct {
	ProductBrowseId string // 浏览编号
	ItemId          string // 商品编号
	StoreId         string // 店铺编号
	BrowseUserId    string // 会员编号
	BrowseStoreId   string // 会员店铺编号
	BrowseDate      string // 浏览日期
	BrowseTime      string // 浏览时间
	CategoryId      string // 商品分类
}

// userProductBrowseColumns holds the columns for table shop_user_product_browse.
var userProductBrowseColumns = UserProductBrowseColumns{
	ProductBrowseId: "product_browse_id",
	ItemId:          "item_id",
	StoreId:         "store_id",
	BrowseUserId:    "browse_user_id",
	BrowseStoreId:   "browse_store_id",
	BrowseDate:      "browse_date",
	BrowseTime:      "browse_time",
	CategoryId:      "category_id",
}

// NewUserProductBrowseDao creates and returns a new DAO object for table data access.
func NewUserProductBrowseDao() *UserProductBrowseDao {
	return &UserProductBrowseDao{
		group:   "shop",
		table:   "shop_user_product_browse",
		columns: userProductBrowseColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *UserProductBrowseDao) DB() gdb.DB {
	return g.DB("default")
}

// Table returns the table name of current dao.
func (dao *UserProductBrowseDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *UserProductBrowseDao) Columns() UserProductBrowseColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *UserProductBrowseDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *UserProductBrowseDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *UserProductBrowseDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}

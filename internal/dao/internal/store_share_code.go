// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// StoreShareCodeDao is the data access object for table shop_store_share_code.
type StoreShareCodeDao struct {
	table   string                // table is the underlying table name of the DAO.
	group   string                // group is the database configuration group name of current DAO.
	columns StoreShareCodeColumns // columns contains all the column names of Table for convenient usage.
}

// StoreShareCodeColumns defines and stores column names for table shop_store_share_code.
type StoreShareCodeColumns struct {
	ShareCodeId string // 店铺分享链接编码
	StoreId     string // 店铺编号
	SellerId    string // 用户编号
	Code        string // 分享码
	CreatedAt   string // 创建时间
	UpdatedAt   string // 更新时间
	ExpiredAt   string // 过期时间，0默认不过期
}

// storeShareCodeColumns holds the columns for table shop_store_share_code.
var storeShareCodeColumns = StoreShareCodeColumns{
	ShareCodeId: "share_code_id",
	StoreId:     "store_id",
	SellerId:    "seller_id",
	Code:        "code",
	CreatedAt:   "created_at",
	UpdatedAt:   "updated_at",
	ExpiredAt:   "expired_at",
}

// NewStoreShareCodeDao creates and returns a new DAO object for table data access.
func NewStoreShareCodeDao() *StoreShareCodeDao {
	return &StoreShareCodeDao{
		group:   "shop",
		table:   "shop_store_share_code",
		columns: storeShareCodeColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *StoreShareCodeDao) DB() gdb.DB {
	return g.DB("default")
}

// Table returns the table name of current dao.
func (dao *StoreShareCodeDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *StoreShareCodeDao) Columns() StoreShareCodeColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *StoreShareCodeDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *StoreShareCodeDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *StoreShareCodeDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}

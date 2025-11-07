// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// StoreShareRecordDao is the data access object for table shop_store_share_record.
type StoreShareRecordDao struct {
	table   string                  // table is the underlying table name of the DAO.
	group   string                  // group is the database configuration group name of current DAO.
	columns StoreShareRecordColumns // columns contains all the column names of Table for convenient usage.
}

// StoreShareRecordColumns defines and stores column names for table shop_store_share_record.
type StoreShareRecordColumns struct {
	ShareRecordId string // 店铺分享编码
	Code          string // 分享码
	StoreId       string // 店铺编号
	BuyerId       string // 用户编号
	CreatedAt     string // 创建时间
	UpdatedAt     string // 更新时间
}

// storeShareRecordColumns holds the columns for table shop_store_share_record.
var storeShareRecordColumns = StoreShareRecordColumns{
	ShareRecordId: "share_record_id",
	Code:          "code",
	StoreId:       "store_id",
	BuyerId:       "buyer_id",
	CreatedAt:     "created_at",
	UpdatedAt:     "updated_at",
}

// NewStoreShareRecordDao creates and returns a new DAO object for table data access.
func NewStoreShareRecordDao() *StoreShareRecordDao {
	return &StoreShareRecordDao{
		group:   "shop",
		table:   "shop_store_share_record",
		columns: storeShareRecordColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *StoreShareRecordDao) DB() gdb.DB {
	return g.DB("default")
}

// Table returns the table name of current dao.
func (dao *StoreShareRecordDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *StoreShareRecordDao) Columns() StoreShareRecordColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *StoreShareRecordDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *StoreShareRecordDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *StoreShareRecordDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}

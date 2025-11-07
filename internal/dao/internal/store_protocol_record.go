// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// StoreProtocolRecordDao is the data access object for table shop_store_protocol_record.
type StoreProtocolRecordDao struct {
	table   string                     // table is the underlying table name of the DAO.
	group   string                     // group is the database configuration group name of current DAO.
	columns StoreProtocolRecordColumns // columns contains all the column names of Table for convenient usage.
}

// StoreProtocolRecordColumns defines and stores column names for table shop_store_protocol_record.
type StoreProtocolRecordColumns struct {
	Id           string // 协议价记录编号
	StoreId      string // 供应商编号
	BuyerStoreId string // 采购商编号
	SellerId     string // 供应商用户
	Content      string // 记录
	CreatedAt    string //
	UpdatedAt    string //
}

// storeProtocolRecordColumns holds the columns for table shop_store_protocol_record.
var storeProtocolRecordColumns = StoreProtocolRecordColumns{
	Id:           "id",
	StoreId:      "store_id",
	BuyerStoreId: "buyer_store_id",
	SellerId:     "seller_id",
	Content:      "content",
	CreatedAt:    "created_at",
	UpdatedAt:    "updated_at",
}

// NewStoreProtocolRecordDao creates and returns a new DAO object for table data access.
func NewStoreProtocolRecordDao() *StoreProtocolRecordDao {
	return &StoreProtocolRecordDao{
		group:   "shop",
		table:   "shop_store_protocol_record",
		columns: storeProtocolRecordColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *StoreProtocolRecordDao) DB() gdb.DB {
	return g.DB("default")
}

// Table returns the table name of current dao.
func (dao *StoreProtocolRecordDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *StoreProtocolRecordDao) Columns() StoreProtocolRecordColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *StoreProtocolRecordDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *StoreProtocolRecordDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *StoreProtocolRecordDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}

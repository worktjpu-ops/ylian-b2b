// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// StoreFeeDao is the data access object for table shop_store_fee.
type StoreFeeDao struct {
	table   string          // table is the underlying table name of the DAO.
	group   string          // group is the database configuration group name of current DAO.
	columns StoreFeeColumns // columns contains all the column names of Table for convenient usage.
}

// StoreFeeColumns defines and stores column names for table shop_store_fee.
type StoreFeeColumns struct {
	Id        string // 主键
	StoreId   string // 供应商编码
	SrvId     string // 服务ID: 付费服务：平台使用费 PlatformFee；平台基础服务费 BaseSrvFeeRate；诚信经营保证金 DepositFee
	State     string // 状态：10 可用;20 作废
	Detail    string // 配置详情
	IsTrial   string // 是否试用
	StartAt   string // 生效日期
	EndAt     string // 截止日期
	CreatedAt string //
	UpdatedAt string //
}

// storeFeeColumns holds the columns for table shop_store_fee.
var storeFeeColumns = StoreFeeColumns{
	Id:        "id",
	StoreId:   "store_id",
	SrvId:     "srv_id",
	State:     "state",
	Detail:    "detail",
	IsTrial:   "is_trial",
	StartAt:   "start_at",
	EndAt:     "end_at",
	CreatedAt: "created_at",
	UpdatedAt: "updated_at",
}

// NewStoreFeeDao creates and returns a new DAO object for table data access.
func NewStoreFeeDao() *StoreFeeDao {
	return &StoreFeeDao{
		group:   "shop",
		table:   "shop_store_fee",
		columns: storeFeeColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *StoreFeeDao) DB() gdb.DB {
	return g.DB("default")
}

// Table returns the table name of current dao.
func (dao *StoreFeeDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *StoreFeeDao) Columns() StoreFeeColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *StoreFeeDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *StoreFeeDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *StoreFeeDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}

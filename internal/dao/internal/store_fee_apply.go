// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// StoreFeeApplyDao is the data access object for table shop_store_fee_apply.
type StoreFeeApplyDao struct {
	table   string               // table is the underlying table name of the DAO.
	group   string               // group is the database configuration group name of current DAO.
	columns StoreFeeApplyColumns // columns contains all the column names of Table for convenient usage.
}

// StoreFeeApplyColumns defines and stores column names for table shop_store_fee_apply.
type StoreFeeApplyColumns struct {
	ApplyId     string // 主键
	StoreId     string // 供应商编码
	AdminId     string // 操作管理员
	ApplyFrom   string // 申请来源：颖链客服申请 y2y,供应商申请 s2y
	State       string // 状态：10 待审核;20 通过;30 不通过
	Cfg         string // 付费订阅详情： StoreConfigFeeOutput
	IsSoftTrial string // 是否包含pc软件订阅试用
	SalePrice   string // 售价
	PayAmount   string // 实付金额
	ApplyAt     string // 申请日期
	AuditAt     string // 审核日期
	PayAt       string // 支付日期
	CreatedAt   string //
	UpdatedAt   string //
}

// storeFeeApplyColumns holds the columns for table shop_store_fee_apply.
var storeFeeApplyColumns = StoreFeeApplyColumns{
	ApplyId:     "apply_id",
	StoreId:     "store_id",
	AdminId:     "admin_id",
	ApplyFrom:   "apply_from",
	State:       "state",
	Cfg:         "cfg",
	IsSoftTrial: "is_soft_trial",
	SalePrice:   "sale_price",
	PayAmount:   "pay_amount",
	ApplyAt:     "apply_at",
	AuditAt:     "audit_at",
	PayAt:       "pay_at",
	CreatedAt:   "created_at",
	UpdatedAt:   "updated_at",
}

// NewStoreFeeApplyDao creates and returns a new DAO object for table data access.
func NewStoreFeeApplyDao() *StoreFeeApplyDao {
	return &StoreFeeApplyDao{
		group:   "shop",
		table:   "shop_store_fee_apply",
		columns: storeFeeApplyColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *StoreFeeApplyDao) DB() gdb.DB {
	return g.DB("default")
}

// Table returns the table name of current dao.
func (dao *StoreFeeApplyDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *StoreFeeApplyDao) Columns() StoreFeeApplyColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *StoreFeeApplyDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *StoreFeeApplyDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *StoreFeeApplyDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}

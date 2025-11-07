// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// ConsumeRepaymentDao is the data access object for table pay_consume_repayment.
type ConsumeRepaymentDao struct {
	table   string                  // table is the underlying table name of the DAO.
	group   string                  // group is the database configuration group name of current DAO.
	columns ConsumeRepaymentColumns // columns contains all the column names of Table for convenient usage.
}

// ConsumeRepaymentColumns defines and stores column names for table pay_consume_repayment.
type ConsumeRepaymentColumns struct {
	CtrId     string // 还款编号
	OrderIds  string // 订单编号(DOT),最多支32 个
	ExtParam  string // 预留字段，扩展参数
	CreatedAt string // 创建时间
	UpdatedAt string // 更新时间
}

// consumeRepaymentColumns holds the columns for table pay_consume_repayment.
var consumeRepaymentColumns = ConsumeRepaymentColumns{
	CtrId:     "ctr_id",
	OrderIds:  "order_ids",
	ExtParam:  "ext_param",
	CreatedAt: "created_at",
	UpdatedAt: "updated_at",
}

// NewConsumeRepaymentDao creates and returns a new DAO object for table data access.
func NewConsumeRepaymentDao() *ConsumeRepaymentDao {
	return &ConsumeRepaymentDao{
		group:   "pay",
		table:   "pay_consume_repayment",
		columns: consumeRepaymentColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *ConsumeRepaymentDao) DB() gdb.DB {
	return g.DB("default")
}

// Table returns the table name of current dao.
func (dao *ConsumeRepaymentDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *ConsumeRepaymentDao) Columns() ConsumeRepaymentColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *ConsumeRepaymentDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *ConsumeRepaymentDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *ConsumeRepaymentDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}

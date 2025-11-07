// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// OrderReturnLogDao is the data access object for table trade_order_return_log.
type OrderReturnLogDao struct {
	table   string                // table is the underlying table name of the DAO.
	group   string                // group is the database configuration group name of current DAO.
	columns OrderReturnLogColumns // columns contains all the column names of Table for convenient usage.
}

// OrderReturnLogColumns defines and stores column names for table trade_order_return_log.
type OrderReturnLogColumns struct {
	ReturnLogId   string // 售后日志ID
	OrderId       string // 订单ID
	ReturnId      string // 申请的return ID
	ServiceTypeId string // 服务类型(ENUM):1-退款;2-退货;3-换货;4-维修
	StoreType     string // 店铺类型
	StoreId       string // 店铺ID
	UserId        string // 用户ID
	ApplyState    string // 申请状态，10 申请中; 20 已同意; 30 已拒绝
	AuditRemark   string // 审核备注内容
	CreatedAt     string // 创建时间
}

// orderReturnLogColumns holds the columns for table trade_order_return_log.
var orderReturnLogColumns = OrderReturnLogColumns{
	ReturnLogId:   "return_log_id",
	OrderId:       "order_id",
	ReturnId:      "return_id",
	ServiceTypeId: "service_type_id",
	StoreType:     "store_type",
	StoreId:       "store_id",
	UserId:        "user_id",
	ApplyState:    "apply_state",
	AuditRemark:   "audit_remark",
	CreatedAt:     "created_at",
}

// NewOrderReturnLogDao creates and returns a new DAO object for table data access.
func NewOrderReturnLogDao() *OrderReturnLogDao {
	return &OrderReturnLogDao{
		group:   "trade",
		table:   "trade_order_return_log",
		columns: orderReturnLogColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *OrderReturnLogDao) DB() gdb.DB {
	return g.DB("default")
}

// Table returns the table name of current dao.
func (dao *OrderReturnLogDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *OrderReturnLogDao) Columns() OrderReturnLogColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *OrderReturnLogDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *OrderReturnLogDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *OrderReturnLogDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}

// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// PickReturnDao is the data access object for table trade_pick_return.
type PickReturnDao struct {
	table   string            // table is the underlying table name of the DAO.
	group   string            // group is the database configuration group name of current DAO.
	columns PickReturnColumns // columns contains all the column names of Table for convenient usage.
}

// PickReturnColumns defines and stores column names for table trade_pick_return.
type PickReturnColumns struct {
	PickReturnId   string // 出库退单编号
	State          string // 审核状态：100 待审核，200 已审核，300 不通过
	ReceiveState   string // 收货状态：100 未收货，200 部分收货，300 已收货
	PayState       string // 退款状态：100 未退款，200 部分退款，300 已退款
	ReturnSubtotal string // 退单金额
	StoreId        string // 卖家店铺
	BuyerStoreId   string // 买家店铺
	SellerId       string // 卖家编号
	EmployeeId     string // 业务员
	OrderId        string // 订单编号
	StockBillId    string // 出库单编号
	Address        string // 地址
	Remark         string // 备注
	CreatedAt      string //
	UpdatedAt      string //
}

// pickReturnColumns holds the columns for table trade_pick_return.
var pickReturnColumns = PickReturnColumns{
	PickReturnId:   "pick_return_id",
	State:          "state",
	ReceiveState:   "receive_state",
	PayState:       "pay_state",
	ReturnSubtotal: "return_subtotal",
	StoreId:        "store_id",
	BuyerStoreId:   "buyer_store_id",
	SellerId:       "seller_id",
	EmployeeId:     "employee_id",
	OrderId:        "order_id",
	StockBillId:    "stock_bill_id",
	Address:        "address",
	Remark:         "remark",
	CreatedAt:      "created_at",
	UpdatedAt:      "updated_at",
}

// NewPickReturnDao creates and returns a new DAO object for table data access.
func NewPickReturnDao() *PickReturnDao {
	return &PickReturnDao{
		group:   "trade",
		table:   "trade_pick_return",
		columns: pickReturnColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *PickReturnDao) DB() gdb.DB {
	return g.DB("default")
}

// Table returns the table name of current dao.
func (dao *PickReturnDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *PickReturnDao) Columns() PickReturnColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *PickReturnDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *PickReturnDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *PickReturnDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}

// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// SupplierOrderPaymentDao is the data access object for table trade_supplier_order_payment.
type SupplierOrderPaymentDao struct {
	table   string                      // table is the underlying table name of the DAO.
	group   string                      // group is the database configuration group name of current DAO.
	columns SupplierOrderPaymentColumns // columns contains all the column names of Table for convenient usage.
}

// SupplierOrderPaymentColumns defines and stores column names for table trade_supplier_order_payment.
type SupplierOrderPaymentColumns struct {
	PayId         string // id
	StoreId       string // 所属店铺
	UserId        string // 操作用户
	OrderId       string // 订单 id
	Amount        string // 支付金额
	PayTime       string // 付款时间
	PayType       string // 支付方式 现金，银行卡
	Enable        string // 是否作废
	Remark        string // 备注
	VoidRemark    string // 作废备注
	FundAccountId string // 资金账户 id
	RecordId      string // 记录 id
	CreatedAt     string // 创建时间
	UpdatedAt     string // 更新时间
}

// supplierOrderPaymentColumns holds the columns for table trade_supplier_order_payment.
var supplierOrderPaymentColumns = SupplierOrderPaymentColumns{
	PayId:         "pay_id",
	StoreId:       "store_id",
	UserId:        "user_id",
	OrderId:       "order_id",
	Amount:        "amount",
	PayTime:       "pay_time",
	PayType:       "pay_type",
	Enable:        "enable",
	Remark:        "remark",
	VoidRemark:    "void_remark",
	FundAccountId: "fund_account_id",
	RecordId:      "record_id",
	CreatedAt:     "created_at",
	UpdatedAt:     "updated_at",
}

// NewSupplierOrderPaymentDao creates and returns a new DAO object for table data access.
func NewSupplierOrderPaymentDao() *SupplierOrderPaymentDao {
	return &SupplierOrderPaymentDao{
		group:   "trade",
		table:   "trade_supplier_order_payment",
		columns: supplierOrderPaymentColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *SupplierOrderPaymentDao) DB() gdb.DB {
	return g.DB("default")
}

// Table returns the table name of current dao.
func (dao *SupplierOrderPaymentDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *SupplierOrderPaymentDao) Columns() SupplierOrderPaymentColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *SupplierOrderPaymentDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *SupplierOrderPaymentDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *SupplierOrderPaymentDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}

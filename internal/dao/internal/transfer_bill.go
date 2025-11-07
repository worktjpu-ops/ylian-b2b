// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// TransferBillDao is the data access object for table stock_transfer_bill.
type TransferBillDao struct {
	table   string              // table is the underlying table name of the DAO.
	group   string              // group is the database configuration group name of current DAO.
	columns TransferBillColumns // columns contains all the column names of Table for convenient usage.
}

// TransferBillColumns defines and stores column names for table stock_transfer_bill.
type TransferBillColumns struct {
	PriId           string //
	BillId          string // 卡编号
	FromWarehouseId string // 用户编号
	ToWarehouseId   string // 操作用户
	Amount          string // 自定义账户编码
	Remark          string // 卡号账户名称
	ApproverId      string // 银行名称
	ApproveTime     string // 银行卡卡号
	OutApproverId   string // 开户支行名称
	OutApproveTime  string // 银行预留手机号
	CreatorId       string // 开户省份编号
	StoreId         string // 店铺 id
	State           string // 状态: 10-待审核;20-已转出审核；30-已转入审核40-已删除；50-作废
	CreatedAt       string //
	UpdatedAt       string //
}

// transferBillColumns holds the columns for table stock_transfer_bill.
var transferBillColumns = TransferBillColumns{
	PriId:           "pri_id",
	BillId:          "bill_id",
	FromWarehouseId: "from_warehouse_id",
	ToWarehouseId:   "to_warehouse_id",
	Amount:          "amount",
	Remark:          "remark",
	ApproverId:      "approver_id",
	ApproveTime:     "approve_time",
	OutApproverId:   "out_approver_id",
	OutApproveTime:  "out_approve_time",
	CreatorId:       "creator_id",
	StoreId:         "store_id",
	State:           "state",
	CreatedAt:       "created_at",
	UpdatedAt:       "updated_at",
}

// NewTransferBillDao creates and returns a new DAO object for table data access.
func NewTransferBillDao() *TransferBillDao {
	return &TransferBillDao{
		group:   "invoicing",
		table:   "stock_transfer_bill",
		columns: transferBillColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *TransferBillDao) DB() gdb.DB {
	return g.DB("default")
}

// Table returns the table name of current dao.
func (dao *TransferBillDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *TransferBillDao) Columns() TransferBillColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *TransferBillDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *TransferBillDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *TransferBillDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}

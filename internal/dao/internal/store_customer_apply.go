// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// StoreCustomerApplyDao is the data access object for table shop_store_customer_apply.
type StoreCustomerApplyDao struct {
	table   string                    // table is the underlying table name of the DAO.
	group   string                    // group is the database configuration group name of current DAO.
	columns StoreCustomerApplyColumns // columns contains all the column names of Table for convenient usage.
}

// StoreCustomerApplyColumns defines and stores column names for table shop_store_customer_apply.
type StoreCustomerApplyColumns struct {
	ApplyId      string // 申请编号
	StoreId      string // 供应商编号
	SellerId     string // 供应商用户
	BuyerStoreId string // 采购商编号
	BuyerId      string // 采购商用户
	ApplyType    string // 申请类型：b2s 采购商申请; s2b 供应商申请
	ApplyState   string // 申请状态： 10 申请中; 20 已同意; 30 已拒绝
	CreatedAt    string //
	UpdatedAt    string //
}

// storeCustomerApplyColumns holds the columns for table shop_store_customer_apply.
var storeCustomerApplyColumns = StoreCustomerApplyColumns{
	ApplyId:      "apply_id",
	StoreId:      "store_id",
	SellerId:     "seller_id",
	BuyerStoreId: "buyer_store_id",
	BuyerId:      "buyer_id",
	ApplyType:    "apply_type",
	ApplyState:   "apply_state",
	CreatedAt:    "created_at",
	UpdatedAt:    "updated_at",
}

// NewStoreCustomerApplyDao creates and returns a new DAO object for table data access.
func NewStoreCustomerApplyDao() *StoreCustomerApplyDao {
	return &StoreCustomerApplyDao{
		group:   "shop",
		table:   "shop_store_customer_apply",
		columns: storeCustomerApplyColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *StoreCustomerApplyDao) DB() gdb.DB {
	return g.DB("default")
}

// Table returns the table name of current dao.
func (dao *StoreCustomerApplyDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *StoreCustomerApplyDao) Columns() StoreCustomerApplyColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *StoreCustomerApplyDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *StoreCustomerApplyDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *StoreCustomerApplyDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}

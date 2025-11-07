// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// StoreEmployeeDao is the data access object for table shop_store_employee.
type StoreEmployeeDao struct {
	table   string               // table is the underlying table name of the DAO.
	group   string               // group is the database configuration group name of current DAO.
	columns StoreEmployeeColumns // columns contains all the column names of Table for convenient usage.
}

// StoreEmployeeColumns defines and stores column names for table shop_store_employee.
type StoreEmployeeColumns struct {
	EmployeeId   string // 卖家编号
	StoreId      string // 店铺类型(ENUM): 1-卖家店铺; 2-供应商店铺
	UserId       string // 员工编号
	StoreGroupId string // 集团组织编码
	EmployeeNo   string // 员工编码
	CreatedAt    string //
	UpdatedAt    string //
}

// storeEmployeeColumns holds the columns for table shop_store_employee.
var storeEmployeeColumns = StoreEmployeeColumns{
	EmployeeId:   "employee_id",
	StoreId:      "store_id",
	UserId:       "user_id",
	StoreGroupId: "store_group_id",
	EmployeeNo:   "employee_no",
	CreatedAt:    "created_at",
	UpdatedAt:    "updated_at",
}

// NewStoreEmployeeDao creates and returns a new DAO object for table data access.
func NewStoreEmployeeDao() *StoreEmployeeDao {
	return &StoreEmployeeDao{
		group:   "shop",
		table:   "shop_store_employee",
		columns: storeEmployeeColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *StoreEmployeeDao) DB() gdb.DB {
	return g.DB("default")
}

// Table returns the table name of current dao.
func (dao *StoreEmployeeDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *StoreEmployeeDao) Columns() StoreEmployeeColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *StoreEmployeeDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *StoreEmployeeDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *StoreEmployeeDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}

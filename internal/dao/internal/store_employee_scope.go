// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// StoreEmployeeScopeDao is the data access object for table shop_store_employee_scope.
type StoreEmployeeScopeDao struct {
	table   string                    // table is the underlying table name of the DAO.
	group   string                    // group is the database configuration group name of current DAO.
	columns StoreEmployeeScopeColumns // columns contains all the column names of Table for convenient usage.
}

// StoreEmployeeScopeColumns defines and stores column names for table shop_store_employee_scope.
type StoreEmployeeScopeColumns struct {
	Id        string // 主键
	StoreId   string // 供应商编码
	UserId    string // 员工编码
	ScopeObj  string // 范围对象
	ScopeVal  string // 范围值
	CreatedAt string //
	UpdatedAt string //
}

// storeEmployeeScopeColumns holds the columns for table shop_store_employee_scope.
var storeEmployeeScopeColumns = StoreEmployeeScopeColumns{
	Id:        "id",
	StoreId:   "store_id",
	UserId:    "user_id",
	ScopeObj:  "scope_obj",
	ScopeVal:  "scope_val",
	CreatedAt: "created_at",
	UpdatedAt: "updated_at",
}

// NewStoreEmployeeScopeDao creates and returns a new DAO object for table data access.
func NewStoreEmployeeScopeDao() *StoreEmployeeScopeDao {
	return &StoreEmployeeScopeDao{
		group:   "default",
		table:   "shop_store_employee_scope",
		columns: storeEmployeeScopeColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *StoreEmployeeScopeDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of current dao.
func (dao *StoreEmployeeScopeDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *StoreEmployeeScopeDao) Columns() StoreEmployeeScopeColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *StoreEmployeeScopeDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *StoreEmployeeScopeDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *StoreEmployeeScopeDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}

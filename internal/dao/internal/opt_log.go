// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// OptLogDao is the data access object for table sys_opt_log.
type OptLogDao struct {
	table   string        // table is the underlying table name of the DAO.
	group   string        // group is the database configuration group name of current DAO.
	columns OptLogColumns // columns contains all the column names of Table for convenient usage.
}

// OptLogColumns defines and stores column names for table sys_opt_log.
type OptLogColumns struct {
	Id           string // 操作日志ID
	OptStoreId   string // 操作人员所属店铺/门店/集团
	OptStoreType string // 店铺类型
	OptUserId    string // 操作用户
	OptObj       string // 操作对象：buyer_cert 采购商认证；seller_cert 供应商认证；admin_audit 认证审核；protocol_price 协议价
	ObjStoreId   string // 对象所属
	AssocObj     string // 关联的对象: ref sys_opt_log.opt_obj
	AssocId      string // 关联对象ID: ref sys_opt_log.id
	OptResult    string // 操作结果；0 成功，1 失败
	OptErrMsg    string // 操作错误信息
	OptMsg       string // 操作信息
	CreatedAt    string //
	UpdatedAt    string //
}

// optLogColumns holds the columns for table sys_opt_log.
var optLogColumns = OptLogColumns{
	Id:           "id",
	OptStoreId:   "opt_store_id",
	OptStoreType: "opt_store_type",
	OptUserId:    "opt_user_id",
	OptObj:       "opt_obj",
	ObjStoreId:   "obj_store_id",
	AssocObj:     "assoc_obj",
	AssocId:      "assoc_id",
	OptResult:    "opt_result",
	OptErrMsg:    "opt_err_msg",
	OptMsg:       "opt_msg",
	CreatedAt:    "created_at",
	UpdatedAt:    "updated_at",
}

// NewOptLogDao creates and returns a new DAO object for table data access.
func NewOptLogDao() *OptLogDao {
	return &OptLogDao{
		group:   "sys",
		table:   "sys_opt_log",
		columns: optLogColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *OptLogDao) DB() gdb.DB {
	return g.DB("default")
}

// Table returns the table name of current dao.
func (dao *OptLogDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *OptLogDao) Columns() OptLogColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *OptLogDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *OptLogDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *OptLogDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}

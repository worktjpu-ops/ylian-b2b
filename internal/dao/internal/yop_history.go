// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// YopHistoryDao is the data access object for table pay_yop_history.
type YopHistoryDao struct {
	table   string            // table is the underlying table name of the DAO.
	group   string            // group is the database configuration group name of current DAO.
	columns YopHistoryColumns // columns contains all the column names of Table for convenient usage.
}

// YopHistoryColumns defines and stores column names for table pay_yop_history.
type YopHistoryColumns struct {
	Pid       string // 自增 id
	TraceId   string // 请求 id
	Method    string // 请求方法
	Url       string // 请求 url
	ReqBody   string // 请求 body
	ResBody   string // 响应 body
	CallType  string // 请求类型，request、notify
	CreatedAt string // 创建时间
	UpdatedAt string //
}

// yopHistoryColumns holds the columns for table pay_yop_history.
var yopHistoryColumns = YopHistoryColumns{
	Pid:       "pid",
	TraceId:   "trace_id",
	Method:    "method",
	Url:       "url",
	ReqBody:   "req_body",
	ResBody:   "res_body",
	CallType:  "call_type",
	CreatedAt: "created_at",
	UpdatedAt: "updated_at",
}

// NewYopHistoryDao creates and returns a new DAO object for table data access.
func NewYopHistoryDao() *YopHistoryDao {
	return &YopHistoryDao{
		group:   "pay",
		table:   "pay_yop_history",
		columns: yopHistoryColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *YopHistoryDao) DB() gdb.DB {
	return g.DB("default")
}

// Table returns the table name of current dao.
func (dao *YopHistoryDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *YopHistoryDao) Columns() YopHistoryColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *YopHistoryDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *YopHistoryDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *YopHistoryDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}

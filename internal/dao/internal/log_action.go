// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// LogActionDao is the data access object for table sys_log_action.
type LogActionDao struct {
	table   string           // table is the underlying table name of the DAO.
	group   string           // group is the database configuration group name of current DAO.
	columns LogActionColumns // columns contains all the column names of Table for convenient usage.
}

// LogActionColumns defines and stores column names for table sys_log_action.
type LogActionColumns struct {
	LogId        string // 日志编号
	UserId       string // 用户 id
	UserAccount  string // 用户账号
	Username     string // 用户名
	StoreId      string // 店铺 id
	ActionId     string // 行为id，如新增，编辑等
	ActionTypeId string // 操作类型，订单，商品等
	Desc         string // 操作描述
	RelatedId    string // 关联id
	Ext          string // 扩展内容，json 格式
	Url          string // 请求 url
	Method       string // 请求方法
	Request      string // 请求内容
	Response     string // 响应内容
	Ip           string // 操作 IP
	Result       string // 操作结果，是否成功
	TraceId      string // 跟踪 id
	ActionTime   string // 记录时间
	CreatedAt    string // 创建时间
	UpdatedAt    string // 更新时间
}

// logActionColumns holds the columns for table sys_log_action.
var logActionColumns = LogActionColumns{
	LogId:        "log_id",
	UserId:       "user_id",
	UserAccount:  "user_account",
	Username:     "username",
	StoreId:      "store_id",
	ActionId:     "action_id",
	ActionTypeId: "action_type_id",
	Desc:         "desc",
	RelatedId:    "related_id",
	Ext:          "ext",
	Url:          "url",
	Method:       "method",
	Request:      "request",
	Response:     "response",
	Ip:           "ip",
	Result:       "result",
	TraceId:      "trace_id",
	ActionTime:   "action_time",
	CreatedAt:    "created_at",
	UpdatedAt:    "updated_at",
}

// NewLogActionDao creates and returns a new DAO object for table data access.
func NewLogActionDao() *LogActionDao {
	return &LogActionDao{
		group:   "sys",
		table:   "sys_log_action",
		columns: logActionColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *LogActionDao) DB() gdb.DB {
	return g.DB("default")
}

// Table returns the table name of current dao.
func (dao *LogActionDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *LogActionDao) Columns() LogActionColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *LogActionDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *LogActionDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *LogActionDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}

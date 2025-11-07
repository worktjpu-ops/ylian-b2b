package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// UserBindConnectDao is the data access object for table account_user_bind_connect.
type UserBindConnectDao struct {
	table   string                 // table is the underlying table name of the DAO.
	group   string                 // group is the database configuration group name of current DAO.
	columns UserBindConnectColumns // columns contains all the column names of Table for convenient usage.
}

// UserBindConnectColumns defines and stores column names for table account_user_bind_connect.
type UserBindConnectColumns struct {
	BindId       string // 绑定标记
	BindType     string // 绑定类型(EMUN):1-mobile;  2-email;   13-weixin公众号
	UserId       string // 用户编号
	BindTime     string // 绑定时间
	BindNickname string // 用户名称
	BindIcon     string // 用户图标
	BindOpenid   string // 访问编号
	BindUnionid  string // unionid
	BindActive   string // 是否激活(BOOL):0-未激活;1-激活
	DeletedAt    string // 是否删除：0 未删除；1 删除
	UserType     string // 用户类型
}

// userBindConnectColumns holds the columns for table account_user_bind_connect.
var userBindConnectColumns = UserBindConnectColumns{
	BindId:       "bind_id",
	BindType:     "bind_type",
	UserId:       "user_id",
	BindTime:     "bind_time",
	BindNickname: "bind_nickname",
	BindIcon:     "bind_icon",
	BindOpenid:   "bind_openid",
	BindUnionid:  "bind_unionid",
	BindActive:   "bind_active",
	DeletedAt:    "deleted_at",
	UserType:     "user_type",
}

// NewUserBindConnectDao creates and returns a new DAO object for table data access.
func NewUserBindConnectDao() *UserBindConnectDao {
	return &UserBindConnectDao{
		group:   "account",
		table:   "account_user_bind_connect",
		columns: userBindConnectColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *UserBindConnectDao) DB() gdb.DB {
	return g.DB("default")
}

// Table returns the table name of current dao.
func (dao *UserBindConnectDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *UserBindConnectDao) Columns() UserBindConnectColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *UserBindConnectDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *UserBindConnectDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *UserBindConnectDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}

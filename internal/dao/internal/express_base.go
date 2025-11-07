package internal

import (
	"context"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// ExpressBaseDao is the data access object for table sys_express_base.
type ExpressBaseDao struct {
	table   string             // table is the underlying table name of the DAO.
	group   string             // group is the database configuration group name of current DAO.
	columns ExpressBaseColumns // columns contains all the column names of Table for convenient usage.
}

// ExpressBaseColumns defines and stores column names for table sys_express_base.
type ExpressBaseColumns struct {
	ExpressId        string // 快递编号
	ExpressName      string // 快递名称
	ExpressPinyin    string // 快递编码
	ExpressPinyin100 string // 快递公司100
	ExpressSite      string // 快递官网
	ExpressIsFav     string // 是否常用
	ExpressOrder     string // 快递排序:越小越靠前
	ExpressEnable    string // 启用状态(BOOL):0-禁用;1-启用
	PrimaryKey       string // 主键
}

// expressBaseColumns holds the columns for table sys_express_base.
var expressBaseColumns = ExpressBaseColumns{
	ExpressId:        "express_id",
	ExpressName:      "express_name",
	ExpressPinyin:    "express_pinyin",
	ExpressPinyin100: "express_pinyin_100",
	ExpressSite:      "express_site",
	ExpressIsFav:     "express_is_fav",
	ExpressOrder:     "express_order",
	ExpressEnable:    "express_enable",
	PrimaryKey:       "express_id",
}

// NewExpressBaseDao creates and returns a new DAO object for table data access.
func NewExpressBaseDao() *ExpressBaseDao {
	return &ExpressBaseDao{
		group:   "sys",
		table:   "sys_express_base",
		columns: expressBaseColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *ExpressBaseDao) DB() gdb.DB {
	return g.DB("default")
}

// Table returns the table name of current dao.
func (dao *ExpressBaseDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *ExpressBaseDao) Columns() ExpressBaseColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *ExpressBaseDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *ExpressBaseDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *ExpressBaseDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}

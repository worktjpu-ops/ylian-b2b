// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// RechargeLevelDao is the data access object for table pay_recharge_level.
type RechargeLevelDao struct {
	table   string               // table is the underlying table name of the DAO.
	group   string               // group is the database configuration group name of current DAO.
	columns RechargeLevelColumns // columns contains all the column names of Table for convenient usage.
}

// RechargeLevelColumns defines and stores column names for table pay_recharge_level.
type RechargeLevelColumns struct {
	RechargeLevelId          string // 编号
	RechargeLevelName        string // 额度名称
	RechargeLevelImg         string // 图片
	RechargeLevelValue       string // 充值额度
	RechargeLevelGift        string // 额外赠送
	RechargeLevelValidity    string // 有效期:按天计算
	RechargeLevelRate        string // 每日本金利息百分比
	RechargeLevelTime        string // 修改时间
	RechargeLevelRepeat      string // 重复购买(BOOL):0-购买一次;1-不限制
	RechargeLevelDescription string // 描述
	RechargeLevelDuration    string // 有效时长单位为年
}

// rechargeLevelColumns holds the columns for table pay_recharge_level.
var rechargeLevelColumns = RechargeLevelColumns{
	RechargeLevelId:          "recharge_level_id",
	RechargeLevelName:        "recharge_level_name",
	RechargeLevelImg:         "recharge_level_img",
	RechargeLevelValue:       "recharge_level_value",
	RechargeLevelGift:        "recharge_level_gift",
	RechargeLevelValidity:    "recharge_level_validity",
	RechargeLevelRate:        "recharge_level_rate",
	RechargeLevelTime:        "recharge_level_time",
	RechargeLevelRepeat:      "recharge_level_repeat",
	RechargeLevelDescription: "recharge_level_description",
	RechargeLevelDuration:    "recharge_level_duration",
}

// NewRechargeLevelDao creates and returns a new DAO object for table data access.
func NewRechargeLevelDao() *RechargeLevelDao {
	return &RechargeLevelDao{
		group:   "pay",
		table:   "pay_recharge_level",
		columns: rechargeLevelColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *RechargeLevelDao) DB() gdb.DB {
	return g.DB("default")
}

// Table returns the table name of current dao.
func (dao *RechargeLevelDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *RechargeLevelDao) Columns() RechargeLevelColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *RechargeLevelDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *RechargeLevelDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *RechargeLevelDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}

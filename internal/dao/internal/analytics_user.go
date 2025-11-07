package internal

import (
	"context"
	"fmt"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// AnalyticsUserDao is the data access object for table trade_order_info.
type AnalyticsUserDao struct {
	BaseRepository
	table string // table is the underlying table name of the DAO.
	group string // group is the database configuration group name of current DAO
}

// NewAnalyticsUserDao creates and returns a new DAO object for table data access.
func NewAnalyticsUserDao() *AnalyticsUserDao {
	return &AnalyticsUserDao{
		BaseRepository: BaseRepository{
			Table: "trade_order_info",
			Group: "trade",
		},
		group: "trade",
		table: "trade_order_info",
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *AnalyticsUserDao) DB() gdb.DB {
	return g.DB("default")
}

// Group returns the configuration group name of database of current dao.
func (dao *AnalyticsUserDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *AnalyticsUserDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// GetUserTimeLine 查询字段数据
func (dao *AnalyticsUserDao) GetUserTimeLine(ctx context.Context, stime, etime int64) (out gdb.Result, err error) {
	whereSet := ""
	if !g.IsEmpty(stime) && !g.IsEmpty(etime) {
		whereSet = fmt.Sprintf(" AND user_reg_time BETWEEN %d AND %d", stime, etime)
	}

	sql := fmt.Sprintf(` SELECT from_unixtime(round(user_reg_time / 1000), '%%m-%%d') AS time,
            count(*) num
        FROM
            account_user_login
		WHERE 1 %s
        GROUP BY user_reg_date
        ORDER BY user_reg_date`, whereSet)

	out, err = dao.DB().GetAll(ctx, sql)

	if err != nil {
		return out, err
	}

	return out, nil
}

// GetRegUser 查询字段数据
func (dao *AnalyticsUserDao) GetRegUser(ctx context.Context, stime, etime int64) (out interface{}, err error) {
	whereSet := ""
	if !g.IsEmpty(stime) && !g.IsEmpty(etime) {
		whereSet = fmt.Sprintf(" AND user_reg_time BETWEEN %d AND %d", stime, etime)
	}

	sql := fmt.Sprintf(` 
        SELECT
            COUNT(1) AS num
        FROM
            account_user_login
		WHERE 1 %s`, whereSet)

	one, err := dao.DB().GetOne(ctx, sql)

	if err != nil {
		return out, err
	}

	if one["num"] != nil {
		out = one["num"]
	} else {
		out = 0
	}

	return
}

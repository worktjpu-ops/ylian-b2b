package internal

import (
	"context"
	"fmt"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model"
)

// AnalyticsProductDao is the data access object for table trade_order_info.
type AnalyticsProductDao struct {
	BaseRepository
	table string // table is the underlying table name of the DAO.
	group string // group is the database configuration group name of current DAO
}

// NewAnalyticsProductDao creates and returns a new DAO object for table data access.
func NewAnalyticsProductDao() *AnalyticsProductDao {
	return &AnalyticsProductDao{
		BaseRepository: BaseRepository{
			Table: "pt_product_index",
			Group: "pt",
		},
		group: "pt",
		table: "pt_product_index",
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *AnalyticsProductDao) DB() gdb.DB {
	return g.DB("default")
}

// Group returns the configuration group name of database of current dao.
func (dao *AnalyticsProductDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *AnalyticsProductDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// GetProductTimeLine 查询字段数据
func (dao *AnalyticsProductDao) GetProductTimeLine(ctx context.Context, stime, etime int64) (out gdb.Result, err error) {
	whereSet := ""
	if !g.IsEmpty(stime) && !g.IsEmpty(etime) {
		whereSet = fmt.Sprintf(" AND product_add_time BETWEEN %d AND %d", stime, etime)
	}

	sql := fmt.Sprintf(`         SELECT count(*) num,
               from_unixtime(round(product_add_time / 1000), '%%m-%%d') AS time
        FROM pt_product_index
		WHERE 1 %s
        GROUP BY time
        ORDER BY product_add_time`, whereSet)

	out, err = dao.DB().GetAll(ctx, sql)

	if err != nil {
		return out, err
	}

	return out, nil
}

// GetProductNum 查询字段数据
func (dao *AnalyticsProductDao) GetProductNum(ctx context.Context, input *model.AnalyticsProductInput) (out interface{}, err error) {
	whereSet := ""
	if !g.IsEmpty(input.Stime) && !g.IsEmpty(input.Etime) {
		whereSet = fmt.Sprintf(" AND product_add_time BETWEEN %d AND %d", input.Stime, input.Etime)
	}

	if !g.IsEmpty(input.ProductStateId) {
		whereSet = fmt.Sprintf(" AND product_state_id = %d", input.ProductStateId)
	}

	if !g.IsEmpty(input.CategoryId) {
		whereSet = fmt.Sprintf(" AND category_id = %d", input.CategoryId)
	}

	sql := fmt.Sprintf(` 
        SELECT count(*) num
        FROM pt_product_index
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

// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// LogisticsMapPollDao is the data access object for table trade_logistics_map_poll.
type LogisticsMapPollDao struct {
	table   string                  // table is the underlying table name of the DAO.
	group   string                  // group is the database configuration group name of current DAO.
	columns LogisticsMapPollColumns // columns contains all the column names of Table for convenient usage.
}

// LogisticsMapPollColumns defines and stores column names for table trade_logistics_map_poll.
type LogisticsMapPollColumns struct {
	Nu          string // 单号
	LogisticId  string //
	StoreId     string // 发放人店铺编号
	Xstatus     string // 监控状态:polling:监控中，shutdown:结束，abort:中止，updateall：重新推送
	Xbillstatus string // 包括got、sending、check三个状态
	Xmessage    string // 监控状态相关消息
	Message     string // 消息体
	State       string // 快递单当前状态，默认为0在途，1揽收，2疑难，3签收，4退签，5派件，8清关，14拒签等10个主状态
	Status      string // 通讯状态
	Condition   string //
	Ischeck     string // 是否签收标记，0未签收，1已签收，请忽略，明细状态请参考state字段
	Com         string // 快递公司编码,一律用小写字母
	TrailUrl    string // 轨迹地图链接
	ArrivalTime string // 预计到达时间
	TotalTime   string // 平均耗时
	RemainTime  string // 到达还需多少时间
	IsLoop      string // 是否存在环路
	RouteInfo   string //
	Data        string //
	Param       string //
	CreatedAt   string //
	UpdatedAt   string //
}

// logisticsMapPollColumns holds the columns for table trade_logistics_map_poll.
var logisticsMapPollColumns = LogisticsMapPollColumns{
	Nu:          "nu",
	LogisticId:  "logistic_id",
	StoreId:     "store_id",
	Xstatus:     "xstatus",
	Xbillstatus: "xbillstatus",
	Xmessage:    "xmessage",
	Message:     "message",
	State:       "state",
	Status:      "status",
	Condition:   "condition",
	Ischeck:     "ischeck",
	Com:         "com",
	TrailUrl:    "trail_url",
	ArrivalTime: "arrival_time",
	TotalTime:   "total_time",
	RemainTime:  "remain_time",
	IsLoop:      "is_loop",
	RouteInfo:   "route_info",
	Data:        "data",
	Param:       "param",
	CreatedAt:   "created_at",
	UpdatedAt:   "updated_at",
}

// NewLogisticsMapPollDao creates and returns a new DAO object for table data access.
func NewLogisticsMapPollDao() *LogisticsMapPollDao {
	return &LogisticsMapPollDao{
		group:   "trade",
		table:   "trade_logistics_map_poll",
		columns: logisticsMapPollColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *LogisticsMapPollDao) DB() gdb.DB {
	return g.DB("default")
}

// Table returns the table name of current dao.
func (dao *LogisticsMapPollDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *LogisticsMapPollDao) Columns() LogisticsMapPollColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *LogisticsMapPollDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *LogisticsMapPollDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *LogisticsMapPollDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}

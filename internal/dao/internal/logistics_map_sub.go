// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// LogisticsMapSubDao is the data access object for table trade_logistics_map_sub.
type LogisticsMapSubDao struct {
	table   string                 // table is the underlying table name of the DAO.
	group   string                 // group is the database configuration group name of current DAO.
	columns LogisticsMapSubColumns // columns contains all the column names of Table for convenient usage.
}

// LogisticsMapSubColumns defines and stores column names for table trade_logistics_map_sub.
type LogisticsMapSubColumns struct {
	Number       string // 快递单号
	LogisticId   string // 出货单编号
	StoreId      string // 发放人店铺编号
	Key          string // 授权码
	Company      string // 订阅的快递公司的编码
	From         string // 寄件地址
	To           string // 收件地址
	Callbackurl  string // 回调接口
	Salt         string // 签名用随机字符串
	Phone        string // 收寄件人的移动电话号码
	Mapconfigkey string // 地图轨迹模板id
	Resultv2     string // 表示开通行政区域解析功能。空：关闭（默认），3：开通行政区域解析功能以及物流轨迹增加物流状态名称 5: 开通行政解析功能以及物流轨迹增加物流高级状态名称、状态值并且返回出发、目的及当前城市信息
	ReturnCode   string // 返回状态码
	Message      string //
	CreatedAt    string //
	UpdatedAt    string //
}

// logisticsMapSubColumns holds the columns for table trade_logistics_map_sub.
var logisticsMapSubColumns = LogisticsMapSubColumns{
	Number:       "number",
	LogisticId:   "logistic_id",
	StoreId:      "store_id",
	Key:          "key",
	Company:      "company",
	From:         "from",
	To:           "to",
	Callbackurl:  "callbackurl",
	Salt:         "salt",
	Phone:        "phone",
	Mapconfigkey: "mapConfigKey",
	Resultv2:     "resultv2",
	ReturnCode:   "return_code",
	Message:      "message",
	CreatedAt:    "created_at",
	UpdatedAt:    "updated_at",
}

// NewLogisticsMapSubDao creates and returns a new DAO object for table data access.
func NewLogisticsMapSubDao() *LogisticsMapSubDao {
	return &LogisticsMapSubDao{
		group:   "trade",
		table:   "trade_logistics_map_sub",
		columns: logisticsMapSubColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *LogisticsMapSubDao) DB() gdb.DB {
	return g.DB("default")
}

// Table returns the table name of current dao.
func (dao *LogisticsMapSubDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *LogisticsMapSubDao) Columns() LogisticsMapSubColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *LogisticsMapSubDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *LogisticsMapSubDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *LogisticsMapSubDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}

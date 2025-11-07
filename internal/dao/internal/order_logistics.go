package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// OrderLogisticsDao is the data access object for table trade_order_logistics.
type OrderLogisticsDao struct {
	table   string                // table is the underlying table name of the DAO.
	group   string                // group is the database configuration group name of current DAO.
	columns OrderLogisticsColumns // columns contains all the column names of Table for convenient usage.
}

// OrderLogisticsColumns defines and stores column names for table trade_order_logistics.
type OrderLogisticsColumns struct {
	LogisticId      string // 出货单编号
	StoreId         string //
	OrderId         string // 订单编号
	LogisticState   string // 出货单状态：pending 待发货，shipped 已发货，cancel 废弃
	DeliveryTypeId  string // 配送方式
	ExpressNum      string // 快递单号
	ExpressId       string // 快递编号
	ExpressName     string // 快递名称
	LogisticsSrv    string // 物流查询服务公司：快递100
	LogisticsState  string // 物流状态
	LogisticsRemark string // 物流备注
	Other           string //
	CreatedAt       string //
	UpdatedAt       string //
	StockBillId     string // 出库单编号
}

// orderLogisticsColumns holds the columns for table trade_order_logistics.
var orderLogisticsColumns = OrderLogisticsColumns{
	LogisticId:      "logistic_id",
	StoreId:         "store_id",
	OrderId:         "order_id",
	LogisticState:   "logistic_state",
	DeliveryTypeId:  "delivery_type_id",
	ExpressNum:      "express_num",
	ExpressId:       "express_id",
	ExpressName:     "express_name",
	LogisticsSrv:    "logistics_srv",
	LogisticsState:  "logistics_state",
	LogisticsRemark: "logistics_remark",
	Other:           "other",
	CreatedAt:       "created_at",
	UpdatedAt:       "updated_at",
	StockBillId:     "stock_bill_id",
}

// NewOrderLogisticsDao creates and returns a new DAO object for table data access.
func NewOrderLogisticsDao() *OrderLogisticsDao {
	return &OrderLogisticsDao{
		group:   "trade",
		table:   "trade_order_logistics",
		columns: orderLogisticsColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *OrderLogisticsDao) DB() gdb.DB {
	return g.DB("default")
}

// Table returns the table name of current dao.
func (dao *OrderLogisticsDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *OrderLogisticsDao) Columns() OrderLogisticsColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *OrderLogisticsDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *OrderLogisticsDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *OrderLogisticsDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}

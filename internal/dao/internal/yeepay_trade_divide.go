// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// YeepayTradeDivideDao is the data access object for table pay_yeepay_trade_divide.
type YeepayTradeDivideDao struct {
	table   string                   // table is the underlying table name of the DAO.
	group   string                   // group is the database configuration group name of current DAO.
	columns YeepayTradeDivideColumns // columns contains all the column names of Table for convenient usage.
}

// YeepayTradeDivideColumns defines and stores column names for table pay_yeepay_trade_divide.
type YeepayTradeDivideColumns struct {
	Pid                  string // 自增 id
	StoreId              string // 店铺 id
	OrderId              string // 订单 id
	DivideRequestId      string // 商户分账请求号
	MerchantNo           string // 商户号
	Amount               string // 商户分账金额
	DivideDetailNo       string // 易宝分账明细单号
	DivideDetail         string // 分账详情 divideDetailNo:易宝分账明细单号 ledgerNo  分账接收方编号 amount 分账金额 divideDetailDesc 分账说明
	Status               string // 分账状态
	YopCreateDate        string // 分账申请时间
	YopDivideSuccessDate string // 分账完成时间
	CreatedAt            string // 创建时间
	UpdatedAt            string // 更新时间
}

// yeepayTradeDivideColumns holds the columns for table pay_yeepay_trade_divide.
var yeepayTradeDivideColumns = YeepayTradeDivideColumns{
	Pid:                  "pid",
	StoreId:              "store_id",
	OrderId:              "order_id",
	DivideRequestId:      "divide_request_id",
	MerchantNo:           "merchant_no",
	Amount:               "amount",
	DivideDetailNo:       "divide_detail_no",
	DivideDetail:         "divide_detail",
	Status:               "status",
	YopCreateDate:        "yop_create_date",
	YopDivideSuccessDate: "yop_divide_success_date",
	CreatedAt:            "created_at",
	UpdatedAt:            "updated_at",
}

// NewYeepayTradeDivideDao creates and returns a new DAO object for table data access.
func NewYeepayTradeDivideDao() *YeepayTradeDivideDao {
	return &YeepayTradeDivideDao{
		group:   "pay",
		table:   "pay_yeepay_trade_divide",
		columns: yeepayTradeDivideColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *YeepayTradeDivideDao) DB() gdb.DB {
	return g.DB("default")
}

// Table returns the table name of current dao.
func (dao *YeepayTradeDivideDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *YeepayTradeDivideDao) Columns() YeepayTradeDivideColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *YeepayTradeDivideDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *YeepayTradeDivideDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *YeepayTradeDivideDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}

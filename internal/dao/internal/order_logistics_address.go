// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// OrderLogisticsAddressDao is the data access object for table trade_order_logistics_address.
type OrderLogisticsAddressDao struct {
	table   string                       // table is the underlying table name of the DAO.
	group   string                       // group is the database configuration group name of current DAO.
	columns OrderLogisticsAddressColumns // columns contains all the column names of Table for convenient usage.
}

// OrderLogisticsAddressColumns defines and stores column names for table trade_order_logistics_address.
type OrderLogisticsAddressColumns struct {
	Id          string // 发货地址编号
	AddressType string // 地址类型：shipping 发货地址；return 退货地址
	LogisticId  string //
	OrderId     string // 订单编号
	Name        string // 联系人
	Intl        string // 国家编码
	Mobile      string // 手机号码
	Telephone   string // 联系电话
	ProvinceId  string // 省编号
	Province    string // 省份
	CityId      string // 市编号
	City        string // 市
	CountyId    string // 县
	County      string // 县区
	Address     string // 详细地址
	Postalcode  string // 邮政编码
}

// orderLogisticsAddressColumns holds the columns for table trade_order_logistics_address.
var orderLogisticsAddressColumns = OrderLogisticsAddressColumns{
	Id:          "id",
	AddressType: "address_type",
	LogisticId:  "logistic_id",
	OrderId:     "order_id",
	Name:        "name",
	Intl:        "intl",
	Mobile:      "mobile",
	Telephone:   "telephone",
	ProvinceId:  "province_id",
	Province:    "province",
	CityId:      "city_id",
	City:        "city",
	CountyId:    "county_id",
	County:      "county",
	Address:     "address",
	Postalcode:  "postalcode",
}

// NewOrderLogisticsAddressDao creates and returns a new DAO object for table data access.
func NewOrderLogisticsAddressDao() *OrderLogisticsAddressDao {
	return &OrderLogisticsAddressDao{
		group:   "trade",
		table:   "trade_order_logistics_address",
		columns: orderLogisticsAddressColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *OrderLogisticsAddressDao) DB() gdb.DB {
	return g.DB("default")
}

// Table returns the table name of current dao.
func (dao *OrderLogisticsAddressDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *OrderLogisticsAddressDao) Columns() OrderLogisticsAddressColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *OrderLogisticsAddressDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *OrderLogisticsAddressDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *OrderLogisticsAddressDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}

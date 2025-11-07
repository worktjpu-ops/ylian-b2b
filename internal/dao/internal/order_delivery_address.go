package internal

import (
	"context"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// OrderDeliveryAddressDao is the data access object for table trade_order_delivery_address.
type OrderDeliveryAddressDao struct {
	table   string                      // table is the underlying table name of the DAO.
	group   string                      // group is the database configuration group name of current DAO.
	columns OrderDeliveryAddressColumns // columns contains all the column names of Table for convenient usage.
}

// OrderDeliveryAddressColumns defines and stores column names for table trade_order_delivery_address.
type OrderDeliveryAddressColumns struct {
	OrderId      string // 订单编号
	DaName       string // 联系人
	DaIntl       string // 国家编码
	DaMobile     string // 手机号码
	DaTelephone  string // 联系电话
	DaProvinceId string // 省编号
	DaProvince   string // 省份
	DaCityId     string // 市编号
	DaCity       string // 市
	DaCountyId   string // 县
	DaCounty     string // 县区
	DaAddress    string // 详细地址
	DaPostalcode string // 邮政编码
	DaTagName    string // 地址标签：家里、公司等等
	DaTime       string // 添加时间
	DaLongitude  string // 经度
	DaLatitude   string // 纬读
	PrimaryKey   string // 主键
}

// orderDeliveryAddressColumns holds the columns for table trade_order_delivery_address.
var orderDeliveryAddressColumns = OrderDeliveryAddressColumns{
	OrderId:      "order_id",
	DaName:       "da_name",
	DaIntl:       "da_intl",
	DaMobile:     "da_mobile",
	DaTelephone:  "da_telephone",
	DaProvinceId: "da_province_id",
	DaProvince:   "da_province",
	DaCityId:     "da_city_id",
	DaCity:       "da_city",
	DaCountyId:   "da_county_id",
	DaCounty:     "da_county",
	DaAddress:    "da_address",
	DaPostalcode: "da_postalcode",
	DaTagName:    "da_tag_name",
	DaTime:       "da_time",
	DaLongitude:  "da_longitude",
	DaLatitude:   "da_latitude",
	PrimaryKey:   "order_id",
}

// NewOrderDeliveryAddressDao creates and returns a new DAO object for table data access.
func NewOrderDeliveryAddressDao() *OrderDeliveryAddressDao {
	return &OrderDeliveryAddressDao{
		group:   "trade",
		table:   "trade_order_delivery_address",
		columns: orderDeliveryAddressColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *OrderDeliveryAddressDao) DB() gdb.DB {
	return g.DB("default")
}

// Table returns the table name of current dao.
func (dao *OrderDeliveryAddressDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *OrderDeliveryAddressDao) Columns() OrderDeliveryAddressColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *OrderDeliveryAddressDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *OrderDeliveryAddressDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *OrderDeliveryAddressDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}

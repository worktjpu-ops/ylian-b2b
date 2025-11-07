package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// StoreShippingAddressDao is the data access object for table shop_store_shipping_address.
type StoreShippingAddressDao struct {
	table   string                      // table is the underlying table name of the DAO.
	group   string                      // group is the database configuration group name of current DAO.
	columns StoreShippingAddressColumns // columns contains all the column names of Table for convenient usage.
}

// StoreShippingAddressColumns defines and stores column names for table shop_store_shipping_address.
type StoreShippingAddressColumns struct {
	SsId         string // 地址编号
	StoreId      string // 所属店铺
	SsType       string // 地址类型(ENUM):1-发货地址，2-收获地址，20-客户收货地址
	SsName       string // 联系人
	SsIntl       string // 国家编码
	SsMobile     string // 手机号码
	SsTelephone  string // 联系电话
	SsContacter  string // 联系人(未启用)
	SsPostalcode string // 邮编
	SsProvinceId string // 省编号
	SsProvince   string // 省份
	SsCityId     string // 市编号
	SsCity       string // 市
	SsCountyId   string // 县
	SsCounty     string // 县区
	SsAddress    string // 详细地址:不必重复填写地区
	SsTagName    string // 地址标签(ENUM):1001-家里;1002-公司
	SsLongitude  string // 经度
	SsLatitude   string // 纬读
	CreatedAt    string // 添加时间
	UpdatedAt    string // 更新时间
	SsIsDefault  string // 默认地址(ENUM):0-否;1-是
	CustomerId   string // 客户编码
}

// storeShippingAddressColumns holds the columns for table shop_store_shipping_address.
var storeShippingAddressColumns = StoreShippingAddressColumns{
	SsId:         "ss_id",
	StoreId:      "store_id",
	SsType:       "ss_type",
	SsName:       "ss_name",
	SsIntl:       "ss_intl",
	SsMobile:     "ss_mobile",
	SsTelephone:  "ss_telephone",
	SsContacter:  "ss_contacter",
	SsPostalcode: "ss_postalcode",
	SsProvinceId: "ss_province_id",
	SsProvince:   "ss_province",
	SsCityId:     "ss_city_id",
	SsCity:       "ss_city",
	SsCountyId:   "ss_county_id",
	SsCounty:     "ss_county",
	SsAddress:    "ss_address",
	SsTagName:    "ss_tag_name",
	SsLongitude:  "ss_longitude",
	SsLatitude:   "ss_latitude",
	CreatedAt:    "created_at",
	UpdatedAt:    "updated_at",
	SsIsDefault:  "ss_is_default",
	CustomerId:   "customer_id",
}

// NewStoreShippingAddressDao creates and returns a new DAO object for table data access.
func NewStoreShippingAddressDao() *StoreShippingAddressDao {
	return &StoreShippingAddressDao{
		group:   "shop",
		table:   "shop_store_shipping_address",
		columns: storeShippingAddressColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *StoreShippingAddressDao) DB() gdb.DB {
	return g.DB("default")
}

// Table returns the table name of current dao.
func (dao *StoreShippingAddressDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *StoreShippingAddressDao) Columns() StoreShippingAddressColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *StoreShippingAddressDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *StoreShippingAddressDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *StoreShippingAddressDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}

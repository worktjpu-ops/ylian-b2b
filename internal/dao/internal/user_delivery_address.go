package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// UserDeliveryAddressDao is the data access object for table account_user_delivery_address.
type UserDeliveryAddressDao struct {
	table   string                     // table is the underlying table name of the DAO.
	group   string                     // group is the database configuration group name of current DAO.
	columns UserDeliveryAddressColumns // columns contains all the column names of Table for convenient usage.
}

// UserDeliveryAddressColumns defines and stores column names for table account_user_delivery_address.
type UserDeliveryAddressColumns struct {
	SsId         string // 地址编号
	UserId       string // 所属账号
	SsType       string // 地址类型(ENUM):2-发货地址;1-收获地址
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
	SsIsDefault  string // 默认地址(ENUM):0-否;1-是
	CreatedAt    string // 添加时间
	UpdatedAt    string // 更新时间
}

// userDeliveryAddressColumns holds the columns for table account_user_delivery_address.
var userDeliveryAddressColumns = UserDeliveryAddressColumns{
	SsId:         "ss_id",
	UserId:       "user_id",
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
	SsIsDefault:  "ss_is_default",
	CreatedAt:    "created_at",
	UpdatedAt:    "updated_at",
}

// NewUserDeliveryAddressDao creates and returns a new DAO object for table data access.
func NewUserDeliveryAddressDao() *UserDeliveryAddressDao {
	return &UserDeliveryAddressDao{
		group:   "account",
		table:   "account_user_delivery_address",
		columns: userDeliveryAddressColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *UserDeliveryAddressDao) DB() gdb.DB {
	return g.DB("default")
}

// Table returns the table name of current dao.
func (dao *UserDeliveryAddressDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *UserDeliveryAddressDao) Columns() UserDeliveryAddressColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *UserDeliveryAddressDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *UserDeliveryAddressDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *UserDeliveryAddressDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}

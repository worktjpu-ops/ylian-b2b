package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// StoreShippingAddress is the golang structure for table store_shipping_address.
type StoreShippingAddress struct {
	SsId         uint        `json:"ss_id"          `                      // 地址编号
	SsType       uint        `json:"ss_type"        `                      // 地址类型(ENUM):1-发货地址，2-收获地址，20-客户收货地址
	SsName       string      `json:"ss_name"        `                      // 联系人
	SsIntl       string      `json:"ss_intl"        `                      // 国家编码
	SsMobile     string      `json:"ss_mobile"      `                      // 手机号码
	SsTelephone  string      `json:"ss_telephone"   `                      // 联系电话
	SsContacter  string      `json:"ss_contacter"   `                      // 联系人(未启用)
	SsPostalcode string      `json:"ss_postalcode"  `                      // 邮编
	SsProvinceId uint        `json:"ss_province_id" `                      // 省编号
	SsProvince   string      `json:"ss_province"    `                      // 省份
	SsCityId     uint        `json:"ss_city_id"     `                      // 市编号
	SsCity       string      `json:"ss_city"        `                      // 市
	SsCountyId   uint        `json:"ss_county_id"   `                      // 县
	SsCounty     string      `json:"ss_county"      `                      // 县区
	SsAddress    string      `json:"ss_address"     `                      // 详细地址:不必重复填写地区
	SsTagName    string      `json:"ss_tag_name"    `                      // 地址标签
	SsLongitude  float64     `json:"ss_longitude"   `                      // 经度
	SsLatitude   float64     `json:"ss_latitude"    `                      // 纬读
	SsIsDefault  bool        `json:"ss_is_default"  `                      // 默认地址(ENUM):0-否;1-是
	StoreId      uint        `json:"store_id"       `                      // 所属店铺
	CreatedAt    *gtime.Time `json:"created_at"     `                      // 添加时间
	UpdatedAt    *gtime.Time `json:"updated_at"     `                      // 更新时间
	CustomerId   int64       `json:"customer_id"    orm:"customer_id"    ` // 客户编码
}

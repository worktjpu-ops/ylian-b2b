// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// UserDeliveryAddress is the golang structure for table user_delivery_address.
type UserDeliveryAddress struct {
	SsId         int64       `json:"ss_id"          orm:"ss_id"          ` // 地址编号
	UserId       uint        `json:"user_id"        orm:"user_id"        ` // 所属账号
	SsType       int         `json:"ss_type"        orm:"ss_type"        ` // 地址类型(ENUM):2-发货地址;1-收获地址
	SsName       string      `json:"ss_name"        orm:"ss_name"        ` // 联系人
	SsIntl       string      `json:"ss_intl"        orm:"ss_intl"        ` // 国家编码
	SsMobile     string      `json:"ss_mobile"      orm:"ss_mobile"      ` // 手机号码
	SsTelephone  string      `json:"ss_telephone"   orm:"ss_telephone"   ` // 联系电话
	SsContacter  string      `json:"ss_contacter"   orm:"ss_contacter"   ` // 联系人(未启用)
	SsPostalcode string      `json:"ss_postalcode"  orm:"ss_postalcode"  ` // 邮编
	SsProvinceId int64       `json:"ss_province_id" orm:"ss_province_id" ` // 省编号
	SsProvince   string      `json:"ss_province"    orm:"ss_province"    ` // 省份
	SsCityId     int64       `json:"ss_city_id"     orm:"ss_city_id"     ` // 市编号
	SsCity       string      `json:"ss_city"        orm:"ss_city"        ` // 市
	SsCountyId   int64       `json:"ss_county_id"   orm:"ss_county_id"   ` // 县
	SsCounty     string      `json:"ss_county"      orm:"ss_county"      ` // 县区
	SsAddress    string      `json:"ss_address"     orm:"ss_address"     ` // 详细地址:不必重复填写地区
	SsTagName    string      `json:"ss_tag_name"    orm:"ss_tag_name"    ` // 地址标签(ENUM):1001-家里;1002-公司
	SsLongitude  float64     `json:"ss_longitude"   orm:"ss_longitude"   ` // 经度
	SsLatitude   float64     `json:"ss_latitude"    orm:"ss_latitude"    ` // 纬读
	SsIsDefault  bool        `json:"ss_is_default"  orm:"ss_is_default"  ` // 默认地址(ENUM):0-否;1-是
	CreatedAt    *gtime.Time `json:"created_at"     orm:"created_at"     ` // 添加时间
	UpdatedAt    *gtime.Time `json:"updated_at"     orm:"updated_at"     ` // 更新时间
}

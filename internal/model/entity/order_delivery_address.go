package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// OrderDeliveryAddress is the golang structure for table order_delivery_address.
type OrderDeliveryAddress struct {
	OrderId      string      `json:"order_id"       ` // 订单编号
	DaName       string      `json:"da_name"        ` // 联系人
	DaIntl       string      `json:"da_intl"        ` // 国家编码
	DaMobile     string      `json:"da_mobile"      ` // 手机号码
	DaTelephone  string      `json:"da_telephone"   ` // 联系电话
	DaProvinceId uint        `json:"da_province_id" ` // 省编号
	DaProvince   string      `json:"da_province"    ` // 省份
	DaCityId     uint        `json:"da_city_id"     ` // 市编号
	DaCity       string      `json:"da_city"        ` // 市
	DaCountyId   uint        `json:"da_county_id"   ` // 县
	DaCounty     string      `json:"da_county"      ` // 县区
	DaAddress    string      `json:"da_address"     ` // 详细地址
	DaPostalcode string      `json:"da_postalcode"  ` // 邮政编码
	DaTagName    string      `json:"da_tag_name"    ` // 地址标签：家里、公司等等
	DaTime       *gtime.Time `json:"da_time"        ` // 添加时间
	DaLongitude  float64     `json:"da_longitude"   ` // 经度
	DaLatitude   float64     `json:"da_latitude"    ` // 纬读
}

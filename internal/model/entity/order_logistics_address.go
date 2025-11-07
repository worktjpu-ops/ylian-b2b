// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

// OrderLogisticsAddress is the golang structure for table order_logistics_address.
type OrderLogisticsAddress struct {
	Id          int64  `json:"id"           orm:"id"           ` // 发货地址编号
	AddressType string `json:"address_type" orm:"address_type" ` // 地址类型：shipping 发货地址；return 退货地址
	LogisticId  string `json:"logistic_id"  orm:"logistic_id"  ` //
	OrderId     string `json:"order_id"     orm:"order_id"     ` // 订单编号
	Name        string `json:"name"         orm:"name"         ` // 联系人
	Intl        string `json:"intl"         orm:"intl"         ` // 国家编码
	Mobile      string `json:"mobile"       orm:"mobile"       ` // 手机号码
	Telephone   string `json:"telephone"    orm:"telephone"    ` // 联系电话
	ProvinceId  int64  `json:"province_id"  orm:"province_id"  ` // 省编号
	Province    string `json:"province"     orm:"province"     ` // 省份
	CityId      int64  `json:"city_id"      orm:"city_id"      ` // 市编号
	City        string `json:"city"         orm:"city"         ` // 市
	CountyId    int64  `json:"county_id"    orm:"county_id"    ` // 县
	County      string `json:"county"       orm:"county"       ` // 县区
	Address     string `json:"address"      orm:"address"      ` // 详细地址
	Postalcode  string `json:"postalcode"   orm:"postalcode"   ` // 邮政编码
}

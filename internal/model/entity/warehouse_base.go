// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

// WarehouseBase is the golang structure for table warehouse_base.
type WarehouseBase struct {
	Id           int64  `json:"id"            orm:"id"            ` // 仓库编号
	Number       string `json:"number"        orm:"number"        ` // 仓库编号
	Name         string `json:"name"          orm:"name"          ` // 仓库名称
	TypeId       int    `json:"type_id"       orm:"type_id"       ` // 仓库类型编号
	Enable       int    `json:"enable"        orm:"enable"        ` // 仓库是否启用(BOOL):0-禁用;1-启用
	IsDefault    int    `json:"is_default"    orm:"is_default"    ` // 仓库是否默认(BOOL):0-非默认;1-默认仓库
	ProvinceId   int64  `json:"province_id"   orm:"province_id"   ` // 省份 id
	Province     string `json:"province"      orm:"province"      ` // 省份名字
	CityId       int64  `json:"city_id"       orm:"city_id"       ` // 城市 id
	City         string `json:"city"          orm:"city"          ` // 城市名字
	CountyId     int64  `json:"county_id"     orm:"county_id"     ` // 区县 id
	County       string `json:"county"        orm:"county"        ` // 区县
	Address      string `json:"address"       orm:"address"       ` // 详细地址
	Contact      string `json:"contact"       orm:"contact"       ` // 仓库联系人
	Phone        string `json:"phone"         orm:"phone"         ` // 仓库联系方式
	DeliveryType int    `json:"delivery_type" orm:"delivery_type" ` // 发货属性(ENUM):1-发货仓库; 0-备货仓库
	DeliveryIds  string `json:"delivery_ids"  orm:"delivery_ids"  ` // 备货仓库编号(DOT)如果为发货仓库绑定的备货仓库编号
	StoreId      uint   `json:"store_id"      orm:"store_id"      ` // 所属店铺
}

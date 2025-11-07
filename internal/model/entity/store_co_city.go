// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// StoreCoCity is the golang structure for table store_co_city.
type StoreCoCity struct {
	CoId       int64       `json:"co_id"       orm:"co_id"       ` // 合作城市编号
	StoreId    uint        `json:"store_id"    orm:"store_id"    ` // 店铺编号
	ProvinceId int64       `json:"province_id" orm:"province_id" ` // 省编号
	Province   string      `json:"province"    orm:"province"    ` // 省份
	CityId     int64       `json:"city_id"     orm:"city_id"     ` // 市编号
	City       string      `json:"city"        orm:"city"        ` // 市
	CreatedAt  *gtime.Time `json:"created_at"  orm:"created_at"  ` //
	UpdatedAt  *gtime.Time `json:"updated_at"  orm:"updated_at"  ` //
}

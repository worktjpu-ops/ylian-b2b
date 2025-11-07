// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// StoreBase is the golang structure for table store_base.
type StoreBase struct {
	StoreId                uint        `json:"store_id"                  orm:"store_id"                  ` // 店铺编号
	StoreName              string      `json:"store_name"                orm:"store_name"                ` // 店铺名称
	StoreLogo              string      `json:"store_logo"                orm:"store_logo"                ` // 店铺logo
	StoreGradeId           uint        `json:"store_grade_id"            orm:"store_grade_id"            ` // 店铺等级
	StoreIsSelfsupport     bool        `json:"store_is_selfsupport"      orm:"store_is_selfsupport"      ` // 是否自营(ENUM): 1-自营;0-非自营
	StoreType              uint        `json:"store_type"                orm:"store_type"                ` // 店铺类型(ENUM): 1-卖家店铺; 2-供应商店铺
	StoreIsOpen            bool        `json:"store_is_open"             orm:"store_is_open"             ` // 店铺状态(BOOL):0-关闭;  1-运营中
	StoreCategoryId        int64       `json:"store_category_id"         orm:"store_category_id"         ` // 店铺分类编号
	StoreLatitude          float64     `json:"store_latitude"            orm:"store_latitude"            ` // 纬度
	StoreLongitude         float64     `json:"store_longitude"           orm:"store_longitude"           ` // 经度
	StoreDeliverDistrictId []int       `json:"store_deliver_district_id" orm:"store_deliver_district_id" ` // 配送区域(DOT)
	StoreCircle            string      `json:"store_circle"              orm:"store_circle"              ` // 所属商圈(DOT)
	CreatedAt              *gtime.Time `json:"created_at"                orm:"created_at"                ` //
	UpdatedAt              *gtime.Time `json:"updated_at"                orm:"updated_at"                ` //
}

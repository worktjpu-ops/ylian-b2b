// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// StoreBusCategory is the golang structure for table store_bus_category.
type StoreBusCategory struct {
	CoId       int64       `json:"co_id"       orm:"co_id"       ` // 合作城市编号
	StoreId    uint        `json:"store_id"    orm:"store_id"    ` // 店铺编号
	CategoryId int64       `json:"category_id" orm:"category_id" ` // 经营平类编号
	CreatedAt  *gtime.Time `json:"created_at"  orm:"created_at"  ` //
	UpdatedAt  *gtime.Time `json:"updated_at"  orm:"updated_at"  ` //
}

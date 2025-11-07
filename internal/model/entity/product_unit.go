// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// ProductUnit is the golang structure for table product_unit.
type ProductUnit struct {
	UnitId      int64       `json:"unit_id"       orm:"unit_id"       ` // 规格值编号
	StoreId     uint        `json:"store_id"      orm:"store_id"   `    // 商品分类
	UnitName    string      `json:"unit_name"     orm:"unit_name"     ` // 单位名称
	UnitSort    int         `json:"unit_sort"     orm:"unit_sort"     ` // 排序
	UnitEnable  bool        `json:"unit_enable"   orm:"unit_enable"   ` // 是否启用
	UnitBuildIn bool        `json:"unit_build_in" orm:"unit_build_in" ` //
	CreatedAt   *gtime.Time `json:"created_at"    orm:"created_at"    ` //
	UpdatedAt   *gtime.Time `json:"updated_at"    orm:"updated_at"    ` //
}

// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// ProductGroup is the golang structure for table product_group.
type ProductGroup struct {
	GroupId       int64       `json:"group_id"        orm:"group_id"        ` // 分类编号
	StoreId       uint        `json:"store_id"        orm:"store_id"        ` //
	GroupParentId int64       `json:"group_parent_id" orm:"group_parent_id" ` // 分类父编号
	GroupName     string      `json:"group_name"      orm:"group_name"      ` // 分类名称
	GroupImage    string      `json:"group_image"     orm:"group_image"     ` // 分类图片
	GroupSort     int         `json:"group_sort"      orm:"group_sort"      ` // 排序
	GroupIsEnable bool        `json:"group_is_enable" orm:"group_is_enable" ` // 是否启用(BOOL):0-不显示;1-显示
	CreatedAt     *gtime.Time `json:"created_at"      orm:"created_at"      ` //
	UpdatedAt     *gtime.Time `json:"updated_at"      orm:"updated_at"      ` //
	IsBuiltIn     bool        `json:"is_built_in"     orm:"is_built_in"     ` // 是否内置分组

	Level    int `json:"level" orm:"-"`
	LevelNum int `json:"level_num" orm:"-"`
	Index    int `json:"index" orm:"-"`
}

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// ProductTag is the golang structure for table product_tag.
type ProductTag struct {
	Id        int64       `json:"id"         orm:"id"         ` // 标签编号
	StoreId   int64       `json:"store_id"   orm:"store_id"   ` // 店铺编号
	TagName   string      `json:"tag_name"   orm:"tag_name"   ` // 标签名称
	TagSort   int         `json:"tag_sort"   orm:"tag_sort"   ` // 排序
	Enable    bool        `json:"enable"     orm:"enable"     ` // 是否启用
	BuildIn   bool        `json:"build_in"   orm:"build_in"   ` // 是否内置
	CreatedAt *gtime.Time `json:"created_at" orm:"created_at" ` //
	UpdatedAt *gtime.Time `json:"updated_at" orm:"updated_at" ` //
}

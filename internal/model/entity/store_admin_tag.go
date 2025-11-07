// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// StoreAdminTag is the golang structure for table store_admin_tag.
type StoreAdminTag struct {
	TagId     int64       `json:"tag_id"     orm:"tag_id"     ` // 标签序号
	TagName   string      `json:"tag_name"   orm:"tag_name"   ` // 标签名称
	TagState  bool        `json:"tag_state"  orm:"tag_state"  ` // 标签状态(BOOL)： true-启用中 false-已禁用
	StoreType int         `json:"store_type" orm:"store_type" ` // 标签类型(ENUM)： 1-采购商店铺; 2-供应商店铺
	CreatedAt *gtime.Time `json:"created_at" orm:"created_at" ` //
	UpdatedAt *gtime.Time `json:"updated_at" orm:"updated_at" ` //
}

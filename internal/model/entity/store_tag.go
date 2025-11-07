// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// StoreTag is the golang structure for table store_tag.
type StoreTag struct {
	TagId     int64       `json:"tag_id"     orm:"tag_id"     ` // 分组编号
	TagName   string      `json:"tag_name"   orm:"tag_name"   ` // 分组名称
	StoreId   uint        `json:"store_id"   orm:"store_id"   ` // 供应商编号
	SellerId  int64       `json:"seller_id"  orm:"seller_id"  ` // 供应商用户
	TagState  int         `json:"tag_state"  orm:"tag_state"  ` // 标签状态： 10启用中 20已禁用
	CreatedAt *gtime.Time `json:"created_at" orm:"created_at" ` //
	UpdatedAt *gtime.Time `json:"updated_at" orm:"updated_at" ` //
	FreeState int         `json:"free_state" orm:"free_state" ` // 权益类型：0 无；10 包邮
}

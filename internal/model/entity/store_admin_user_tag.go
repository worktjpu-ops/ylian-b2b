// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// StoreAdminUserTag is the golang structure for table store_admin_user_tag.
type StoreAdminUserTag struct {
	StoreId   int64       `json:"store_id"   orm:"store_id"   ` // 供应商/采购商的ID
	TagId     int64       `json:"tag_id"     orm:"tag_id"     ` // 标签序号
	CreatedAt *gtime.Time `json:"created_at" orm:"created_at" ` //
	UpdatedAt *gtime.Time `json:"updated_at" orm:"updated_at" ` //
}

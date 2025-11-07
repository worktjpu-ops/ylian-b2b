// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// StoreGroup is the golang structure for table store_group.
type StoreGroup struct {
	StoreGroupId   int64       `json:"store_group_id"   orm:"store_group_id"   ` // 集团组织编码
	StoreGroupName string      `json:"store_group_name" orm:"store_group_name" ` // 集团组织名称
	PGroupId       int64       `json:"p_group_id"       orm:"p_group_id"       ` // 集团组织父编码
	StoreId        int64       `json:"store_id"         orm:"store_id"         ` // 店铺编号
	CreatedAt      *gtime.Time `json:"created_at"       orm:"created_at"       ` // 创建时间
	UpdatedAt      *gtime.Time `json:"updated_at"       orm:"updated_at"       ` // 更新时间
}

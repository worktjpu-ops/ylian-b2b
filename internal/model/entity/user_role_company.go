// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// UserRoleCompany is the golang structure for table user_role_company.
type UserRoleCompany struct {
	Id           int64       `json:"id"             orm:"id"             ` //
	StoreId      uint        `json:"store_id"       orm:"store_id"       ` // 店铺编号
	UserId       uint        `json:"user_id"        orm:"user_id"        ` // 用户
	RoleId       int64       `json:"role_id"        orm:"role_id"        ` // 角色
	CreatedAt    *gtime.Time `json:"created_at"     orm:"created_at"     ` // 创建时间
	UpdatedAt    *gtime.Time `json:"updated_at"     orm:"updated_at"     ` // 更新时间
	StoreGroupId int64       `json:"store_group_id" orm:"store_group_id" ` // 集团组织架构
}

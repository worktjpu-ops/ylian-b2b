// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// StoreRole is the golang structure for table store_role.
type StoreRole struct {
	RoleId    int64       `json:"role_id"    orm:"role_id"    ` // 角色
	RoleName  string      `json:"role_name"  orm:"role_name"  ` // 用户
	RoleKey   string      `json:"role_key"   orm:"role_key"   ` // 用户key
	StoreId   uint        `json:"store_id"   orm:"store_id"   ` // 店铺编号
	Resource  string      `json:"resource"   orm:"resource"   ` // 角色资源
	Buildin   bool        `json:"buildin"    orm:"buildin"    ` // 是否内置
	CreatedAt *gtime.Time `json:"created_at" orm:"created_at" ` // 创建时间
	UpdatedAt *gtime.Time `json:"updated_at" orm:"updated_at" ` // 更新时间
	RoleSort  int         `json:"role_sort"  orm:"role_sort"  ` // 排序字段

	Permissions []string `json:"permissions"   orm:"-"   ` // 权限列表
}

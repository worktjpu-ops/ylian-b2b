package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// UserRole is the golang structure for table user_role.
type UserRole struct {
	UserRoleId      uint        `json:"user_role_id"      ` // 角色编号
	UserRoleName    string      `json:"user_role_name"    ` // 角色名称
	UserRoleCode    string      `json:"user_role_code"    ` // 角色标识
	MenuIds         string      `json:"menu_ids"          ` // 请求列表(DOT)
	UserRoleCtime   *gtime.Time `json:"user_role_ctime"   ` // 创建时间
	UserRoleUtime   *gtime.Time `json:"user_role_utime"   ` // 更新时间
	UserRoleBuildin bool        `json:"user_role_buildin" ` // 系统内置(BOOL):1-是; 0-否
}

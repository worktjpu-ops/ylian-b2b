package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// UserAdmin is the golang structure for table user_admin.
type UserAdmin struct {
	UserId           uint        `json:"user_id"            ` // 用户编号
	UserRoleId       uint        `json:"user_role_id"       ` // 权限角色
	UserAdminCtime   *gtime.Time `json:"user_admin_ctime"   ` // 创建时间
	UserAdminUtime   *gtime.Time `json:"user_admin_utime"   ` // 更新时间
	UserIsSuperadmin bool        `json:"user_is_superadmin" ` // 是否超管
}

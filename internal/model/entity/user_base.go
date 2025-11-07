// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// UserBase is the golang structure for table user_base.
type UserBase struct {
	UserId       uint        `json:"user_id"       orm:"user_id"       ` // 用户编号
	UserAccount  string      `json:"user_account"  orm:"user_account"  ` // 用户账号
	UserPassword string      `json:"user_password" orm:"user_password" ` // 用户密码
	UserSalt     string      `json:"user_salt"     orm:"user_salt"     ` // salt值
	DeletedAt    *gtime.Time `json:"deleted_at"    orm:"deleted_at"    ` // 是否删除：0 未删除；1 删除
	UserType     string      `json:"user_type"     orm:"user_type"     ` // 用户类型
}

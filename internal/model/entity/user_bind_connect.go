package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// UserBindConnect is the golang structure for table user_bind_connect.
type UserBindConnect struct {
	BindId       string      `json:"bind_id"       `                     // 绑定标记
	BindType     uint        `json:"bind_type"     `                     // 绑定类型(EMUN):1-mobile;  2-email;   13-weixin公众号
	UserId       uint        `json:"user_id"       `                     // 用户编号
	BindTime     *gtime.Time `json:"bind_time"     `                     // 绑定时间
	BindNickname string      `json:"bind_nickname" `                     // 用户名称
	BindIcon     string      `json:"bind_icon"     `                     // 用户图标
	BindOpenid   string      `json:"bind_openid"   `                     // 访问编号
	BindUnionid  string      `json:"bind_unionid"  `                     // unionid
	BindActive   bool        `json:"bind_active"   `                     // 是否激活(BOOL):0-未激活;1-激活
	DeletedAt    *gtime.Time `json:"deleted_at"    orm:"deleted_at"    ` // 是否删除：0 未删除；1 删除
	UserType     string      `json:"user_type"     orm:"user_type"     ` // 用户类型
}

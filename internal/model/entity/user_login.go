package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// UserLogin is the golang structure for table user_login.
type UserLogin struct {
	UserId            uint        `json:"user_id"             ` // 用户编号
	UserActiveTime    uint64      `json:"user_active_time"    ` // 激活时间
	UserRegIp         string      `json:"user_reg_ip"         ` // 注册IP
	UserRegDate       *gtime.Time `json:"user_reg_date"       ` // 注册日期
	UserRegTime       uint64      `json:"user_reg_time"       ` // 注册时间
	UserCountLogin    uint        `json:"user_count_login"    ` // 登录次数
	UserLastloginIp   string      `json:"user_lastlogin_ip"   ` // 上次登录IP
	UserLastloginTime uint64      `json:"user_lastlogin_time" ` // 上次登录时间
	UserClientid      string      `json:"user_clientid"       ` // APPCID(DOT)
}

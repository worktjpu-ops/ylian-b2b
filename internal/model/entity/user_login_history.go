package entity

// UserLoginHistory is the golang structure for table user_login_history.
type UserLoginHistory struct {
	UserLoginHistoryId uint   `json:"user_login_history_id" ` // 日志编号
	UserId             uint   `json:"user_id"               ` // 用户编号
	UserAccount        string `json:"user_account"          ` // 用户账号
	UserLoginIp        string `json:"user_login_ip"         ` // 登录IP
	UserLoginTime      uint64 `json:"user_login_time"       ` // 登录时间
	UserLoginState     bool   `json:"user_login_state"      ` // 登录状态(BOOL):0-登录失败;1-登录成功
}

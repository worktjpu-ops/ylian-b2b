package entity

// UserPay is the golang structure for table user_pay.
type UserPay struct {
	UserId        uint   `json:"user_id"         ` // 用户编号
	UserPayPasswd string `json:"user_pay_passwd" ` // 支付确认密码
	UserPaySalt   string `json:"user_pay_salt"   ` // salt
}

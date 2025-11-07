// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

// StorePay is the golang structure for table store_pay.
type StorePay struct {
	StoreId       int64  `json:"storeId"       orm:"store_id"        ` // 店铺编号
	UserPayPasswd string `json:"userPayPasswd" orm:"user_pay_passwd" ` // 支付确认密码
	UserPaySalt   string `json:"userPaySalt"   orm:"user_pay_salt"   ` // salt
}

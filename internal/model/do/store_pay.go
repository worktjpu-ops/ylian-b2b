// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// StorePay is the golang structure of table pay_store_pay for DAO operations like Where/Data.
type StorePay struct {
	g.Meta        `orm:"table:pay_store_pay, do:true"`
	StoreId       interface{} // 店铺编号
	UserPayPasswd interface{} // 支付确认密码
	UserPaySalt   interface{} // salt
}

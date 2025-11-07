package pay

import (
	"github.com/gogf/gf/v2/frame/g"
)

// ---------------------------------------------------------------------------------------------------------------------
// 支付密码
// ---------------------------------------------------------------------------------------------------------------------

type BuyerAddPayPwdReq struct {
	g.Meta `path:"/pay/index/changePayPassword" tags:"支付" method:"post" summary:"修改支付密码" auth:"res:BuyerOrderPay:c"`

	Phone       string `json:"phone"                v:"required|phone#请输入手机号|手机号格式错误"`
	CountryCode string `json:"country_code" d:"+86" v:"required#请输入国家码"`
	Sms         string `json:"sms"                  v:"required|size:4#请输入验证码|验证码格式错误"`
	Password    string `json:"password"             v:"required|y_pay_pwd#请输入用户密码"`               // 用户密码
	OldPassword string `json:"old_password"         v:"required|same:Password#请输入确认密码|两次密码输入不一致"` // 用户密码
}

type BuyerAddPayPwdRes struct {
}

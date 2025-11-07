package account

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model"
)

// ---------------------------------------------------------------------------------------------------------------------
// 密码登录
// ---------------------------------------------------------------------------------------------------------------------

type YlAdminLoginReq struct {
	g.Meta `path:"/account/login" tags:"login" method:"post" summary:"密码登录接口" auth:"unauthorized"`

	LoginReq
}

// ---------------------------------------------------------------------------------------------------------------------
// 手机短信登录
// ---------------------------------------------------------------------------------------------------------------------

type YlLoginSmsReq struct {
	g.Meta `path:"/account/login/sms" tags:"login" method:"post" summary:"验证码登录接口" auth:"unauthorized"`

	LoginSmsReq
}

// ---------------------------------------------------------------------------------------------------------------------
// 刷新token
// ---------------------------------------------------------------------------------------------------------------------

type YlLoginRefreshTokenReq struct {
	g.Meta `path:"/v1/account/token/refresh" tags:"login" method:"post" summary:"刷新token" auth:"unauthorized"`

	RefreshToken string `p:"refresh_token" v:"required#请输入refresh_token"`
}

type YlLoginRefreshTokenRes model.LoginOutput

// ---------------------------------------------------------------------------------------------------------------------
// 短信重新获
// ---------------------------------------------------------------------------------------------------------------------

type YlSmsReq struct {
	g.Meta `path:"/account/sms" tags:"login" method:"post" summary:"验证码获取接口" auth:"unauthorized"`

	Phone       string `p:"phone"                v:"required|phone#请输入手机号|手机号格式错误"`
	CountryCode string `p:"country_code" d:"+86" v:"required#请输入国家码"`
	SmsKey      string `p:"sms_key"              v:"required|in:login,register,reset_pwd,modify_pwd,modify_mobile,modify_pay_pwd"`
}

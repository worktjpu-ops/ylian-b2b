package account

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model"
)

// ---------------------------------------------------------------------------------------------------------------------
// 密码登录
// ---------------------------------------------------------------------------------------------------------------------

type LoginReq struct {
	UserName string `p:"username" v:"required|length:4,30#请输入登录账号|账号长度为：4-30位"`
	Password string `p:"password" v:"required#请输入密码"`
	Captcha  string `p:"verify_code"`
	IdKey    string `p:"verify_key"`
	Encrypt  bool   `p:"encrypt" d:"false" dc:"密码是否加密"`
	WxCode   string `json:"wx_code"` // 微信 js code
}

type BuyerLoginReq struct {
	g.Meta `path:"/account/login" tags:"login" method:"post" summary:"密码登录接口" auth:"unauthorized"`

	LoginReq
}

type LoginRes model.LoginOutput

// ---------------------------------------------------------------------------------------------------------------------
// 手机短信登录
// ---------------------------------------------------------------------------------------------------------------------

type LoginSmsReq struct {
	UserName    string `p:"username" v:"required|length:4,30#请输入登录账号|账号长度为：4-30位"`
	CountryCode string `p:"country_code" d:"+86" v:"required#请输入国家码"`
	Sms         string `p:"sms"      v:"required|size:4#请输入验证码|验证码格式错误"`
	WxCode      string `json:"wx_code"` // 微信 js code
}

type BuyerLoginSmsReq struct {
	g.Meta `path:"/account/login/sms" tags:"login" method:"post" summary:"验证码登录接口" auth:"unauthorized"`

	LoginSmsReq
}

// ---------------------------------------------------------------------------------------------------------------------
// 退出接口
// ---------------------------------------------------------------------------------------------------------------------

type BuyerLogoutReq struct {
	g.Meta `path:"/account/logout" tags:"login" method:"get" summary:"退出接口"`
}

type BuyerLogoutRes struct {
	Token string `json:"token"`
}

// ---------------------------------------------------------------------------------------------------------------------
// 短信重新获
// ---------------------------------------------------------------------------------------------------------------------

type BuyerSmsReq struct {
	g.Meta `path:"/account/sms" tags:"login" method:"post" summary:"验证码获取接口" auth:"unauthorized"`

	Phone       string `p:"phone"                v:"required|phone#请输入手机号|手机号格式错误"`
	CountryCode string `p:"country_code" d:"+86" v:"required#请输入国家码"`
	SmsKey      string `p:"sms_key"              v:"required|in:login,register,reset_pwd,modify_pwd,modify_mobile,modify_pay_pwd"`
}

type BuyerSmsRes struct{}

// ---------------------------------------------------------------------------------------------------------------------
// 隐私政策
// ---------------------------------------------------------------------------------------------------------------------

type BuyerLoginPolicyReq struct {
	g.Meta `path:"/account/login/protocol" tags:"login" method:"get" summary:"隐私政策" auth:"unauthorized"`

	DocumentType string `json:"document_type"`
	//State        uint   `json:"state`
	ProtocolsKey string `json:"protocols_key" v:"required|in:reg_protocols_description,pr_protocols_description,seller_entry_protocol,frequently_asked_questions,wallet_charge_protocol" d:"reg_protocols_description" `
}

type BuyerLoginPolicyRes struct {
	Document string `json:"document"`
	State    uint   `json:"state"`
}

// ---------------------------------------------------------------------------------------------------------------------
// 刷新token
// ---------------------------------------------------------------------------------------------------------------------

type BuyerLoginRefreshTokenReq struct {
	g.Meta `path:"/account/token/refresh" tags:"login" method:"post" summary:"刷新token" auth:"unauthorized"`

	RefreshToken string `p:"refresh_token" v:"required#请输入refresh_token"`
}

type BuyerLoginRefreshTokenRes model.LoginOutput

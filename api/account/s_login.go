package account

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model"
)

// ---------------------------------------------------------------------------------------------------------------------
// 密码登录
// ---------------------------------------------------------------------------------------------------------------------

type SellerLoginReq struct {
	g.Meta `path:"/account/login" tags:"login" method:"post" summary:"密码登录接口" auth:"unauthorized"`

	LoginReq
}

// ---------------------------------------------------------------------------------------------------------------------
// 手机短信登录
// ---------------------------------------------------------------------------------------------------------------------

type SellerLoginSmsReq struct {
	g.Meta `path:"/account/login/sms" tags:"login" method:"post" summary:"验证码登录接口" auth:"unauthorized"`

	LoginSmsReq
}

// ---------------------------------------------------------------------------------------------------------------------
// 退出接口
// ---------------------------------------------------------------------------------------------------------------------

type SellerLogoutReq struct {
	g.Meta `path:"/account/logout" tags:"login" method:"get" summary:"退出接口"`
}

type SellerLogoutRes struct {
	Token string `json:"token"`
}

// ---------------------------------------------------------------------------------------------------------------------
// 短信重新获
// ---------------------------------------------------------------------------------------------------------------------

type SellerSmsReq struct {
	g.Meta `path:"/account/sms" tags:"login" method:"post" summary:"验证码获取接口" auth:"unauthorized"`

	Phone       string `p:"phone"                v:"required|phone#请输入手机号|手机号格式错误"`
	CountryCode string `p:"country_code" d:"+86" v:"required#请输入国家码"`
	SmsKey      string `p:"sms_key"              v:"required|in:login,register,reset_pwd,modify_pwd,modify_mobile,modify_pay_pwd"`
}

type SellerSmsRes struct{}

// ---------------------------------------------------------------------------------------------------------------------
// 隐私政策
// ---------------------------------------------------------------------------------------------------------------------

type SellerLoginPolicyReq struct {
	g.Meta `path:"/account/login/protocol" tags:"login" method:"get" summary:"隐私政策" auth:"unauthorized"`

	DocumentType string `json:"document_type"`
	//State        uint   `json:"state`
	ProtocolsKey string `json:"protocols_key" v:"required|in:reg_protocols_description,pr_protocols_description,seller_entry_protocol,frequently_asked_questions,wallet_charge_protocol" d:"reg_protocols_description" `
}

type SellerLoginPolicyRes struct {
	Document string `json:"document"`
	State    uint   `json:"state"`
}

// ---------------------------------------------------------------------------------------------------------------------
// 刷新token
// ---------------------------------------------------------------------------------------------------------------------

type SellerLoginRefreshTokenReq struct {
	g.Meta `path:"/account/token/refresh" tags:"login" method:"post" summary:"刷新token" auth:"unauthorized"`

	RefreshToken string `p:"refresh_token" v:"required#请输入refresh_token"`
}

type SellerLoginRefreshTokenRes model.LoginOutput

// ---------------------------------------------------------------------------------------------------------------------
// 刷新token
// ---------------------------------------------------------------------------------------------------------------------

type SellerRedirectMReq struct {
	g.Meta `path:"/account/redirect/mobile" tags:"login" method:"get" summary:"刷新token" auth:"unauthorized"`

	RefreshToken string `p:"refresh_token" v:"required#请输入refresh_token"`
}
type SellerRedirectReq struct {
	g.Meta `path:"/account/redirect" tags:"login" method:"get" summary:"刷新token" auth:"unauthorized"`

	RefreshToken string `p:"refresh_token" v:"required#请输入refresh_token"`
}

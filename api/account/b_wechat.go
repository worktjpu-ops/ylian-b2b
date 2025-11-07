package account

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model"
)

type BuyerLoginWechatReq struct {
	g.Meta `path:"/account/login/wechat" tags:"login" method:"post" summary:"小程序登录" auth:"unauthorized"`
	Code   string `json:"code" v:"required#请输入 Code"`
}

type BuyerLoginWechatRes model.LoginOutput

type BuyerLoginWechatPhoneNumberReq struct {
	g.Meta    `path:"/account/login/wechat_phone_number" tags:"login" method:"post" summary:"微信手机号登录" auth:"unauthorized"`
	Code      string `json:"code" v:"required#请输入 Code"`
	PhoneCode string `json:"phone_code" v:"required#请输入 PhoneCode"`
}

type BuyerLoginWechatPhoneNumberRes model.LoginOutput

type BuyerWechatBindOpenIdReq struct {
	g.Meta `path:"/account/login/wechat_bind_openid" tags:"login" method:"post" summary:"绑定微信小程序" auth:"res:BuyerMy:u"`
	Code   string `json:"code" v:"required#请输入 Code"`
}

type BuyerWechatBindOpenIdRes struct{}

type BuyerWechatUnbindOpenIdReq struct {
	g.Meta `path:"/account/login/wechat_unbind_openid" tags:"login" method:"post" summary:"绑定微信小程序" auth:"res:BuyerMy:u"`
}

type BuyerWechatUnbindOpenIdRes struct{}

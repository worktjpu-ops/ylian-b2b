package account

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model/entity"
)

// ---------------------------------------------------------------------------------------------------------------------
// 登录用户信息
// ---------------------------------------------------------------------------------------------------------------------

type AdminMyInfoReq struct {
	g.Meta `path:"/account/user/info" tags:"我的" method:"get" summary:"登录用户信息接口" auth:"res:YlMy:r"`
}

type AdminMyInfoRes struct {
	entity.UserInfo
	StoreId     uint                `json:"store_id"`
	Permissions []string            `json:"permissions"`
	Roles       []*entity.StoreRole `json:"roles"`
}

// ---------------------------------------------------------------------------------------------------------------------
// 绑定手机号
// ---------------------------------------------------------------------------------------------------------------------

type YlBindMobileOneReq struct {
	g.Meta `path:"/account/user/bindMobile1" tags:"我的" method:"post" summary:"绑定手机号"  auth:"res:YlMy:u"`

	Phone       string `json:"phone"                v:"required|phone#请输入手机号|手机号格式错误"`
	CountryCode string `json:"country_code" d:"+86" v:"required#请输入国家码"`
	Sms         string `json:"sms"                  v:"required|size:4#请输入验证码|验证码格式错误"`
}

type YlBindMobileReq struct {
	g.Meta `path:"/account/user/bindMobile" tags:"我的" method:"post" summary:"绑定手机号"  auth:"res:YlMy:u"`

	Phone       string `json:"phone"                v:"required|phone#请输入手机号|手机号格式错误"`
	CountryCode string `json:"country_code" d:"+86" v:"required#请输入国家码"`

	NewPhone       string `json:"new_phone"                v:"required|phone#请输入手机号|手机号格式错误"`
	NewCountryCode string `json:"new_country_code" d:"+86" v:"required#请输入国家码"`
	NewSms         string `json:"new_sms"                  v:"required|size:4#请输入验证码|验证码格式错误"`
}

// ---------------------------------------------------------------------------------------------------------------------
// 修改密码
// ---------------------------------------------------------------------------------------------------------------------

type YlChangePasswordReq struct {
	g.Meta `path:"/account/login/changePassword" tags:"我的" method:"post" summary:"修改密码"  auth:"res:YlMy:u"`

	Phone       string `json:"phone"                v:"required|phone#请输入手机号|手机号格式错误"`
	CountryCode string `json:"country_code" d:"+86" v:"required#请输入国家码"`
	Sms         string `json:"sms"                  v:"required|size:4#请输入验证码|验证码格式错误"`
	Password    string `json:"password"             v:"required|y_password#请输入用户密码"`              // 用户密码
	Password2   string `json:"password2"            v:"required|same:password#请输入确认密码|两次密码输入不一致"` // 用户密码
	Encrypt     bool   `json:"encrypt"                                 dc:"密码是否加密"`               // 密码是否加密
}

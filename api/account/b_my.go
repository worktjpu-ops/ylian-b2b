package account

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"yinglianai.com/internal/model"
)

// ---------------------------------------------------------------------------------------------------------------------
// 登录用户授权
// ---------------------------------------------------------------------------------------------------------------------

type BuyerPermissionReq struct {
	g.Meta `path:"/account/user/perm" tags:"我的" method:"get" summary:"登录用户授权接口" auth:"res:BuyerMy:r"`
}

type BuyerPermissionRes []string

// ---------------------------------------------------------------------------------------------------------------------
// 登录用户信息
// ---------------------------------------------------------------------------------------------------------------------

type BuyerMyInfoReq struct {
	g.Meta `path:"/account/user/info" tags:"我的" method:"get" summary:"登录用户信息接口" auth:"res:BuyerMy:r"`
}

type BuyerMyInfoRes model.MyInfoVo

// ---------------------------------------------------------------------------------------------------------------------
// 登录用户统计
// ---------------------------------------------------------------------------------------------------------------------

type BuyerMyStatReq struct {
	g.Meta `path:"/account/user/stat" tags:"我的" method:"get" summary:"登录用户统计接口" auth:"res:BuyerMy:r"`
}

type BuyerMyStatRes model.BuyerMyStatVo

// ---------------------------------------------------------------------------------------------------------------------
// 编辑用户信息
// ---------------------------------------------------------------------------------------------------------------------

type BuyerUserEditReq struct {
	g.Meta `path:"/account/user/edit" tags:"我的" method:"post" summary:"登录编辑信息接口"  auth:"res:BuyerMy:u"`

	UserId       uint        `json:"user_id"                ` // 用户编号
	UserNickname string      `json:"user_nickname"          ` // 用户昵称
	UserAvatar   string      `json:"user_avatar"            ` // 用户头像
	UserEmail    string      `json:"user_email"             ` // 用户邮箱(email)
	UserBirthday *gtime.Time `json:"user_birthday"          ` // 生日(DATE)
}

type BuyerUserEditRes struct {
}

type BuyerUserInfoEditReq struct {
	g.Meta `path:"/account/user/editMyInfo" tags:"我的" method:"post" summary:"登录编辑信息接口"  auth:"res:BuyerMy:u"`

	UserNickname string `json:"user_nickname"          ` // 用户昵称
}

type BuyerUserInfoEditRes struct {
}

// ---------------------------------------------------------------------------------------------------------------------
// 绑定手机号
// ---------------------------------------------------------------------------------------------------------------------

type BuyerBindMobileCheckOldOneReq struct {
	g.Meta `path:"/account/user/bindMobileCheckOldOne" tags:"我的" method:"post" summary:"绑定手机号"  auth:"res:BuyerMy:u"`

	Phone       string `json:"phone"                v:"required|phone#请输入手机号|手机号格式错误"`
	CountryCode string `json:"country_code" d:"+86" v:"required#请输入国家码"`
	Sms         string `json:"sms"                  v:"required|size:4#请输入验证码|验证码格式错误"`
}

type BuyerBindMobileCheckOldOneRes struct {
}

type BuyerBindMobileReq struct {
	g.Meta `path:"/account/user/bindMobile" tags:"我的" method:"post" summary:"绑定手机号"  auth:"res:BuyerMy:u"`

	Phone       string `json:"phone"                v:"required|phone#请输入手机号|手机号格式错误"`
	CountryCode string `json:"country_code" d:"+86" v:"required#请输入国家码"`

	NewPhone       string `json:"new_phone"                v:"required|phone#请输入手机号|手机号格式错误"`
	NewCountryCode string `json:"new_country_code" d:"+86" v:"required#请输入国家码"`
	NewSms         string `json:"new_sms"                  v:"required|size:4#请输入验证码|验证码格式错误"`
}

type BuyerBindMobileRes model.LoginOutput

// ---------------------------------------------------------------------------------------------------------------------
// 修改密码
// ---------------------------------------------------------------------------------------------------------------------

type BuyerChangePasswordReq struct {
	g.Meta `path:"/account/login/changePassword" tags:"我的" method:"post" summary:"修改密码"  auth:"res:BuyerMy:u"`

	Phone       string `json:"phone"                v:"required|phone#请输入手机号|手机号格式错误"`
	CountryCode string `json:"country_code" d:"+86" v:"required#请输入国家码"`
	Sms         string `json:"sms"                  v:"required|size:4#请输入验证码|验证码格式错误"`
	Password    string `json:"password"             v:"required|y_password#请输入用户密码"`           // 用户密码
	Password2   string `json:"password2"         v:"required|same:Password#请输入确认密码|两次密码输入不一致"` // 用户密码
	Encrypt     bool   `json:"encrypt"                                 dc:"密码是否加密"`            // 密码是否加密
}

type BuyerChangePasswordRes struct {
}

type BuyerCertificateReq struct {
	g.Meta `path:"/account/user/saveCertificate" tags:"我的" method:"post" summary:"实名认证"  auth:"res:BuyerMy:u"`

	UserId           uint   `json:"user_id"                ` // 用户编号
	UserRealname     string `json:"user_realname"          ` // 真实姓名
	UserIdcard       string `json:"user_idcard"            ` // 身份证
	UserIdcardImages string `json:"user_idcard_images"     ` // 身份证图片(DTO)
}

type BuyerCertificateRes struct {
}

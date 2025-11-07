package shop

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model"
)

// ---------------------------------------------------------------------------------------------------------------------
// 编辑员工信息
// ---------------------------------------------------------------------------------------------------------------------

type SellerCustomerEmployeeListReq struct {
	g.Meta `path:"/shop/customer/employee/list" tags:"客户员工" method:"get" summary:"创建员工"  auth:"res:SellerCustomer:r"`

	model.PaginationInput
	Sort string `json:"sort"  d:"desc"         v:"in:desc,asc"                       dc:"排序条件" `
	Sidx string `json:"sidx"  d:"created_at"  v:"required|in:created_at"            dc:"排序字段" `

	model.TimeRange
	Search  string `json:"search"      v:"y_search"` // 搜索
	StoreId uint64 `json:"store_id"    v:"required#请输入店铺编号"`
}

type SellerCustomerEmployeeListRes model.MyEmployeeListOutput

// ---------------------------------------------------------------------------------------------------------------------
// 绑定手机号
// ---------------------------------------------------------------------------------------------------------------------

type SellerCustomerBindMobileOneReq struct {
	g.Meta `path:"/shop/customer/user/bindMobile1" tags:"客户员工" method:"post" summary:"绑定手机号"  auth:"res:SellerCustomer:u"`
	// 校验管理员
	Phone       string `json:"phone"                v:"required|phone#请输入手机号|手机号格式错误"`
	CountryCode string `json:"country_code" d:"+86" v:"required#请输入国家码"`
	Sms         string `json:"sms"                  v:"required|size:4#请输入验证码|验证码格式错误"`
}

type SellerCustomerBindMobileOneRes struct {
}

type SellerCustomerBindMobileReq struct {
	g.Meta `path:"/shop/customer/user/bindMobile" tags:"客户员工" method:"post" summary:"绑定手机号"  auth:"res:SellerCustomer:u"`

	StoreId        uint64 `json:"store_id"                 v:"required#请输入店铺编号"`
	Phone          string `json:"phone"                    v:"required|phone#请输入手机号|手机号格式错误"`
	CountryCode    string `json:"country_code" d:"+86"     v:"required#请输入国家码"`
	NewPhone       string `json:"new_phone"                v:"required|phone#请输入手机号|手机号格式错误"`
	NewCountryCode string `json:"new_country_code" d:"+86" v:"required#请输入国家码"`
	NewSms         string `json:"new_sms"                  v:"required|size:4#请输入验证码|验证码格式错误"`
}

type SellerCustomerBindMobileRes model.LoginOutput

// ---------------------------------------------------------------------------------------------------------------------
// 修改密码
// ---------------------------------------------------------------------------------------------------------------------

type SellerCustomerChangePasswordReq struct {
	g.Meta `path:"/shop/customer/user/changePassword" tags:"客户员工" method:"post" summary:"修改密码"  auth:"res:SellerCustomer:u"`

	StoreId   uint64 `json:"store_id"             v:"required#请输入店铺编号"`
	UserId    uint64 `json:"user_id"              v:"required#请输入账号编号"`
	Password  string `json:"password"             v:"required|y_password#请输入用户密码"`              // 用户密码
	Password2 string `json:"password2"            v:"required|same:password#请输入确认密码|两次密码输入不一致"` // 用户密码
	Encrypt   bool   `json:"encrypt"                                 dc:"密码是否加密"`               // 密码是否加密

	// 校验管理员
	Phone       string `json:"phone"                v:"required|phone#请输入手机号|手机号格式错误"`
	CountryCode string `json:"country_code" d:"+86" v:"required#请输入国家码"`
	Sms         string `json:"sms"                  v:"required|size:4#请输入验证码|验证码格式错误"`
}
type SellerCustomerChangePasswordRes struct {
}

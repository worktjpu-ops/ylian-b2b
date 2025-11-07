package account

import (
	"github.com/gogf/gf/v2/frame/g"
)

// ---------------------------------------------------------------------------------------------------------------------
// 注册
// ---------------------------------------------------------------------------------------------------------------------

type YlRegisterReq struct {
	Phone       string `p:"phone"    v:"required|phone#请输入手机号|手机号格式错误"`
	CountryCode string `p:"country_code" d:"+86" v:"required#请输入国家码"`
	//Sms         string `p:"sms"      v:"required|size:4#请输入短信|短信格式错误"`
	Password string `p:"password" v:"required|length:5,12#请输入密码|密码长度为：min-max位"`
	//Password2 string `p:"password2" v:"required|length:5,12|same:Password#请输入确认密码|密码长度为：min-max位"`
}

// ---------------------------------------------------------------------------------------------------------------------
// 采购商注册
// ---------------------------------------------------------------------------------------------------------------------

type YlBuyerRegisterReq struct {
	g.Meta `path:"/account/registerBuyer" tags:"login" method:"post" summary:"注册接口"  auth:"res:YlBuyerManager:c"`

	YlRegisterReq

	//VerifyCode string `json:"verify_code"` // 验证码
	//VerifyKey  string `json:"verify_key"`  // 验证码KEY
	//Encrypt    bool   `json:"encrypt"`     // 密码是否加密
	StoreType       uint   `json:"store_type"               v:"required|in:1,11#请输入店铺类型"`  // 店铺类型(ENUM): 1-卖家店铺; 2-供应商店铺
	StoreName       string `json:"store_name"               v:"required|y_store_name#请输入"` // 店铺名称
	StoreLogo       string `json:"store_logo"               v:"required|url#请输入"`          // 店铺logo
	StoreProvinceId int64  `json:"store_province_id"        v:"required#请输入省份"`            // 省份
	StoreProvince   string `json:"store_province"           v:"required#请输入省份"`            // 省份
	StoreCityId     int64  `json:"store_city_id"            v:"required#请输入市"`             // 市
	StoreCity       string `json:"store_city"               v:"required#请输入市"`             // 市
	StoreCountyId   int64  `json:"store_county_id"          `                              // 县区
	StoreCounty     string `json:"store_county"             `                              // 县区
	StoreAddress    string `json:"store_address"            v:"required#请输入详细地址"`          // 店铺详细地址

	//CompanyPhone     string `json:"company_phone"     v:"required#请输入店铺电话"` // 店铺电话
	//CompanyIntl      string `json:"company_intl"      v:"required#请输入法人姓名"` // 电话国家码
	CompanyContacter string `json:"company_contacter" v:"required#请输入联系人"` // 联系人
}

// ---------------------------------------------------------------------------------------------------------------------
// 供应商注册
// ---------------------------------------------------------------------------------------------------------------------

type YlSellerRegisterReq struct {
	g.Meta `path:"/account/registerSeller" tags:"login" method:"post" summary:"注册接口"  auth:"res:YlSellerManager:c"`

	YlRegisterReq
	//VerifyCode string `json:"verify_code"` // 验证码
	//VerifyKey  string `json:"verify_key"`  // 验证码KEY
	//Encrypt    bool   `json:"encrypt"`     // 密码是否加密

	StoreType       uint   `json:"store_type"               v:"required|in:2#请输入店铺类型"`     // 店铺类型(ENUM): 1-卖家店铺; 2-供应商店铺
	StoreName       string `json:"store_name"               v:"required|y_store_name#请输入"` // 店铺名称
	StoreLogo       string `json:"store_logo"               v:"required|url#请输入"`          // 店铺logo
	StoreProvinceId int64  `json:"store_province_id"        v:"required#请输入省份"`            // 省份
	StoreProvince   string `json:"store_province"           v:"required#请输入省份"`            // 省份
	StoreCityId     int64  `json:"store_city_id"            v:"required#请输入市"`             // 市
	StoreCity       string `json:"store_city"               v:"required#请输入市"`             // 市
	StoreCountyId   int64  `json:"store_county_id"          `                              // 县区
	StoreCounty     string `json:"store_county"             `                              // 县区
	StoreAddress    string `json:"store_address"            v:"required#请输入详细地址"`          // 店铺详细地址

	CompanyNature string `json:"company_nature"             v:"required#请输入公司性质"`       // 公司性质：1010 厂商;1020 经销商;1030 代理商;1040 分销商;1050 个体户;1060 农业生产基地;1070 农业合作社;1080 农民经纪人;1090 其他
	CompanyType   string `json:"company_type"               v:"required|in:10,20#公司类型"` // 供应商公司类型: 10 企业商户;20 小微商户
	//CompanyPhone     string `json:"company_phone"     v:"required#请输入店铺电话"` // 店铺电话
	//CompanyIntl      string `json:"company_intl"      v:"required#请输入法人姓名"` // 电话国家码
	CompanyContacter string `json:"company_contacter" v:"required#请输入联系人"` // 联系人

	//CompanyLegalPerson     string `json:"company_legal_person"     v:"required#请输入法人姓名"`     // 公司法人
	//CompanyIdcard          string `json:"company_idcard"           v:"required#请输入身份证"`      // 公司法人省份证
	//CompanyDoorheadPhoto   string `json:"company_doorhead_photo"   v:"required|url#请输入门头照"`  // 门头照
	CompanyBusinessLicense string `json:"company_business_license" v:"required|url#请输入营业执照"` // 营业执照
}

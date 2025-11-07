package shop

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/entity"
)

// AuditBase 认证基本信息
type AuditBase struct {
	StoreName       string `json:"store_name"               v:"required|y_store_name#请输入"` // 店铺名称
	StoreLogo       string `json:"store_logo"               v:"required|url#请输入"`          // 店铺logo
	StoreProvinceId int64  `json:"store_province_id"        v:"required#请输入省份"`            // 省份
	StoreProvince   string `json:"store_province"           v:"required#请输入省份"`            // 省份
	StoreCityId     int64  `json:"store_city_id"            v:"required#请输入市"`             // 市
	StoreCity       string `json:"store_city"               v:"required#请输入市"`             // 市
	StoreCountyId   int64  `json:"store_county_id"          `                              // 县区
	StoreCounty     string `json:"store_county"             `                              // 县区
	StoreAddress    string `json:"store_address"            v:"required#请输入详细地址"`          // 店铺详细地址

	CompanyNature model.CompanyNatureEnum `json:"company_nature"  ` // 公司性质：1010 厂商;1020 经销商;1030 代理商;1040 分销商;1050 个体户;1060 农业生产基地;1070 农业合作社;1080 农民经纪人;1090 其他
	//CompanyType   string `json:"company_type"               v:"required|in:10,20#公司类型"` // 供应商公司类型: 10 企业商户;20 小微商户

	CompanyContacter string `json:"company_contacter"        v:"required#请输入联系人"`  // 联系人
	CompanyPhone     string `json:"company_phone"            v:"required#请输入店铺电话"` // 店铺电话
	CompanyIntl      string `json:"company_intl"     d:"+86" v:"required#请输入国家码"`  // 电话国家码
	WxChat           string `json:"wx_chat"`                                       // 微信
	Follower         string `json:"follower"`                                      // 跟进人
}

// https://open.yeepay.com/docs/products/ptssfk/others/5f3cef4420289f001ba82523/5f3cf1f9b748dc001b877282

// AuditEnterprise 企业/个体
type AuditEnterprise struct {
	// -----------------------------------------------------------------------------------------------------------------
	// 商户主体信息
	// -----------------------------------------------------------------------------------------------------------------
	//signType	商户签约类型	String	是	32	INDIVIDUAL(个体工商户)：一般为个体户、个体工商户、个体经营。ENTERPRISE(企业)：一般为有限公司、有限责任公司。INSTITUTION(事业单位)：包括国内各级、各类政府机构、事业单位等（如：公安、党 团、司法、交通、旅游、工商税务、市政、医疗、教育、学校等机构）。COMMUNITY(社会团体)。
	SignType string `json:"sign_type"               v:"required|in:INDIVIDUAL,ENTERPRISE,INSTITUTION,COMMUNITY#请输入商户签约类型"` // 商户签约类型
	//licenceNo	商户证件编号	String	是	64	统一社会信用代码证编号、事业单位法人证书编号、社会团体证书编号等，与商户签约类型匹配。
	LicenceNo string `json:"licence_no"             v:"required|max-length:64"`
	//licenceUrl	商户证件照片	String	是	256	上传图片前需调用文件上传接口将文件上传至易宝服务器。（请提供证件副本）
	LicenceUrl string `json:"licence_url"           v:"required|url|max-length:256"`
	//signName	商户签约名称	String	是	128	与商户证件主体名称一致。
	SignName string `json:"sign_name"               v:"required|max-length:128"`
	//shortName	商户简称	String	是	128	将在收银台页面或者支付完成页向买家展示。
	//ShortName string `json:"short_name"             v:"required|max-length:128"`
	//openAccountLicenceUrl	开户许可证照片	String	是	256	为增加商户入网审核通过率，请上传开户许可证，上传图片前需调用文件上传接口将文件上传至易宝服务器。
	//如果无法提供开户许可证，还可提供基本存款账户信息、印鉴卡、结算账户开户回执单、银行电子回单、企业网银登录截图。
	//当商户类型为个体工商户时，还可以上传结算银行卡照片。
	//OpenAccountLicenceUrl string `json:"open_account_licence_url" v:"required|max-length:256"`

	// -----------------------------------------------------------------------------------------------------------------
	// 商户法人信息
	// -----------------------------------------------------------------------------------------------------------------
	//legalName	法人姓名	String	是	128	请填写法人对应身份证件的姓名。
	LegalName string `json:"legal_name"                v:"required|max-length:128"`
	//legalLicenceType	法人证件类型	String	否	32	ID_CARD(法人身份证)FPRP(外国人永久居留身份证)PASSPORT(护照)HM_VISITORPASS(港澳居民往来内地通行证)TAIWAN(台胞证)SOLDIER(士兵证)OFFICERS(军官证)不填默认法人身份证ID_CARD
	LegalLicenceType string `json:"legal_licence_type" v:"in:ID_CARD,HM_VISITORPASS,TAIWAN" d:"ID_CARD"`
	//legalLicenceNo	法人证件号码	String	是	256	请填写法人对应身份证件号码。
	LegalLicenceNo string `json:"legal_licence_no"     v:"required|max-length:256"`
	//legalLicenceFrontUrl	法人证件人像面照片	String	是	256	请上传带有人像面的法人证件照片。上传图片前需调用文件上传接口将文件上传至易宝服务器。
	LegalLicenceFrontUrl string `json:"legal_licence_front_url"  v:"required|url|max-length:256"`
	//legalLicenceBackUrl	法人证件非人像面照片	String	是	256	如为身份证，请上传国徽面照片；如为港澳台通行证，请上传人像面反面照片；如为护照，再次上传人像面照片即可。上传图片前需调用文件上传接口将文件上传至易宝服务器。
	LegalLicenceBackUrl string `json:"legal_licence_back_url"    v:"required|url|max-length:256"`

	// -----------------------------------------------------------------------------------------------------------------
	// 商户联系人信息
	// -----------------------------------------------------------------------------------------------------------------
	//contactName	商户联系人姓名	String	是	512	用于商户与易宝之间的业务联系，请按照真实联系人信息填写。
	//ContactName string `json:"contact_name"                       v:"required|max-length:512"`
	//contactLicenceNo	商户联系人证件号码	String	否	256	用于商户与易宝之间的业务联系，请按照真实联系人信息填写。不传默认法人证件号。
	//ContactLicenceNo string `json:"contact_licence_no"            v:"required|max-length:256"`
	//contactMobile	商户联系人手机号	String	是	256	用于商户与易宝之间的业务联系，请按照真实联系人信息填写。
	//可用于商户后台（登陆、接收初始账号密码等).
	ContactMobile string `json:"contact_mobile"                   v:"required|max-length:256"`
	//contactEmail	商户联系人邮箱	String	是	256	1.可用于商户使用的产品/服务升级维护通知发送。
	//2.可用于商户通道报备。
	//3.可用于接收协议文件。
	//ContactEmail string `json:"contact_email"                     v:"required|max-length:256"`

	// 纳税类别	一般纳税人/小规模纳税人
	TaxType model.TaxTypeEnum `json:"tax_type"`

	// 支付信息
	PaymentInfo
}

// PaymentInfo 支付信息
type PaymentInfo struct {
	// -----------------------------------------------------------------------------------------------------------------
	// 结算账户信息
	// -----------------------------------------------------------------------------------------------------------------
	//bankAccountType	银行账户类型	String	是	32	企业：对公账户/单位结算卡个体户：对公账户/借记卡/存折UNIT_SETTLEMENT_CARD(单位结算卡)ENTERPRISE_ACCOUNT(对公账户)DEBIT_CARD(借记卡)PASSBOOK(存折)
	BankAccountType string `json:"bank_account_type"             v:"required|in:UNIT_SETTLEMENT_CARD,ENTERPRISE_ACCOUNT,DEBIT_CARD,PASSBOOK"`
	// 账户名称
	BankAccountName string `json:"bank_account_name"                      v:"max-length:64"`
	//bankCardNo	银行账户号码	String	是	256
	BankCardNo string `json:"bank_card_no"                       v:"required|max-length:256"`
	//bankCode	银行账户开户总行编码	String	否	64	总行编码和联行号二选一必填，编码请参考易宝支付总行编码。
	BankCode string `json:"bank_code"                            v:"required|max-length:64"`
	// 支行
	BankBranchCode string `json:"bank_branch_code"               v:"max-length:64"`
	//openAccountLicenceUrl	开户许可证照片	String	是	256	为增加商户入网审核通过率，请上传开户许可证，上传图片前需调用文件上传接口将文件上传至易宝服务器。
	//如果无法提供开户许可证，还可提供基本存款账户信息、印鉴卡、结算账户开户回执单、银行电子回单、企业网银登录截图。
	//当商户类型为个体工商户时，还可以上传结算银行卡照片。
	OpenAccountLicenceUrl string `json:"open_account_licence_url" v:"required|max-length:256"`

	// 发票类型 电子发票/纸质普票/纸质专票
	InvoiceType model.InvoiceTypeEnum `json:"invoice_type"`

	//contactEmail	商户联系人邮箱	String	是	256	1.可用于商户使用的产品/服务升级维护通知发送。
	//2.可用于商户通道报备。
	//3.可用于接收协议文件。
	ContactEmail string `json:"contact_email"                     v:"required|max-length:256"`
}

// StoreCoCity 合作城市
type StoreCoCity struct {
	ProvinceId int64  `json:"province_id" orm:"province_id" ` // 省编号
	Province   string `json:"province"    orm:"province"    ` // 省份
	CityId     int64  `json:"city_id"     orm:"city_id"     ` // 市编号
	City       string `json:"city"        orm:"city"        ` // 市
}

// Collaboration 合作
type Collaboration struct {
	CityIdList            []StoreCoCity `json:"city_id_list"`             // 合作城市
	CategoryIdList        []uint        `json:"category_id_list"`         // 经营品类
	ShippingAddressIdList []uint        `json:"shipping_address_id_list"` // 生产发货地址
}

// ---------------------------------------------------------------------------------------------------------------------
// 初次入驻
// ---------------------------------------------------------------------------------------------------------------------

type SellerEntryAddReq struct {
	g.Meta `path:"/shop/entry/add" tags:"店铺" method:"post" summary:"供应商初次入驻"  auth:"res:SellerStoreEntry:c"`

	AuditBase
	AuditEnterprise AuditEnterprise `json:"audit_enterprise"      ` // 企业/个体
	Collaboration   Collaboration   `json:"collaboration"      `    // 合作
}

// ---------------------------------------------------------------------------------------------------------------------
// 入驻变更
// ---------------------------------------------------------------------------------------------------------------------

type SellerEntryEditReq struct {
	g.Meta `path:"/shop/entry/edit" tags:"店铺" method:"post" summary:"供应商入驻变更"  auth:"res:SellerStoreEntry:u"`

	StoreId uint `json:"store_id" v:"required#请输入店铺编号"`
	AuditBase
	AuditEnterprise AuditEnterprise `json:"audit_enterprise"      ` // 企业/个体
	Collaboration   Collaboration   `json:"collaboration"      `    // 合作
}

type SellerEntryAddRes struct{}

// ---------------------------------------------------------------------------------------------------------------------
// 入驻信息暂存
// ---------------------------------------------------------------------------------------------------------------------

type SellerEntryAddCacheReq struct {
	g.Meta `path:"/shop/entryCache/add" tags:"店铺" method:"post" summary:"入驻信息暂存"  auth:"res:SellerStoreEntry:c"`

	Data string `json:"data"`
}

type SellerEntryAddCacheRes struct{}

// ---------------------------------------------------------------------------------------------------------------------
// 获取入驻信息缓存
// ---------------------------------------------------------------------------------------------------------------------

type SellerEntryCacheReq struct {
	g.Meta `path:"/shop/entryCache" tags:"店铺" method:"get" summary:"获取入驻信息缓存"  auth:"res:SellerStoreEntry:r"`
}

type SellerEntryCacheRes model.SellerStoreEntryInput

// ---------------------------------------------------------------------------------------------------------------------
// 入驻记录
// ---------------------------------------------------------------------------------------------------------------------

type SellerEntryRecordListReq struct {
	g.Meta `path:"/shop/entry/record" tags:"店铺" method:"get" summary:"入驻记录"  auth:"res:SellerStoreEntry:r"`
}

type SellerEntryRecordListRes struct {
	Items   interface{} `json:"items"    dc:"分页数据内容"`
	Page    int         `json:"page"`    // 分页号码
	Total   int         `json:"total"`   // 总页数
	Records int         `json:"records"` // 数据总数
	Size    int         `json:"size"`    // 单页数量
}

// ---------------------------------------------------------------------------------------------------------------------
// 入驻信息
// ---------------------------------------------------------------------------------------------------------------------

type SellerEntryReq struct {
	g.Meta `path:"/shop/store/entry" tags:"店铺" method:"get" summary:"入驻记录"  auth:"res:SellerStoreEntry:r"`
}

type SellerEntryRes model.SellerStoreEntryOutput

// ---------------------------------------------------------------------------------------------------------------------
// 合作城市
// ---------------------------------------------------------------------------------------------------------------------

type SellerEntryCoCityReq struct {
	g.Meta `path:"/shop/sys/coCity" tags:"店铺" method:"get" summary:"合作城市"  auth:"res:SellerStoreEntry:r"`
}

type SellerEntryCoCityRes []*entity.CoCity

// ---------------------------------------------------------------------------------------------------------------------
// 易宝支付总行编码列表
// ---------------------------------------------------------------------------------------------------------------------

type SellerYeepayBackListReq struct {
	g.Meta `path:"/shop/yeepay/bank/list" tags:"商品" method:"get" summary:"易宝支付总行编码列表接口" auth:"res:SellerMy:r"`

	model.PaginationInput
	Sort string `json:"sort"  d:"desc"         v:"in:desc,asc"                       dc:"排序条件" `
	Sidx string `json:"sidx"  d:"created_at"   v:"required|in:created_at"            dc:"排序字段" `

	Search   string `json:"search"      v:"y_string"` // 搜索
	BankCode string `json:"bank_code"   `             // 总行代号
}

type SellerYeepayBackListRes struct {
	Items   interface{} `json:"items"    dc:"分页数据内容"`
	Page    int         `json:"page"`    // 分页号码
	Total   int         `json:"total"`   // 总页数
	Records int         `json:"records"` // 数据总数
	Size    int         `json:"size"`    // 单页数量
}

// ---------------------------------------------------------------------------------------------------------------------
// 易宝支付总行编码列表
// ---------------------------------------------------------------------------------------------------------------------

type SellerYeepayBackBranchListReq struct {
	g.Meta `path:"/shop/yeepay/bank/branch/list" tags:"商品" method:"get" summary:"易宝支付支行编码列表接口" auth:"res:SellerMy:r"`

	model.PaginationInput
	Sort string `json:"sort"  d:"desc"         v:"in:desc,asc"                       dc:"排序条件" `
	Sidx string `json:"sidx"  d:"created_at"   v:"required|in:created_at"            dc:"排序字段" `

	Search   string `json:"search"      v:"y_string"` // 搜索
	BankCode string `json:"bank_code"   `             // 总行代号
}

type SellerYeepayBackBranchListRes struct {
	Items   interface{} `json:"items"    dc:"分页数据内容"`
	Page    int         `json:"page"`    // 分页号码
	Total   int         `json:"total"`   // 总页数
	Records int         `json:"records"` // 数据总数
	Size    int         `json:"size"`    // 单页数量
}

type SellerEntryTestReq struct {
	g.Meta `path:"/shop/entry/state" tags:"标签管理" method:"post" summary:"标签状态接口" auth:"res:SellerMy:r"`

	StoreId uint                 `json:"store_id"` // 标签编号
	State   model.StoreStateEnum `json:"state"`    // 标签状态： 10启用中 20已禁用
	Remark  string               `json:"remark"`
}

type SellerEntryTestRes struct {
}

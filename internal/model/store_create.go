package model

import "yinglianai.com/internal/model/entity"

// ---------------------------------------------------------------------------------------------------------------------
// 创建店铺
// ---------------------------------------------------------------------------------------------------------------------

type StoreCreateInput struct {
	StoreName       string        `json:"store_name"               ` // 店铺名称
	StoreLogo       string        `json:"store_logo"               ` // 店铺logo
	StoreType       StoreTypeEnum `json:"store_type"               ` // 店铺类型(ENUM): 1-卖家店铺; 2-供应商店铺
	StoreProvinceId int64         `json:"store_province_id"        ` // 省份
	StoreProvince   string        `json:"store_province"           ` // 省份
	StoreCityId     int64         `json:"store_city_id"            ` // 市
	StoreCity       string        `json:"store_city"               ` // 市
	StoreCountyId   int64         `json:"store_county_id"          ` // 县区
	StoreCounty     string        `json:"store_county"             ` // 县区
	StoreAddress    string        `json:"store_address"            ` // 店铺详细地址

	CompanyPhone     string `json:"company_phone"    ` // 店铺电话
	CompanyIntl      string `json:"company_intl"     ` // 电话国家码
	CompanyContacter string `json:"company_contacter"` // 联系人
	OtherContacter   string `json:"other_contacter"  ` // 其他联系人
	WxChat           string `json:"wx_chat"`           // 微信
	Follower         string `json:"follower"`          // 跟进人

	CompanyLegalPerson string `json:"company_legal_person"     ` // 公司法人
	CompanyIdcard      string `json:"company_idcard"           ` // 公司法人省份证

	CompanyBusinessLicense string `json:"company_business_license" ` // 营业执照
	CompanyDoorheadPhoto   string `json:"company_doorhead_photo"   ` // 门头照

	CompanyNature string `json:"company_nature"` // 公司性质：1010 厂商;1020 经销商;1030 代理商;1040 分销商;1050 个体户;1060 农业生产基地;1070 农业合作社;1080 农民经纪人;1090 其他
	CompanyType   string `json:"company_type"`   // 供应商公司类型: 10 企业商户;20 小微商户

	StoreNumber string `json:"store_number"             ` // 客户编码

	CreatorStoreId   uint `json:"creator_store_id"             ` // 注册者实体ID （自主注册-回填store_id; 代注册-回填代注册者store_id; 颖链后台注册-回填0）
	CertifierStoreId uint `json:"certifier_store_id"           ` // 认证者实体ID （第三方认证-回填代认证者store_id; 颖链后台认证-回填0）
	OwnerUserId      uint `json:"owner_user_id"               `  // 店铺/门店/公司的所属者Owner，唯一主账号的user_id
}

// AuditEnterprise 企业/个体
type AuditEnterprise struct {
	// -----------------------------------------------------------------------------------------------------------------
	// 商户主体信息
	// -----------------------------------------------------------------------------------------------------------------
	BusinessRole string `json:"business_role" d:"SHARE_MERCHANT"` // 商户签约类型
	//signType	商户签约类型	String	是	32	INDIVIDUAL(个体工商户)：一般为个体户、个体工商户、个体经营。ENTERPRISE(企业)：一般为有限公司、有限责任公司。INSTITUTION(事业单位)：包括国内各级、各类政府机构、事业单位等（如：公安、党 团、司法、交通、旅游、工商税务、市政、医疗、教育、学校等机构）。COMMUNITY(社会团体)。
	SignType string `json:"sign_type"               v:"required|in:INDIVIDUAL,ENTERPRISE,INSTITUTION,COMMUNITY#请输入商户签约类型"` // 商户签约类型
	//licenceNo	商户证件编号	String	是	64	统一社会信用代码证编号、事业单位法人证书编号、社会团体证书编号等，与商户签约类型匹配。
	LicenceNo string `json:"licence_no"             v:"required|max-length:64"`
	//licenceUrl	商户证件照片	String	是	256	上传图片前需调用文件上传接口将文件上传至易宝服务器。（请提供证件副本）
	LicenceUrl string `json:"licence_url"           v:"required|url|max-length:256"`
	//signName	商户签约名称	String	是	128	与商户证件主体名称一致。
	SignName string `json:"sign_name"               v:"required|max-length:128"`
	//shortName	商户简称	String	是	128	将在收银台页面或者支付完成页向买家展示。
	ShortName string `json:"short_name"             v:"required|max-length:128"`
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
	LegalLicenceType string `json:"legal_licence_type" v:"in:ID_CARD"`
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
	ContactName string `json:"contact_name"                       v:"required|max-length:512"`
	//contactLicenceNo	商户联系人证件号码	String	否	256	用于商户与易宝之间的业务联系，请按照真实联系人信息填写。不传默认法人证件号。
	ContactLicenceNo string `json:"contact_licence_no"            v:"required|max-length:256"`
	//contactMobile	商户联系人手机号	String	是	256	用于商户与易宝之间的业务联系，请按照真实联系人信息填写。
	//可用于商户后台（登陆、接收初始账号密码等).
	ContactMobile string `json:"contact_mobile"                   v:"required|max-length:256"`
	//contactEmail	商户联系人邮箱	String	是	256	1.可用于商户使用的产品/服务升级维护通知发送。
	//2.可用于商户通道报备。
	//3.可用于接收协议文件。
	//ContactEmail string `json:"contact_email"                     v:"required|max-length:256"`

	// -----------------------------------------------------------------------------------------------------------------
	// 结算账户信息
	// -----------------------------------------------------------------------------------------------------------------
	//bankAccountType	银行账户类型	String	是	32	企业：对公账户/单位结算卡个体户：对公账户/借记卡/存折UNIT_SETTLEMENT_CARD(单位结算卡)ENTERPRISE_ACCOUNT(对公账户)DEBIT_CARD(借记卡)PASSBOOK(存折)
	//BankAccountType string `json:"bank_account_type"             v:"required|in:UNIT_SETTLEMENT_CARD,ENTERPRISE_ACCOUNT,DEBIT_CARD,PASSBOOK"`
	// 账户名称
	//BankAccountName string `json:"bank_account_name"             v:"required|max-length:64"`
	//bankCardNo	银行账户号码	String	是	256
	//BankCardNo string `json:"bank_card_no"                       v:"required|max-length:256"`
	//bankCode	银行账户开户总行编码	String	否	64	总行编码和联行号二选一必填，编码请参考易宝支付总行编码。
	//BankCode string `json:"bank_code"                            v:"required|max-length:64"`
	// 支行
	//BankBranchCode string `json:"bank_branch_code"               v:"required|max-length:64"`

	// 纳税类别	一般纳税人/小规模纳税人
	TaxType string `json:"tax_type"`
	// 微信
	WxChat string `json:"wx_chat"`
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
	BankAccountName string `json:"bank_account_name"             v:"required|max-length:64"`
	//bankCardNo	银行账户号码	String	是	256
	BankCardNo string `json:"bank_card_no"                       v:"required|max-length:256"`
	//bankCode	银行账户开户总行编码	String	否	64	总行编码和联行号二选一必填，编码请参考易宝支付总行编码。
	BankCode string `json:"bank_code"                            v:"required|max-length:64"`
	// 支行
	BankBranchCode string `json:"bank_branch_code"               v:"required|max-length:64"`
	//openAccountLicenceUrl	开户许可证照片	String	是	256	为增加商户入网审核通过率，请上传开户许可证，上传图片前需调用文件上传接口将文件上传至易宝服务器。
	//如果无法提供开户许可证，还可提供基本存款账户信息、印鉴卡、结算账户开户回执单、银行电子回单、企业网银登录截图。
	//当商户类型为个体工商户时，还可以上传结算银行卡照片。
	OpenAccountLicenceUrl string `json:"open_account_licence_url" v:"required|max-length:256"`

	// 发票类型 电子发票/纸质普票/纸质专票
	InvoiceType string `json:"invoice_type"`

	//contactEmail	商户联系人邮箱	String	是	256	1.可用于商户使用的产品/服务升级维护通知发送。
	//2.可用于商户通道报备。
	//3.可用于接收协议文件。
	ContactEmail string `json:"contact_email"                     v:"required|max-length:256"`
}

// Collaboration 合作
type Collaboration struct {
	CityIdList            []*entity.StoreCoCity `json:"city_id_list"`             // 合作城市
	CategoryIdList        []int64               `json:"category_id_list"`         // 经营品类
	ShippingAddressIdList []int64               `json:"shipping_address_id_list"` // 生产发货地址
}

// ---------------------------------------------------------------------------------------------------------------------
// 店铺入驻
// ---------------------------------------------------------------------------------------------------------------------

type SellerStoreEntryInput struct {
	UserId  uint `json:"user_id"`
	StoreId uint `json:"store_id"`
	StoreCreateInput

	AuditEnterprise AuditEnterprise `json:"audit_enterprise"      ` // 企业/个体
	Collaboration   Collaboration   `json:"collaboration"      `    // 合作
}
type SellerStoreEntryOutput struct {
	SellerStoreEntryInput
	StoreStateId int    `json:"store_state_id"` // 店铺资料审核状态(ENUM): 3210-未审核;   3220-审核中 ;3230-审核不通过 ;  3240-审核通过
	StoreCertId  int    `json:"store_cert_id"`  // 店铺资料认证状态(ENUM): 3210-未认证;   3220-认证中 ;  3230-已认证
	AuditRemark  string `json:"audit_remark"`   // 审核备注

	YeepayBank *entity.YeepayBank `json:"yeepay_bank"`
}

// 采购商
type BuyerStoreEntryInput struct {
	UserId  uint `json:"user_id"`
	StoreId uint `json:"store_id"`
	StoreCreateInput

	AuditEnterprise AuditEnterpriseBuyer `json:"audit_enterprise"      ` // 企业/个体
}
type BuyerStoreEntryOutput struct {
	BuyerStoreEntryInput
	StoreStateId int    `json:"store_state_id"` // 店铺资料审核状态(ENUM): 3210-未审核;   3220-审核中 ;3230-审核不通过 ;  3240-审核通过
	StoreCertId  int    `json:"store_cert_id"`  // 店铺资料认证状态(ENUM): 3210-未认证;   3220-认证中 ;  3230-已认证
	AuditRemark  string `json:"audit_remark"`   // 审核备注
}

// AuditEnterpriseBuyer 企业/个体
type AuditEnterpriseBuyer struct {
	// -----------------------------------------------------------------------------------------------------------------
	// 商户主体信息
	// -----------------------------------------------------------------------------------------------------------------
	BusinessRole string `json:"business_role" d:"SHARE_MERCHANT"` // 商户签约类型
	//signType	商户签约类型	String	是	32	INDIVIDUAL(个体工商户)：一般为个体户、个体工商户、个体经营。ENTERPRISE(企业)：一般为有限公司、有限责任公司。INSTITUTION(事业单位)：包括国内各级、各类政府机构、事业单位等（如：公安、党 团、司法、交通、旅游、工商税务、市政、医疗、教育、学校等机构）。COMMUNITY(社会团体)。
	SignType string `json:"sign_type"               v:"required|in:INDIVIDUAL,ENTERPRISE,INSTITUTION,COMMUNITY#请输入商户签约类型"` // 商户签约类型
	//licenceNo	商户证件编号	String	是	64	统一社会信用代码证编号、事业单位法人证书编号、社会团体证书编号等，与商户签约类型匹配。
	LicenceNo string `json:"licence_no"             v:"max-length:64"`
	//licenceUrl	商户证件照片	String	是	256	上传图片前需调用文件上传接口将文件上传至易宝服务器。（请提供证件副本）
	LicenceUrl string `json:"licence_url"           v:"url|max-length:256"`
	//signName	商户签约名称	String	是	128	与商户证件主体名称一致。
	SignName string `json:"sign_name"               v:"max-length:128"`
	//shortName	商户简称	String	是	128	将在收银台页面或者支付完成页向买家展示。
	ShortName string `json:"short_name"             v:"max-length:128"`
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
	LegalLicenceType string `json:"legal_licence_type" v:"in:ID_CARD"`
	//legalLicenceNo	法人证件号码	String	是	256	请填写法人对应身份证件号码。
	LegalLicenceNo string `json:"legal_licence_no"     v:"required|max-length:256"`
	//legalLicenceFrontUrl	法人证件人像面照片	String	是	256	请上传带有人像面的法人证件照片。上传图片前需调用文件上传接口将文件上传至易宝服务器。
	LegalLicenceFrontUrl string `json:"legal_licence_front_url"  v:"url|max-length:256"`
	//legalLicenceBackUrl	法人证件非人像面照片	String	是	256	如为身份证，请上传国徽面照片；如为港澳台通行证，请上传人像面反面照片；如为护照，再次上传人像面照片即可。上传图片前需调用文件上传接口将文件上传至易宝服务器。
	LegalLicenceBackUrl string `json:"legal_licence_back_url"    v:"url|max-length:256"`

	// -----------------------------------------------------------------------------------------------------------------
	// 商户联系人信息
	// -----------------------------------------------------------------------------------------------------------------
	//contactName	商户联系人姓名	String	是	512	用于商户与易宝之间的业务联系，请按照真实联系人信息填写。
	ContactName string `json:"contact_name"                       v:"required|max-length:512"`
	//contactLicenceNo	商户联系人证件号码	String	否	256	用于商户与易宝之间的业务联系，请按照真实联系人信息填写。不传默认法人证件号。
	ContactLicenceNo string `json:"contact_licence_no"            v:"max-length:256"`
	//contactMobile	商户联系人手机号	String	是	256	用于商户与易宝之间的业务联系，请按照真实联系人信息填写。
	//可用于商户后台（登陆、接收初始账号密码等).
	ContactMobile string `json:"contact_mobile"                   v:"required|max-length:256"`
	//contactEmail	商户联系人邮箱	String	是	256	1.可用于商户使用的产品/服务升级维护通知发送。
	//2.可用于商户通道报备。
	//3.可用于接收协议文件。
	//ContactEmail string `json:"contact_email"                     v:"required|max-length:256"`

	// -----------------------------------------------------------------------------------------------------------------
	// 结算账户信息
	// -----------------------------------------------------------------------------------------------------------------
	//bankAccountType	银行账户类型	String	是	32	企业：对公账户/单位结算卡个体户：对公账户/借记卡/存折UNIT_SETTLEMENT_CARD(单位结算卡)ENTERPRISE_ACCOUNT(对公账户)DEBIT_CARD(借记卡)PASSBOOK(存折)
	//BankAccountType string `json:"bank_account_type"             v:"required|in:UNIT_SETTLEMENT_CARD,ENTERPRISE_ACCOUNT,DEBIT_CARD,PASSBOOK"`
	// 账户名称
	//BankAccountName string `json:"bank_account_name"             v:"required|max-length:64"`
	//bankCardNo	银行账户号码	String	是	256
	//BankCardNo string `json:"bank_card_no"                       v:"required|max-length:256"`
	//bankCode	银行账户开户总行编码	String	否	64	总行编码和联行号二选一必填，编码请参考易宝支付总行编码。
	//BankCode string `json:"bank_code"                            v:"required|max-length:64"`
	// 支行
	//BankBranchCode string `json:"bank_branch_code"               v:"required|max-length:64"`

	// 纳税类别	一般纳税人/小规模纳税人
	TaxType              string `json:"tax_type"`
	CompanyDoorheadPhoto string `json:"company_doorhead_photo"   v:"required|url|max-length:256"` // 门头照
	// 微信
	WxChat string `json:"wx_chat"`
	// 支付信息
	//PaymentInfo
}

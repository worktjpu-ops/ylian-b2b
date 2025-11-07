package consts

import "yinglianai.com/internal/model"

const (
	UserSessionKey = "UserSessionKey"
)

const (
	UserLevelId = 1001 // 普通用户登录
)

// ---------------------------------------------------------------------------------------------------------------------
// scope_opt 可见范围运算：IN 当前分组可见；NOT 当前分组不可见
// scope_obj 可见范围对象：tag 标签；store 店铺
// ---------------------------------------------------------------------------------------------------------------------
const (
	ScopeOptIn  model.ScopeOptEnum = "IN"
	ScopeOptNot model.ScopeOptEnum = "NOT"
)
const (
	ScopeObjTag   model.ScopeObjEnum = "tag"
	ScopeObjStore model.ScopeObjEnum = "store"
)

// ---------------------------------------------------------------------------------------------------------------------
// TagState  标签状态： 10启用中 20已禁用
// FreeState 权益类型： 0 无；10 包邮
// ---------------------------------------------------------------------------------------------------------------------
const (
	TagStateEnable  model.TagStateEnum = 10
	TagStateDisable model.TagStateEnum = 20
)
const (
	FreeStateNone model.FreeStateEnum = 0
	FreeStateMail model.FreeStateEnum = 10
)

// ---------------------------------------------------------------------------------------------------------------------
// 	ProtocolState 协议状态： 10 使用中; 20 已废除
// ---------------------------------------------------------------------------------------------------------------------

const (
	ProtocolStateEnable  model.ProtocolStateEnum = 10
	ProtocolStateDisable model.ProtocolStateEnum = 20
)

// ---------------------------------------------------------------------------------------------------------------------
// ApplyType  申请类型：b2s 采购商申请; s2b 供应商申请
// ApplyState 申请状态： 10 申请中; 20 已同意; 30 已拒绝
// ---------------------------------------------------------------------------------------------------------------------
const (
	ApplyTypeB2S model.ApplyTypeEnum = "b2s"
	ApplyTypeS2B model.ApplyTypeEnum = "s2b"
)

const (
	ApplyStateApply  model.ApplyStateEnum = 10
	ApplyStateAgree  model.ApplyStateEnum = 20
	ApplyStateRefuse model.ApplyStateEnum = 30
)

// ---------------------------------------------------------------------------------------------------------------------
// OptObj 操作对象：buyer_cert 采购商认证；seller_cert 供应商认证；admin_audit 认证审核；protocol_price 协议价
// ---------------------------------------------------------------------------------------------------------------------

const (
	OptObjBuyerCreate     model.OptObjEnum = "buyer_create"
	OptObjBuyerCert       model.OptObjEnum = "buyer_cert"
	OptObjSellerAddEntry  model.OptObjEnum = "seller_add_entry"
	OptObjSellerEditEntry model.OptObjEnum = "seller_edit_entry"
	OptObjAdminAudit      model.OptObjEnum = "admin_audit"
	OptObjProtocolPrice   model.OptObjEnum = "protocol_price"
)

const (
	OptAdd    model.OptEnum = "add"
	OptUpdate model.OptEnum = "update"
	OptDelete model.OptEnum = "delete"
)

// ---------------------------------------------------------------------------------------------------------------------
// company_nature 公司性质:1010 厂商;1020 经销商;1030 代理商;1040 分销商;1050 个体户;1060 农业生产基地;1070 农业合作社;1080 农民经纪人;1090 其他
// CompanyType   string `json:"company_type"               v:"required|in:10,20#公司类型"` // 供应商公司类型: 10 企业商户;20 小微商户
// InvoiceType 发票类型 电子发票/纸质普票/纸质专票
// TaxType 一般纳税人/小规模纳税人
// ---------------------------------------------------------------------------------------------------------------------

const (
	CompanyNatureManufacturer            model.CompanyNatureEnum = 1010 //公司性质:厂商
	CompanyNatureDealer                  model.CompanyNatureEnum = 1020 //公司性质:经销商
	CompanyNatureAgent                   model.CompanyNatureEnum = 1030 //公司性质:代理商
	CompanyNatureDistributor             model.CompanyNatureEnum = 1040 //公司性质:分销商
	CompanyNatureIndividualBusiness      model.CompanyNatureEnum = 1050 //公司性质:个体户
	CompanyNatureAgriculturalBase        model.CompanyNatureEnum = 1060 //公司性质:农业生产基地
	CompanyNatureAgriculturalCooperative model.CompanyNatureEnum = 1070 //公司性质:农业合作社
	CompanyNatureFarmerBroker            model.CompanyNatureEnum = 1080 //公司性质:农民经纪人
	CompanyNatureOther                   model.CompanyNatureEnum = 1090 //公司性质:其他
)

const (
	CompanyTypeEnterprise = "10" //供应商公司类型: 企业商户
	CompanyTypeMicro      = "20" //供应商公司类型: 小微商户
)

const (
	InvoiceTypeElectronic model.InvoiceTypeEnum = "Electronic" //发票类型: 电子发票
	InvoiceTypePaper      model.InvoiceTypeEnum = "Paper"      //发票类型: 纸质普票
	InvoiceTypeSpecial    model.InvoiceTypeEnum = "Special"    //发票类型: 纸质专票
)

const (
	TaxTypeGeneralTaxpayer    model.TaxTypeEnum = "GeneralTaxpayer"    //税种: 一般纳税人
	TaxTypeSmallScaleTaxpayer model.TaxTypeEnum = "SmallScaleTaxpayer" //税种: 小规模纳税人
)

// ---------------------------------------------------------------------------------------------------------------------
// 退款
// ReturnStateId  卖家处理状态(ENUM): 3100-【客户】提交退单;3110-审核通过;3211-颖链自动审核通过;3120-审核不通过;3130-【客户】买家取消
// ServiceTypeId  服务类型(ENUM):1-退款;2-退货;3-换货;4-维修
// ReturnChannelFlag   渠道是否退款(ENUM): 0-待退; 1-已退; 2-异常
// ---------------------------------------------------------------------------------------------------------------------

const (
	ReturnStateCustomerSubmit model.ReturnStateEnum = 3100 //卖家处理状态:【客户】提交退单
	ReturnStateAuditPass      model.ReturnStateEnum = 3110 //卖家处理状态:审核通过
	ReturnStateAuditReject    model.ReturnStateEnum = 3120 //卖家处理状态:审核不通过
	ReturnStateCustomerCancel model.ReturnStateEnum = 3130 //卖家处理状态:【客户】买家取消
)
const (
	ReturnTypeRefund model.ReturnTypeEnum = 1 //服务类型: 退款
	ReturnTypeReturn model.ReturnTypeEnum = 2 //服务类型: 退货
	ReturnTypeChange model.ReturnTypeEnum = 3 //服务类型: 换货
	ReturnTypeRepair model.ReturnTypeEnum = 4 //服务类型: 维修
)
const (
	ReturnRefundStateWait    model.ReturnRefundStateEnum = 0 //渠道是否退款: 待退
	ReturnRefundStateSuccess model.ReturnRefundStateEnum = 1 //渠道是否退款: 已退
	ReturnRefundStateError   model.ReturnRefundStateEnum = 2 //渠道是否退款: 异常
)

const (
	SS_TYPE_SHIPPING          uint = 1
	SS_TYPE_DELIVERY          uint = 2
	SS_TYPE_CUSTOMER_DELIVERY uint = 20
)

// FeeApplyState   付费订阅状态：10 待审核;20 通过;30 不通过
const (
	FeeApplyStateWait   model.FeeApplyStateEnum = 10 //待审核
	FeeApplyStatePass   model.FeeApplyStateEnum = 20 //通过
	FeeApplyStateReject model.FeeApplyStateEnum = 30 //不通过
)

// FeeApplyFrom   付费订阅申请来源：颖链客服申请 y2y,供应商申请 s2y
const (
	FeeApplyFromY2Y model.FeeApplyFromEnum = "y2y" //颖链客服申请
	FeeApplyFromS2Y model.FeeApplyFromEnum = "s2y" //供应商申请
)

// FeeSrvId      付费服务：平台使用费 PlatformFee；平台基础服务费 BaseSrvFee；诚信经营保证金 DepositFee
const (
	FeeSrvIdPlatformFee model.FeeSrvIdEnum = "PlatformFee" //平台使用费
	FeeSrvIdBaseSrvFee  model.FeeSrvIdEnum = "BaseSrvFee"  //平台基础服务费
	FeeSrvIdDepositFee  model.FeeSrvIdEnum = "DepositFee"  //诚信经营保证金
)

// FeeState      状态：10 待审核;20 通过;30 不通过
const (
	FeeStateWait   model.FeeStateEnum = 10 //待审核
	FeeStatePass   model.FeeStateEnum = 20 //审核通过
	FeeStateReject model.FeeStateEnum = 30 //审核不通过
)

// VisibleScope  客户可见范围：ALL 全部可见;SELF 独享;GROUP 共享
const (
	VisibleScopeAll   model.VisibleScopeEnum = "ALL"   //全部可见
	VisibleScopeSelf  model.VisibleScopeEnum = "SELF"  //独享
	VisibleScopeGroup model.VisibleScopeEnum = "GROUP" //共享
)

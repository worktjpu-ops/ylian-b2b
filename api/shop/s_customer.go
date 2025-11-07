package shop

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model"
)

// ---------------------------------------------------------------------------------------------------------------------
// 客户管理：下载模板
// ---------------------------------------------------------------------------------------------------------------------

type SellerCustomerTplReq struct {
	g.Meta `path:"/shop/customer/tpl" tags:"客户管理" method:"get" summary:"下载模板接口" auth:"res:SellerCustomer:r"`
}

type SellerCustomerTplRes struct{}

// ---------------------------------------------------------------------------------------------------------------------
// 客户管理：导入
// ---------------------------------------------------------------------------------------------------------------------

type SellerCustomerImportExcelReq struct {
	g.Meta `path:"/shop/customer/import" tags:"客户管理" method:"post" summary:"客户管理导入接口" auth:"res:SellerCustomer:c"`
}

type SellerCustomerImportExcelRes model.SellerImportOutput

// ---------------------------------------------------------------------------------------------------------------------
// 客户管理: 列表
// ---------------------------------------------------------------------------------------------------------------------

type SellerCustomerListParams struct {
	model.PaginationInput
	Sort string `json:"sort"  d:"desc"         v:"in:desc,asc"             dc:"排序条件" `
	Sidx string `json:"sidx"  d:"created_at"   v:"required|in:created_at"  dc:"排序字段" `
	model.TimeRange

	Search           string                `json:"search"      v:"y_search"        `                                                                     // 搜索（客户名称/编码/联系人/电话）
	BuyerStoreCert   []model.StoreCertEnum `json:"buyer_store_cert"                `                                                                     // 认证
	BuyerStoreId     uint                  `json:"buyer_store_id"                  `                                                                     // 门店编号
	SalesmanIds      []uint                `json:"salesman_ids"                    `                                                                     // 业务员
	StoreType        uint                  `json:"store_type"                      `                                                                     // 客户类别：门店/集团
	TagIds           []int64               `json:"tag_ids"                         `                                                                     // 客户标签
	CustomerFromType string                `json:"customer_from_type"  v:"in:self_register,register_by_me,others_store_register"                       ` // 客户来源（自主注册，本店代注册，其它店铺代注册）
}

type SellerCustomerListReq struct {
	g.Meta `path:"/shop/customer/list" tags:"客户管理" method:"get" summary:"客户管理列表接口" auth:"res:SellerCustomer:r"`

	SellerCustomerListParams
}

type SellerCustomerListRes struct {
	Items   interface{} `json:"items"    dc:"分页数据内容"`
	Page    int         `json:"page"`    // 分页号码
	Total   int         `json:"total"`   // 总页数
	Records int         `json:"records"` // 数据总数
	Size    int         `json:"size"`    // 单页数量
}
type SellerCustomerExportListReq struct {
	g.Meta `path:"/shop/customer/export" tags:"客户管理" method:"get" summary:"客户管理列表导出接口" auth:"res:SellerCustomer:r"`

	SellerCustomerListParams
}

type SellerGetAllSimpleCustomersReq struct {
	g.Meta `path:"/shop/customer/all" tags:"客户管理" method:"get" summary:"客户管理列表接口" auth:"res:SellerCustomer:r"`

	model.SimpleCustomerInput
}
type SellerGetAllSimpleCustomersRes []*model.SimpleCustomer

// ---------------------------------------------------------------------------------------------------------------------
// 客户管理: 详情
// ---------------------------------------------------------------------------------------------------------------------

type SellerCustomerDetailReq struct {
	g.Meta `path:"/shop/customer" tags:"客户管理" method:"get" summary:"客户详情接口" auth:"res:SellerCustomer:r"`

	BuyerStoreId uint `json:"buyer_store_id"          v:"required#请输入集团/门店编号"`
}

type SellerCustomerDetailRes model.SellerCustomerDetail

// ---------------------------------------------------------------------------------------------------------------------
// 客户管理: 新增
// ---------------------------------------------------------------------------------------------------------------------

type CustomerAdd struct {
	Phone       string `p:"phone"    v:"required|phone#请输入联系电话|联系电话格式错误"`
	CountryCode string `p:"country_code" d:"+86" v:"required#请输入国家码"`

	StoreType uint   `json:"store_type"               v:"required|in:1,11#请输入客户属性"`         // 店铺类型(ENUM): 1-卖家店铺; 2-供应商店铺
	StoreName string `json:"store_name"               v:"required|y_customer_name#请输入客户名称"` // 店铺名称
}

type SellerCustomerCert struct {
	LegalLicenceFrontUrl string `json:"legal_licence_front_url"   v:"url|max-length:256"`
	LegalLicenceBackUrl  string `json:"legal_licence_back_url"    v:"url|max-length:256"`

	CompanyLegalPerson     string `json:"company_legal_person"     `        // 公司法人
	CompanyIdcard          string `json:"company_idcard"           `        // 公司法人省份证
	CompanyDoorheadPhoto   string `json:"company_doorhead_photo"   v:"url"` // 门头照
	CompanyBusinessLicense string `json:"company_business_license" v:"url"` // 营业执照
}

type SellerCustomerContactInfo struct {
	//门店/公司的地址，同时是收货默认地址
	StoreAddress          model.DomesticAddress `json:"store_address"                ` // 门店地址，同时也是默认收货地址
	SecondDeliveryAddress model.DomesticAddress `json:"second_delivery_address"      ` // 其它收货地址
	CompanyContacter      string                `json:"company_contacter"            ` // 其他联系人
	OtherContacter        string                `json:"other_contacter"              ` // 其他联系人
}

type SellerCustomerAddReq struct {
	g.Meta `path:"/shop/customer/add" tags:"客户管理" method:"post" summary:"客户管理添加接口" auth:"res:SellerCustomer:c"`

	CustomerAdd
	SellerCustomerCert
	IsCert bool `json:"is_cert"        d:"false"`

	//联系信息， 联系人取SellerCustomerCert的CompanyLegalPerson
	SellerCustomerContactInfo
	CustomerExtraInfo
	TagIds          []int64 `json:"tag_ids"                 `
	SetVisibleScope *model.AddCustomerVisibleScopeInput
}

type SellerCustomerAddRes struct{}

// ---------------------------------------------------------------------------------------------------------------------
// 客户管理: 编辑
// ---------------------------------------------------------------------------------------------------------------------

type CustomerExtraInfo struct {
	CreditAmount   float64 `json:"credit_amount"  `    // 赊账额度
	OrderAutoAudit bool    `json:"order_auto_audit"  ` // 订单自动审核的开关，true和false
	SettlementType string  `json:"settlement_type"  `  // 结算方式{ PayFirst|PayAfterDelivery|MonthPay|RegularPay|RollingPay|NonFixedTermPay }

	//结算方式的定义
	//SETTLEMENT_TYPE_PAY_FIRST          string = "PayFirst"         //先款后货：订单未付款会限制订单审核，出库后自动核销冲减
	//SETTLEMENT_TYPE_PAY_AFTER_DELIVERY string = "PayAfterDelivery" //货到付款：下单后可先出库，若出库后未即时结清则视为逾期
	//SETTLEMENT_TYPE_MONTH_PAY          string = "MonthPay"         //月结：代表每月产生的应收款定期结算。账单周期一般为一个月。结算周期可能超过一个月，如45天、60天等，系统会在对账日之后到结算日之前的时间内提醒
	//SETTLEMENT_TYPE_REGULAR_PAY        string = "RegularPay"       //定期结算：同月结的区别是月内多个对账日。对账日若选择30或31日，则默认代表月末最后一天
	//SETTLEMENT_TYPE_ROLLING_PAY        string = "RollingPay"       //滚动结算：应收产生后N天必须付款。没有专门的对账流程，默认签收即确定应收款
	//SETTLEMENT_TYPE_NON_FIXED_TERM_PAY string = "NonFixedTermPay"  //不固定期限：不限定账期，不计算到期应收款
}

type CustomerEdit struct {
	BuyerStoreId uint   `json:"buyer_store_id"  v:"required#请输入门店ID"     `
	Phone        string `p:"phone"    `
	CountryCode  string `p:"country_code"`
	StoreName    string `json:"store_name"               ` // 店铺名称
}

type SellerCustomerEditReq struct {
	g.Meta `path:"/shop/customer/edit" tags:"客户管理" method:"post" summary:"客户管理编辑接口" auth:"res:SellerCustomer:c"`

	CustomerEdit
	SellerCustomerCert
	//IsCert bool `json:"is_cert"        d:"false"`

	//联系信息， 联系人取SellerCustomerCert的CompanyLegalPerson
	SellerCustomerContactInfo
	CustomerExtraInfo
	TagIds []int64 `json:"tag_ids"                 `
}

type SellerCustomerEditRes struct{}

type SellerCustomerSettlementReq struct {
	g.Meta `path:"/shop/customer/settlement" tags:"客户管理" method:"post" summary:"客户管理-结算信息编辑接口" auth:"res:SellerCustomer:c"`

	BuyerStoreId uint `json:"buyer_store_id"  v:"required#请输入门店ID"     `
	CustomerExtraInfo
}

type SellerCustomerSettlementRes struct{}

// ---------------------------------------------------------------------------------------------------------------------
// 客户管理: 文本批量新增
// ---------------------------------------------------------------------------------------------------------------------

type SellerCustomerTxtPreviewReq struct {
	g.Meta `path:"/shop/customer/txt/preview" tags:"客户管理" method:"post" summary:"客户管理添加接口" auth:"res:SellerCustomer:c"`

	Content   string `json:"content"`
	IsOnlyErr bool   `json:"is_only_err"`
}
type SellerCustomerTxtPreviewRes model.CustomerTxtAddOutput

// ---------------------------------------------------------------------------------------------------------------------
// 客户管理: 文本批量新增
// ---------------------------------------------------------------------------------------------------------------------

type SellerCustomerTxtAddReq struct {
	g.Meta `path:"/shop/customer/txt/add" tags:"客户管理" method:"post" summary:"客户管理添加接口" auth:"res:SellerCustomer:c"`

	Content   string `json:"content"`
	IsOnlyErr bool   `json:"is_only_err"`
}
type SellerCustomerTxtAddRes model.CustomerTxtAddOutput

// ---------------------------------------------------------------------------------------------------------------------
// 客户管理: 绑定
// ---------------------------------------------------------------------------------------------------------------------

type SellerBindBuyerReq struct {
	g.Meta `path:"/shop/customer/bind" tags:"客户管理" method:"post" summary:"客户管理绑定接口" auth:"res:SellerCustomer:c"`

	BuyerStoreIds []uint `json:"buyer_store_ids"          v:"required#请输入集团/门店编号"`
}

type SellerBindBuyerRes struct{}

// 客户管理: 解除绑定
// ---------------------------------------------------------------------------------------------------------------------

type SellerUnBindBuyerReq struct {
	g.Meta `path:"/shop/customer/unbind" tags:"客户管理" method:"post" summary:"客户管理绑定接口" auth:"res:SellerCustomer:d"`

	BuyerStoreIds []uint `json:"buyer_store_ids"          v:"required#请输入集团/门店编号"`
}

type SellerUnBindBuyerRes struct{}

// ---------------------------------------------------------------------------------------------------------------------
// 客户管理: 删除
// ---------------------------------------------------------------------------------------------------------------------

type SellerCustomerRemoveReq struct {
	g.Meta `path:"/shop/customer/remove" tags:"客户管理" method:"post" summary:"客户管理删除接口" auth:"res:SellerCustomer:d"`
	Ids    []uint `json:"ids"   ` // 客户管理编号
}

type SellerCustomerRemoveRes struct {
}

// ---------------------------------------------------------------------------------------------------------------------
// 客户管理: 认证资料
// ---------------------------------------------------------------------------------------------------------------------

type SellerCustomerCertEditReq struct {
	g.Meta `path:"/shop/customer/cert/edit" tags:"客户管理" method:"post" summary:"添加客户认证资料接口" auth:"res:SellerCustomer:u"`

	BuyerStoreId uint `json:"buyer_store_id"          v:"required#请输入集团/门店编号"`

	//legalLicenceFrontUrl	法人证件人像面照片	String	是	256	请上传带有人像面的法人证件照片。上传图片前需调用文件上传接口将文件上传至易宝服务器。
	LegalLicenceFrontUrl string `json:"legal_licence_front_url"  v:"url|max-length:256"`
	//legalLicenceBackUrl	法人证件非人像面照片	String	是	256	如为身份证，请上传国徽面照片；如为港澳台通行证，请上传人像面反面照片；如为护照，再次上传人像面照片即可。上传图片前需调用文件上传接口将文件上传至易宝服务器。
	LegalLicenceBackUrl string `json:"legal_licence_back_url"    v:"url|max-length:256"`

	CompanyLegalPerson     string `json:"company_legal_person"     `        // 公司法人 v:"required#请输入法人姓名"
	CompanyIdcard          string `json:"company_idcard"           `        // 公司法人省份证
	CompanyDoorheadPhoto   string `json:"company_doorhead_photo"   `        // 门头照 v:"required|url#请输入法人门头照"
	CompanyBusinessLicense string `json:"company_business_license" v:"url"` // 营业执照
}
type SellerCustomerCertEditRes struct{}

// ---------------------------------------------------------------------------------------------------------------------
// 客户管理: 获取认证资料
// ---------------------------------------------------------------------------------------------------------------------

type SellerCustomerCertReq struct {
	g.Meta `path:"/shop/customer/cert" tags:"客户管理" method:"get" summary:"获取客户认证资料接口" auth:"res:SellerCustomer:r"`

	BuyerStoreId uint `json:"buyer_store_id"           v:"required#请输入集团/门店编号"`
}
type SellerCustomerCertRes model.CustomerCertInfo

// ---------------------------------------------------------------------------------------------------------------------
// 客户管理: 认证记录
// ---------------------------------------------------------------------------------------------------------------------

type SellerCustomerCertRecordReq struct {
	g.Meta `path:"/shop/customer/cert/record" tags:"客户管理" method:"get" summary:"获取客户认证记录接口" auth:"res:SellerCustomer:r"`

	model.PaginationInput
	Sort string `json:"sort"  d:"desc"         v:"in:desc,asc"                       dc:"排序条件" `
	Sidx string `json:"sidx"  d:"created_at"   v:"required|in:created_at"            dc:"排序字段" `
	model.TimeRange

	Search       string `json:"search"         v:"y_search"` // 搜索
	BuyerStoreId uint   `json:"buyer_store_id" v:"required#请输入集团/门店编号"`
}
type SellerCustomerCertRecordRes struct {
	Items   interface{} `json:"items"    dc:"分页数据内容"`
	Page    int         `json:"page"`    // 分页号码
	Total   int         `json:"total"`   // 总页数
	Records int         `json:"records"` // 数据总数
	Size    int         `json:"size"`    // 单页数量
}

// ---------------------------------------------------------------------------------------------------------------------
// 客户管理：下载认证模板
// ---------------------------------------------------------------------------------------------------------------------

type SellerCustomerCertTplReq struct {
	g.Meta `path:"/shop/customer/cert/tpl" tags:"客户管理" method:"get" summary:"下载认证模板接口" auth:"res:SellerCustomer:r"`

	SellerCustomerListParams
}

// ---------------------------------------------------------------------------------------------------------------------
// 客户管理：认证导入
// ---------------------------------------------------------------------------------------------------------------------

type SellerCustomerCertImportExcelReq struct {
	g.Meta `path:"/shop/customer/cert/import" tags:"客户管理" method:"post" summary:"客户认证导入接口" auth:"res:SellerCustomer:c"`
}

type SellerCustomerCertImportExcelRes model.SellerImportOutput

// ---------------------------------------------------------------------------------------------------------------------
// 客户管理：设置可见范围
// ---------------------------------------------------------------------------------------------------------------------

type SellerSetCustomerVisibleReq struct {
	g.Meta `path:"/shop/customer/visibleScope" tags:"客户管理" method:"post" summary:"客户认证导入接口" auth:"res:SellerCustomer:u"`

	model.AddCustomerVisibleScopeInput
}

type SellerSetCustomerVisibleRes struct{}

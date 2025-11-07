package supplier

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model"
	"yinglianai.com/utility/core/ml"
)

// YlSupplierManageEditReq 供应商编辑请求
type YlSupplierManageEditReq struct {
	g.Meta `path:"/manage/supplier/supplierManage/edit" tags:"供应商编辑" method:"post" summary:"供应商编辑接口" auth:"res:YlSellerManager:u"`

	StoreId                uint   `json:"store_id"              `               // 供应商编号
	StoreName              string `json:"store_name"         `                  // 供应商名称
	StoreAddress           string `json:"store_address"        `                // 供应商地址
	CompanyContacter       string `json:"company_contacter"            `        // 供应商联系人
	CompanyPhone           string `json:"company_phone"            `            // 供应商联系电话
	CompanyBusinessLicense string `json:"company_business_license"            ` // 供应商营业执照

	StoreType       uint   `json:"store_type"               ` // 店铺类型(ENUM): 1-卖家店铺; 2-供应商店铺
	StoreLogo       string `json:"store_logo"               ` // 店铺logo
	StoreProvinceId int64  `json:"store_province_id"        ` // 省份
	StoreProvince   string `json:"store_province"           ` // 省份
	StoreCityId     int64  `json:"store_city_id"            ` // 市
	StoreCity       string `json:"store_city"               ` // 市
	StoreCountyId   int64  `json:"store_county_id"          ` // 县区
	StoreCounty     string `json:"store_county"             ` // 县区
	StoreStateId    string `json:"store_state_id"          `  //审核状态

	CompanyNature string `json:"company_nature"             ` // 公司性质：1010 厂商;1020 经销商;1030 代理商;1040 分销商;1050 个体户;1060 农业生产基地;1070 农业合作社;1080 农民经纪人;1090 其他
	CompanyType   string `json:"company_type"               ` // 供应商公司类型: 10 企业商户;20 小微商户

	CompanyExpInfo string `json:"company_exp_info"               ` // 额外认证信息
	IsEnableAudit  bool   `json:"is_enable_audit"             `    //供应商的认证审核特权，开启即把其添加的采购商自动审核通过
}

// YlSupplierManageEditRes 供应商编辑响应
type YlSupplierManageEditRes struct {
	AffectedRow int64 `json:"affected_row"              ` //影响行数，1说明成功编辑一行，0说明失败
}

// YlSupplierManageListReq 供应商管理list请求
type YlSupplierManageListReq struct {
	g.Meta `path:"/manage/supplier/supplierManage/list" tags:"供应商管理" method:"get" summary:"供应商管理list接口" auth:"res:YlSellerManager:r"`
	ml.BaseList

	StoreName string `json:"store_name"  dc:"搜索关键词"`
	TagName   string `json:"tag_name"  dc:"搜索标签关键词"`

	model.TimeRange
	ActiveUserType string `json:"active_user_type"  where:"EQ"     `
	StoreType      int    `json:"store_type"  d:"2"              ` // 店铺类型: 1-卖家店铺; 11-卖家集团；2-供应商店铺；22-供应商集团
	//StoreNameLike string `json:"store_name_like"  dc:"搜索关键词"`
}

type YlSupplierManageListRes struct {
	Items []*model.SupplierManage `json:"items"` // 列表
	//Items   []*entity.SupplierManageRegister // 列表
	Page    int `json:"page"`    // 分页号码
	Total   int `json:"total"`   // 总页数
	Records int `json:"records"` // 数据总数
	Size    int `json:"size"`    // 单页数量
}

// YlSupplierManageStatisticsReq 采购商管理Statistics请求
type YlSupplierManageStatisticsReq struct {
	g.Meta `path:"/manage/supplier/supplierManage/statistics" tags:"供应商管理" method:"get" summary:"供应商管理Statistics接口" auth:"res:YlSellerManager:r"`

	model.TimeRange
	StoreType model.StoreTypeEnum `json:"store_type"  d:"2"              ` // 店铺类型(ENUM): 1-卖家店铺; 11-卖家集团；2-供应商店铺；22-供应商集团
}

type YlSupplierManageStatisticsRes struct {
	AAuCount            int `json:"a_au_count"`             // A类活跃客户数
	BAuCount            int `json:"b_au_count"`             // B类活跃客户数
	CAuCount            int `json:"c_au_count"`             // C类活跃客户数
	InAuCount           int `json:"in_au_count"`            // 非活跃客户数
	WithoutPayUserCount int `json:"without_pay_user_count"` // 未支付客户数
	NewUserCount        int `json:"new_user_count"`         // 新增客户数
	TotalUserCount      int `json:"total_user_count"`       // 全部客户数
}

// YlSupplierManageTagReq 供应商管理标签请求
type YlSupplierManageTagReq struct {
	g.Meta `path:"/manage/supplier/supplierManage/tag" tags:"供应商管理" method:"get" summary:"供应商管理标签接口" auth:"res:YlSellerManager:r"`

	StoreType uint `json:"store_type"` // 标签类型
	//TagName string `json:"tag_name"  dc:"搜索关键词"`
}

type YlSupplierManageTagRes model.TagManageOutput

type YlSupplierManageTagListReq struct {
	g.Meta `path:"/manage/supplier/supplierManage/tag/admin/list" tags:"标签管理" method:"get" summary:"标签列表接口" auth:"res:YlSellerManager:r"`

	model.PaginationInput
	StoreType uint `json:"store_type" dc:"标签类型" v:"in:1,2"` // 标签类型： 1采购商 2供应商
}

type YlSupplierManageTagListRes model.TagListOutput

// YlSupplierManageYeePaySubmitReq 供应商易宝支付提交审核请求
type YlSupplierManageYeePaySubmitReq struct {
	g.Meta `path:"/manage/supplier/supplierManage/yeepaySubmit" tags:"易宝支付:提交信息" method:"post" summary:"易宝支付接口" auth:"res:YlSellerManager:u"`

	StoreId uint `json:"store_id"              ` // 供应商编号
}

// YlSupplierManageYeePaySubmitRes 供应商易宝支付提交审核响应
type YlSupplierManageYeePaySubmitRes struct {
	SubmitResult error `json:"submit_result"              ` //提交之后的状态，成功和失败，都返回原因
}

// YlSupplierManageYeePaySyncReq 供应商易宝支付审核状态同步请求
type YlSupplierManageYeePaySyncReq struct {
	g.Meta `path:"/manage/supplier/supplierManage/yeepaySync" tags:"易宝支付:同步信息" method:"post" summary:"易宝支付接口" auth:"res:YlSellerManager:u"`

	StoreId uint `json:"store_id"              ` // 供应商编号
}

// YlSupplierManageYeePaySyncRes 供应商易宝支付审核状态同步响应
type YlSupplierManageYeePaySyncRes struct {
	SyncResult error `json:"sync_result"              ` //询问审核状态，成功和失败，都返回原因
}

// YlSupplierManageYeePayStatusReq 供应商易宝支付审核状态获取请求
type YlSupplierManageYeePayStatusReq struct {
	g.Meta `path:"/manage/supplier/supplierManage/yeepayStatus" tags:"易宝支付:获取状态" method:"get" summary:"易宝支付接口" auth:"res:YlSellerManager:r"`

	StoreId uint `json:"store_id"              ` // 供应商编号
}

// YlSupplierManageYeePayStatusRes 供应商易宝支付审核状态获取响应
type YlSupplierManageYeePayStatusRes struct {
	MerId               int64  `json:"mer_id"                              ` // 自增 id
	StoreId             uint   `json:"store_id"                          `   // 店铺 id
	UserId              uint   `json:"user_id"                            `  // 操作用户 id
	MerchantNo          string `json:"merchant_no"                    `      // 入网生成的易宝内部商户编号
	ApplicationNo       string `json:"application_no"              `         // 入网申请单编号
	RequestNo           string `json:"request_no"                      `     // 入网请求号
	ApplicationStatus   string `json:"application_status"      `             // 申请状态 REVIEWING:申请审核中 REVIEW_BACK:申请已驳回 AGREEMENT_SIGNING:协议待签署 BUSINESS_OPENING:业务开通中 COMPLETED:申请已完成
	AgreementSignUrl    string `json:"agreement_sign_url"      `             // 当申请状态为“协议待签署”时，回调给商户该协议签署地址
	ProgressDescription string `json:"progress_description"  `               // 当申请状态为“真实性验证中”时，回调给商户入网进度说明。\"REMIT_AUTH\"(待打款验资)
	AuditOpinion        string `json:"audit_opinion"                `        // “申请已驳回”或者“申请已完成”时，回传的审核意见
	MerchantStatus      string `json:"merchant_status"            `          // 商户状态 ACTIVE：活跃中 FROZEN：已冻结 OPERATION_EXCEPTION：运营异常
	ReasonList          string `json:"reason_list"                    `      // 运营异常原因 SILENT_MERCHANT：沉默商户 INSPECTION_EXCEPTION：巡检异常 SUPPLEMENTARY_MATERIAL_TIMEOUT：后补材料超时 AGGREEMENT_NOT_RECEIVE：协议未回 OTHER：其他
	NotifyText          string `json:"notify_text"                    `      // 易宝回调信息
}

// YlSupplierManageDisableReq 供应商主体账号禁用请求
type YlSupplierManageDisableReq struct {
	g.Meta `path:"/manage/supplier/supplierManage/accountDisable" tags:"禁用账号" method:"post" summary:"禁用账号接口" auth:"res:YlSellerManager:u"`

	StoreId uint `json:"store_id"              ` // 供应商编号
}

// YlSupplierManageDisableRes 供应商主体账号启用响应
type YlSupplierManageDisableRes struct {
	AffectedUsers []uint `json:"affected_users"              ` //禁用所有的user账号，都返回其userid
}

// YlSupplierManageEnableReq 供应商主体账号禁用请求
type YlSupplierManageEnableReq struct {
	g.Meta `path:"/manage/supplier/supplierManage/accountEnable" tags:"启用账号" method:"post" summary:"启用账号接口" auth:"res:YlSellerManager:u"`

	StoreId uint `json:"store_id"              ` // 供应商编号
}

// YlSupplierManageEnableRes 供应商主体账号启用响应
type YlSupplierManageEnableRes struct {
	AffectedUsers []uint `json:"affected_users"              ` //启用所有的user账号，都返回其userid
}

// YlSupplierManageBindStoreReq 供应商易绑定采购商请求
type YlSupplierManageBindStoreReq struct {
	g.Meta `path:"/manage/supplier/supplierManage/bindStore" tags:"合作采购商绑定" method:"post" summary:"合作采购商绑定接口" auth:"res:YlSellerManager:u"`

	StoreId       uint   `json:"store_id"              `   // 供应商编号
	BuyerStoreIds []uint `json:"buyer_store_ids"         ` // 采购商编号
}

// YlSupplierManageBindStoreRes 供应商绑定采购商响应
type YlSupplierManageBindStoreRes struct {
	BindResult error `json:"bind_result"              ` //成功和失败，都返回原因
}

// YlSupplierManageGetDiscountReq 供应商活动折扣信息请求
type YlSupplierManageGetDiscountReq struct {
	g.Meta `path:"/manage/supplier/supplierManage/getDiscount" tags:"活动折扣" method:"get" summary:"活动折扣接口" auth:"res:YlSellerManager:r"`

	StoreId uint `json:"store_id"              ` // 供应商编号
}

// YlSupplierManageGetDiscountRes 供应商活动折扣信息响应
type YlSupplierManageGetDiscountRes struct {
	CashDiscount float64 `json:"cash_discount"              ` //折扣信息
}

// YlSupplierManageSetDiscountReq 供应商活动折扣设置请求
type YlSupplierManageSetDiscountReq struct {
	g.Meta `path:"/manage/supplier/supplierManage/setDiscount" tags:"活动折扣" method:"post" summary:"活动折扣接口" auth:"res:YlSellerManager:u"`

	StoreId       uint    `json:"store_id"              `      // 供应商编号
	CashDiscount  float64 `json:"cash_discount"              ` //折扣信息
	PaymentTypeId uint    `json:"payment_type_id"          `   //折扣
}

// YlSupplierManageSetDiscountRes 供应商活动折扣设置响应
type YlSupplierManageSetDiscountRes struct {
	CashDiscount float64 `json:"cash_discount"              ` //折扣信息
}

// YlSupplierManageAuditReq 供应商认证审核
type YlSupplierManageAuditReq struct {
	g.Meta `path:"/manage/supplier/supplierManage/audit" tags:"供应商认证审核" method:"post" summary:"供应商认证审核" auth:"res:YlSellerManager:u"`

	StoreId    uint `json:"store_id"              `    //
	AuditState uint `json:"audit_state"              ` //
}

// YlSupplierManageAuditRes 供应商认证审核
type YlSupplierManageAuditRes struct {
}

// ---------------------------------------------------------------------------------------------------------------------
// 易宝支付总行编码列表
// ---------------------------------------------------------------------------------------------------------------------

type YlSupplierYeepayBackListReq struct {
	g.Meta `path:"/supplier/yeepay/bank/list" tags:"商品" method:"get" summary:"易宝支付总行编码列表接口"  auth:"res:YlSellerManager:r"`

	model.PaginationInput
	Sort string `json:"sort"  d:"desc"         v:"in:desc,asc"                       dc:"排序条件" `
	Sidx string `json:"sidx"  d:"created_at"   v:"required|in:created_at"            dc:"排序字段" `

	Search   string `json:"search"      v:"y_string"` // 搜索
	BankCode string `json:"bank_code"   `             // 总行代号
}

type YlSupplierYeepayBackListRes struct {
	Items   interface{} `json:"items"    dc:"分页数据内容"`
	Page    int         `json:"page"`    // 分页号码
	Total   int         `json:"total"`   // 总页数
	Records int         `json:"records"` // 数据总数
	Size    int         `json:"size"`    // 单页数量
}

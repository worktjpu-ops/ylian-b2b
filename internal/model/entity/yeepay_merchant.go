// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// YeepayMerchant is the golang structure for table yeepay_merchant.
type YeepayMerchant struct {
	MerId               int64       `json:"mer_id"               orm:"mer_id"               ` // 自增 id
	StoreId             uint        `json:"store_id"             orm:"store_id"             ` // 店铺 id
	UserId              uint        `json:"user_id"              orm:"user_id"              ` // 操作用户 id
	MerchantNo          string      `json:"merchant_no"          orm:"merchant_no"          ` // 入网生成的易宝内部商户编号
	ApplicationNo       string      `json:"application_no"       orm:"application_no"       ` // 入网申请单编号
	RequestNo           string      `json:"request_no"           orm:"request_no"           ` // 入网请求号
	ApplicationInfo     string      `json:"application_info"     orm:"application_info"     ` // 申请原始信息
	ApplicationStatus   string      `json:"application_status"   orm:"application_status"   ` // 申请状态 REVIEWING:申请审核中 REVIEW_BACK:申请已驳回 AGREEMENT_SIGNING:协议待签署 BUSINESS_OPENING:业务开通中 COMPLETED:申请已完成
	AgreementSignUrl    string      `json:"agreement_sign_url"   orm:"agreement_sign_url"   ` // 当申请状态为“协议待签署”时，回调给商户该协议签署地址
	ProgressDescription string      `json:"progress_description" orm:"progress_description" ` // 当申请状态为“真实性验证中”时，回调给商户入网进度说明。\"REMIT_AUTH\"(待打款验资)
	AuditOpinion        string      `json:"audit_opinion"        orm:"audit_opinion"        ` // “申请已驳回”或者“申请已完成”时，回传的审核意见
	MerchantStatus      string      `json:"merchant_status"      orm:"merchant_status"      ` // 商户状态 ACTIVE：活跃中 FROZEN：已冻结 OPERATION_EXCEPTION：运营异常
	ReasonList          string      `json:"reason_list"          orm:"reason_list"          ` // 运营异常原因 SILENT_MERCHANT：沉默商户 INSPECTION_EXCEPTION：巡检异常 SUPPLEMENTARY_MATERIAL_TIMEOUT：后补材料超时 AGGREEMENT_NOT_RECEIVE：协议未回 OTHER：其他
	NotifyText          string      `json:"notify_text"          orm:"notify_text"          ` // 易宝回调信息
	CreatedAt           *gtime.Time `json:"created_at"           orm:"created_at"           ` //
	UpdatedAt           *gtime.Time `json:"updated_at"           orm:"updated_at"           ` //
}

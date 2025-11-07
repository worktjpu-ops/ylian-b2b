// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// YeepayMerchant is the golang structure of table pay_yeepay_merchant for DAO operations like Where/Data.
type YeepayMerchant struct {
	g.Meta              `orm:"table:pay_yeepay_merchant, do:true"`
	MerId               interface{} // 自增 id
	StoreId             interface{} // 店铺 id
	UserId              interface{} // 操作用户 id
	MerchantNo          interface{} // 入网生成的易宝内部商户编号
	ApplicationNo       interface{} // 入网申请单编号
	RequestNo           interface{} // 入网请求号
	ApplicationInfo     interface{} // 申请原始信息
	ApplicationStatus   interface{} // 申请状态 REVIEWING:申请审核中 REVIEW_BACK:申请已驳回 AGREEMENT_SIGNING:协议待签署 BUSINESS_OPENING:业务开通中 COMPLETED:申请已完成
	AgreementSignUrl    interface{} // 当申请状态为“协议待签署”时，回调给商户该协议签署地址
	ProgressDescription interface{} // 当申请状态为“真实性验证中”时，回调给商户入网进度说明。\"REMIT_AUTH\"(待打款验资)
	AuditOpinion        interface{} // “申请已驳回”或者“申请已完成”时，回传的审核意见
	MerchantStatus      interface{} // 商户状态 ACTIVE：活跃中 FROZEN：已冻结 OPERATION_EXCEPTION：运营异常
	ReasonList          interface{} // 运营异常原因 SILENT_MERCHANT：沉默商户 INSPECTION_EXCEPTION：巡检异常 SUPPLEMENTARY_MATERIAL_TIMEOUT：后补材料超时 AGGREEMENT_NOT_RECEIVE：协议未回 OTHER：其他
	NotifyText          interface{} // 易宝回调信息
	CreatedAt           *gtime.Time //
	UpdatedAt           *gtime.Time //
}

// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// OrderReturnRefund is the golang structure for table order_return_refund.
type OrderReturnRefund struct {
	RefundId            int64       `json:"refund_id"             orm:"refund_id"             ` // 编号
	OrderId             string      `json:"order_id"              orm:"order_id"              ` // 订单编号
	ReturnId            string      `json:"return_id"             orm:"return_id"             ` // 退单号
	StoreId             uint        `json:"store_id"              orm:"store_id"              ` // 店铺编号
	BuyerStoreId        uint        `json:"buyer_store_id"        orm:"buyer_store_id"        ` // 买家是否有店铺
	ReturnRefundAmount  float64     `json:"return_refund_amount"  orm:"return_refund_amount"  ` //
	CtcId               string      `json:"ctc_id"                orm:"ctc_id"                ` //
	Code                string      `json:"code"                  orm:"code"                  ` //
	Message             string      `json:"message"               orm:"message"               ` //
	ParentMerchantNo    string      `json:"parent_merchant_no"    orm:"parent_merchant_no"    ` // 发起方商编
	MerchantNo          string      `json:"merchant_no"           orm:"merchant_no"           ` // 商户编号
	RefundRequestId     string      `json:"refund_request_id"     orm:"refund_request_id"     ` // 商户退款请求号
	UniqueRefundNo      string      `json:"unique_refund_no"      orm:"unique_refund_no"      ` // 易宝退款订单号 商户退款请求对应在易宝的退款单号
	Status              string      `json:"status"                orm:"status"                ` // 退款订单状态 PROCESSING：退款处理中 SUCCESS：退款成功 FAILED：退款失败 CANCEL:退款关闭,商户通知易宝结束该笔退款后返回该状态 SUSPEND:退款中断,如需继续退款,请调用上送卡信息退款进行打款退款;如想结束退款,请调用结束退款来关闭退款订单 说明:调用申请极速退款、上送卡信息退款、结束退款前,请联系易宝提前开通相应的退款服务。
	RefundAmount        string      `json:"refund_amount"         orm:"refund_amount"         ` // 退款申请金额
	RefundRequestDate   string      `json:"refund_request_date"   orm:"refund_request_date"   ` // 退款受理时间
	RefundMerchantFee   string      `json:"refund_merchant_fee"   orm:"refund_merchant_fee"   ` // 退还商户手续费，在退款成功时返回
	RefundAccountDetail string      `json:"refund_account_detail" orm:"refund_account_detail" ` // 退款资金来源信息 debitAmount：扣账金额 accountType：扣账资金来源 扣账资金来源枚举值： FUND_ACCOUNT：资金账户余额 DIVIDE_ACCOUNT：分账账户余额 SETTLE_ACCOUNT：待结算账户余额 示例值：[{"accountType":"FUND_ACCOUNT","debitAmount":6.00}]
	RefundCsFinishDate  string      `json:"refund_cs_finish_date" orm:"refund_cs_finish_date" ` // 扣账时间 格式：yyyy-MM-dd HH:mm:ss
	Notify              string      `json:"notify"                orm:"notify"                ` //
	CtrId               string      `json:"ctr_id"                orm:"ctr_id"                ` //
	CreatedAt           *gtime.Time `json:"created_at"            orm:"created_at"            ` //
	UpdatedAt           *gtime.Time `json:"updated_at"            orm:"updated_at"            ` //
}

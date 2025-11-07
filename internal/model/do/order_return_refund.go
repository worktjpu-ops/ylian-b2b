// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

// OrderReturnRefund is the golang structure of table trade_order_return_refund for DAO operations like Where/Data.
type OrderReturnRefund struct {
	g.Meta              `orm:"table:trade_order_return_refund, do:true"`
	RefundId            interface{} // 编号
	OrderId             interface{} // 订单编号
	ReturnId            interface{} // 退单号
	StoreId             interface{} // 店铺编号
	BuyerStoreId        interface{} // 买家是否有店铺
	ReturnRefundAmount  interface{} //
	CtcId               interface{} //
	Code                interface{} //
	Message             interface{} //
	ParentMerchantNo    interface{} // 发起方商编
	MerchantNo          interface{} // 商户编号
	RefundRequestId     interface{} // 商户退款请求号
	UniqueRefundNo      interface{} // 易宝退款订单号 商户退款请求对应在易宝的退款单号
	Status              interface{} // 退款订单状态 PROCESSING：退款处理中 SUCCESS：退款成功 FAILED：退款失败 CANCEL:退款关闭,商户通知易宝结束该笔退款后返回该状态 SUSPEND:退款中断,如需继续退款,请调用上送卡信息退款进行打款退款;如想结束退款,请调用结束退款来关闭退款订单 说明:调用申请极速退款、上送卡信息退款、结束退款前,请联系易宝提前开通相应的退款服务。
	RefundAmount        interface{} // 退款申请金额
	RefundRequestDate   interface{} // 退款受理时间
	RefundMerchantFee   interface{} // 退还商户手续费，在退款成功时返回
	RefundAccountDetail interface{} // 退款资金来源信息 debitAmount：扣账金额 accountType：扣账资金来源 扣账资金来源枚举值： FUND_ACCOUNT：资金账户余额 DIVIDE_ACCOUNT：分账账户余额 SETTLE_ACCOUNT：待结算账户余额 示例值：[{"accountType":"FUND_ACCOUNT","debitAmount":6.00}]
	RefundCsFinishDate  interface{} // 扣账时间 格式：yyyy-MM-dd HH:mm:ss
	Notify              interface{} //
	CtrId               interface{} //
	CreatedAt           *gtime.Time //
	UpdatedAt           *gtime.Time //
}
type OrderReturnRefundListInput struct {
	ml.BaseList
	Where OrderReturnRefund // 查询条件
}

type OrderReturnRefundListOutput struct {
	Items   []*entity.OrderReturnRefund // 列表
	Page    int                         // 分页号码
	Total   int                         // 总页数
	Records int                         // 数据总数
	Size    int                         // 单页数量
}

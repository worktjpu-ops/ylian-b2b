package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// OrderData is the golang structure for table order_data.
type OrderData struct {
	OrderId                  string      `json:"order_id"                    `           // 订单编号
	OrderDesc                string      `json:"order_desc"                  `           // 订单描述
	OrderMessage             string      `json:"order_message"               `           // 买家订单留言
	OrderItemAmount          float64     `json:"order_item_amount"           `           // 商品总价格/商品金额, 不包含运费
	OrderDiscountAmount      float64     `json:"order_discount_amount"       `           // 折扣价格/优惠总金额
	OrderAdjustFee           float64     `json:"order_adjust_fee"            `           // 手工调整费用店铺优惠
	OrderPointsFee           float64     `json:"order_points_fee"            `           // 积分抵扣费用
	OrderShippingFeeAmount   float64     `json:"order_shipping_fee_amount"   `           // 运费价格/运费金额
	OrderShippingFee         float64     `json:"order_shipping_fee"          `           // 实际运费金额-卖家可修改
	VoucherId                uint        `json:"voucher_id"                  `           // 代金券id/优惠券/返现:发放选择使用
	VoucherNumber            string      `json:"voucher_number"              `           // 代金券编码
	VoucherPrice             float64     `json:"voucher_price"               `           // 代金券面额
	RedpacketId              uint        `json:"redpacket_id"                `           // 红包id-平台代金券
	RedpacketNumber          string      `json:"redpacket_number"            `           // 红包编码
	RedpacketPrice           float64     `json:"redpacket_price"             `           // 红包面额
	OrderRedpacketPrice      float64     `json:"order_redpacket_price"       `           // 红包抵扣订单金额
	OrderResourceExt1        float64     `json:"order_resource_ext_1"        `           // 第二需要支付资源例如积分
	OrderResourceExt2        float64     `json:"order_resource_ext_2"        `           // 众宝
	OrderResourceExt3        float64     `json:"order_resource_ext_3"        `           // 金宝
	TradePaymentMoney        float64     `json:"trade_payment_money"         `           // 余额支付
	TradePaymentRechargeCard float64     `json:"trade_payment_recharge_card" `           // 充值卡支付
	TradePaymentCredit       float64     `json:"trade_payment_credit"        `           // 信用支付
	OrderRefundStatus        uint        `json:"order_refund_status"         `           // 退款状态:0-是无退款;1-是部分退款;2-是全部退款
	OrderRefundAmount        float64     `json:"order_refund_amount"         `           // 退款金额:申请额度
	OrderRefundAgreeAmount   float64     `json:"order_refund_agree_amount"   `           // 退款金额:同意额度
	OrderRefundAgreeCash     float64     `json:"order_refund_agree_cash"     `           // 已同意退的现金
	OrderRefundAgreePoints   float64     `json:"order_refund_agree_points"   `           // 已退的积分额度
	OrderReturnStatus        uint        `json:"order_return_status"         `           // 退货状态(ENUM):0-是无退货;1-是部分退货;2-是全部退货
	OrderReturnNum           float64     `json:"order_return_num"            `           // 退货数量
	OrderReturnIds           string      `json:"order_return_ids"            `           // 退货单编号s(DOT):冗余
	OrderCommissionFee       float64     `json:"order_commission_fee"        `           // 平台交易佣金
	OrderCommissionFeeRefund float64     `json:"order_commission_fee_refund" `           // 交易佣金-退款
	OrderPointsAdd           float64     `json:"order_points_add"            `           // 订单赠送积分
	OrderCancelIdentity      uint        `json:"order_cancel_identity"       `           // 订单取消者身份(ENUM):1-买家; 2-卖家; 3-系统
	OrderCancelReason        string      `json:"order_cancel_reason"         `           // 订单取消原因
	OrderCancelTime          *gtime.Time `json:"order_cancel_time"           `           // 订单取消时间
	OrderBpAdd               uint        `json:"order_bp_add"                `           // 赠送资源2
	OrderRebate              float64     `json:"order_rebate"                `           // 订单返利
	BuyerMobile              string      `json:"buyer_mobile"                `           // 手机号码
	BuyerContacter           string      `json:"buyer_contacter"             `           // 联系人
	Version                  uint        `json:"version"                     `           // 版本
	PayDiscountRatio         uint        `json:"pay_discount_ratio"             `        // 支付优惠折扣比例，XX折，95%即为95. （1-100）0-255
	PlatformCommissionRatio  float64     `json:"platform_commission_ratio"             ` // 颖链平台手续费比例
	EpayCommissionRatio      float64     `json:"epay_commission_ratio"             `     // 四方支付平台手续费比例（比如易宝）
	TradeAmount              float64     `json:"trade_amount"             `              // 供应商实收额 = 总金额 - 平台佣金
	RepayAmount              float64     `json:"repay_amount"             `              // 应还金额 = 总金额 - 已退款
	CreatedAt                *gtime.Time `json:"created_at"    orm:"created_at"    `     // 创建时间
	UpdatedAt                *gtime.Time `json:"updated_at"    orm:"updated_at"    `     // 跟新时间
}

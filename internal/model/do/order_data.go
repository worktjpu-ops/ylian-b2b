package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

// OrderData is the golang structure of table trade_order_data for DAO operations like Where/Data.
type OrderData struct {
	g.Meta                   `orm:"table:trade_order_data, do:true"`
	OrderId                  interface{} // 订单编号
	OrderDesc                interface{} // 订单描述
	OrderMessage             interface{} // 买家订单留言
	OrderItemAmount          interface{} // 商品总价格/商品金额, 不包含运费
	OrderDiscountAmount      interface{} // 折扣价格/优惠总金额
	OrderAdjustFee           interface{} // 手工调整费用店铺优惠
	OrderPointsFee           interface{} // 积分抵扣费用
	OrderShippingFeeAmount   interface{} // 运费价格/运费金额
	OrderShippingFee         interface{} // 实际运费金额-卖家可修改
	VoucherId                interface{} // 代金券id/优惠券/返现:发放选择使用
	VoucherNumber            interface{} // 代金券编码
	VoucherPrice             interface{} // 代金券面额
	RedpacketId              interface{} // 红包id-平台代金券
	RedpacketNumber          interface{} // 红包编码
	RedpacketPrice           interface{} // 红包面额
	OrderRedpacketPrice      interface{} // 红包抵扣订单金额
	OrderResourceExt1        interface{} // 第二需要支付资源例如积分
	OrderResourceExt2        interface{} // 众宝
	OrderResourceExt3        interface{} // 金宝
	TradePaymentMoney        interface{} // 余额支付
	TradePaymentRechargeCard interface{} // 充值卡支付
	TradePaymentCredit       interface{} // 信用支付
	OrderRefundStatus        interface{} // 退款状态:0-是无退款;1-是部分退款;2-是全部退款
	OrderRefundAmount        interface{} // 退款金额:申请额度
	OrderRefundAgreeAmount   interface{} // 退款金额:同意额度
	OrderRefundAgreeCash     interface{} // 已同意退的现金
	OrderRefundAgreePoints   interface{} // 已退的积分额度
	OrderReturnStatus        interface{} // 退货状态(ENUM):0-是无退货;1-是部分退货;2-是全部退货
	OrderReturnNum           interface{} // 退货数量
	OrderReturnIds           interface{} // 退货单编号s(DOT):冗余
	OrderCommissionFee       interface{} // 平台交易佣金
	OrderCommissionFeeRefund interface{} // 交易佣金-退款
	OrderPointsAdd           interface{} // 订单赠送积分
	OrderCancelIdentity      interface{} // 订单取消者身份(ENUM):1-买家; 2-卖家; 3-系统
	OrderCancelReason        interface{} // 订单取消原因
	OrderCancelTime          *gtime.Time // 订单取消时间
	OrderBpAdd               interface{} // 赠送资源2
	OrderRebate              interface{} // 订单返利
	BuyerMobile              interface{} // 手机号码
	BuyerContacter           interface{} // 联系人
	Version                  interface{} // 版本
	PayDiscountRatio         interface{} // 支付优惠折扣比例，XX折，95%即为95. （1-100）0-255
	PlatformCommissionRatio  interface{} // 颖链平台手续费比例
	EpayCommissionRatio      interface{} // 四方支付平台手续费比例（比如易宝）
	TradeAmount              interface{} // 供应商实收额 = 总金额 - 平台佣金
	RepayAmount              interface{} // 应还金额 = 总金额 - 已退款
	CreatedAt                *gtime.Time // 创建时间
	UpdatedAt                *gtime.Time // 跟新时间
}

type OrderDataListInput struct {
	ml.BaseList
	Where OrderData // 查询条件
}

type OrderDataListOutput struct {
	Items   []*entity.OrderData // 列表
	Page    int                 // 分页号码
	Total   int                 // 总页数
	Records int                 // 数据总数
	Size    int                 // 单页数量
}

type OrderDataListKeyOutput struct {
	Items   []interface{} // 列表
	Page    int           // 分页号码
	Total   int           // 总页数
	Records int           // 数据总数
	Size    int           // 单页数量
}

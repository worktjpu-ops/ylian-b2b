package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// ConsumeTrade is the golang structure of table pay_consume_trade for DAO operations like Where/Data.
type ConsumeTrade struct {
	g.Meta                   `orm:"table:pay_consume_trade, do:true"`
	ConsumeTradeId           interface{} // 交易订单编号
	TradeTitle               interface{} // 标题
	OrderId                  interface{} // 商户订单编号
	BuyerId                  interface{} // 买家编号
	BuyerStoreId             interface{} // 买家是否有店铺
	StoreId                  interface{} // 店铺编号
	SubsiteId                interface{} // 所属分站:0-总站
	SellerId                 interface{} // 卖家编号
	ChainId                  interface{} // 门店编号
	TradeIsPaid              interface{} // 支付状态
	TradeTypeId              interface{} // 交易类型(ENUM):1201-购物; 1202-转账; 1203-充值; 1204-提现; 1205-销售; 1206-佣金;
	PaymentChannelId         interface{} // 支付渠道
	TradeModeId              interface{} // 交易模式(ENUM):1-担保交易;  2-直接交易
	RechargeLevelId          interface{} // 充值编号
	CurrencyId               interface{} // 货币编号
	CurrencySymbolLeft       interface{} // 左符号
	OrderPaymentAmount       interface{} // 总付款额度: trade_payment_amount + trade_payment_money + trade_payment_recharge_card + trade_payment_points
	OrderCommissionFee       interface{} // 平台交易佣金
	TradePaymentAmount       interface{} // 实付金额:在线支付金额,此为订单默认需要支付额度。
	TradePaymentMoney        interface{} // 余额支付
	TradePaymentRechargeCard interface{} // 充值卡余额支付
	TradePaymentPoints       interface{} // 积分支付
	TradePaymentSp           interface{} // 众宝支付
	TradePaymentCredit       interface{} // 信用支付
	TradePaymentRedpack      interface{} // 红包支付
	TradeDiscount            interface{} // 折扣优惠
	TradeAmount              interface{} // 总额虚拟:trade_order_amount + trade_discount
	TradeDesc                interface{} // 描述
	TradeRemark              interface{} // 备注
	TradeCreateTime          interface{} // 创建时间
	TradePaidTime            interface{} // 付款时间
	TradeDelete              interface{} // 是否删除
	Version                  interface{} // 版本
	PaymentTime              *gtime.Time // 支付时间
	CreatedAt                *gtime.Time // 创建时间
	UpdatedAt                *gtime.Time // 更新时间
}

type ConsumeTradeListKeyOutput struct {
	Items   []interface{} // 列表
	Page    int           // 分页号码
	Total   int           // 总页数
	Records int           // 数据总数
	Size    int           // 单页数量
}

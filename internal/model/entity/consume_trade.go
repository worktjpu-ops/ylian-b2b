package entity

import "github.com/gogf/gf/v2/os/gtime"

// ConsumeTrade is the golang structure for table consume_trade.
type ConsumeTrade struct {
	ConsumeTradeId           uint        `json:"consume_trade_id"            `                                   // 交易订单编号
	TradeTitle               string      `json:"trade_title"                 `                                   // 标题
	OrderId                  string      `json:"order_id"                    `                                   // 商户订单编号
	BuyerId                  uint        `json:"buyer_id"                    `                                   // 买家编号
	BuyerStoreId             uint        `json:"buyer_store_id"              `                                   // 买家是否有店铺
	StoreId                  uint        `json:"store_id"                    `                                   // 店铺编号
	SubsiteId                uint        `json:"subsite_id"                  `                                   // 所属分站:0-总站
	SellerId                 uint        `json:"seller_id"                   `                                   // 卖家编号
	ChainId                  uint        `json:"chain_id"                    `                                   // 门店编号
	TradeIsPaid              uint        `json:"trade_is_paid"               `                                   // 支付状态
	TradeTypeId              uint        `json:"trade_type_id"               `                                   // 交易类型(ENUM):1201-购物; 1202-转账; 1203-充值; 1204-提现; 1205-销售; 1206-佣金;
	PaymentChannelId         uint        `json:"payment_channel_id"          `                                   // 支付渠道
	TradeModeId              uint        `json:"trade_mode_id"               `                                   // 交易模式(ENUM):1-担保交易;  2-直接交易
	RechargeLevelId          uint        `json:"recharge_level_id"           `                                   // 充值编号
	CurrencyId               uint        `json:"currency_id"                 `                                   // 货币编号
	CurrencySymbolLeft       string      `json:"currency_symbol_left"        `                                   // 左符号
	OrderPaymentAmount       float64     `json:"order_payment_amount"        `                                   // 总付款额度: trade_payment_amount + trade_payment_money + trade_payment_recharge_card + trade_payment_points
	OrderCommissionFee       float64     `json:"order_commission_fee"        `                                   // 平台交易佣金
	TradePaymentAmount       float64     `json:"trade_payment_amount"        `                                   // 实付金额:在线支付金额,此为订单默认需要支付额度。
	TradePaymentMoney        float64     `json:"trade_payment_money"         `                                   // 余额支付
	TradePaymentRechargeCard float64     `json:"trade_payment_recharge_card" `                                   // 充值卡余额支付
	TradePaymentPoints       float64     `json:"trade_payment_points"        `                                   // 积分支付
	TradePaymentSp           float64     `json:"trade_payment_sp"            `                                   // 众宝支付
	TradePaymentCredit       float64     `json:"trade_payment_credit"        `                                   // 信用支付
	TradePaymentRedpack      float64     `json:"trade_payment_redpack"       `                                   // 红包支付
	TradeDiscount            float64     `json:"trade_discount"              `                                   // 折扣优惠
	TradeAmount              float64     `json:"trade_amount"                `                                   // 总额虚拟:trade_order_amount + trade_discount
	TradeDesc                string      `json:"trade_desc"                  `                                   // 描述
	TradeRemark              string      `json:"trade_remark"                `                                   // 备注
	TradeCreateTime          uint64      `json:"trade_create_time"           `                                   // 创建时间
	TradePaidTime            int64       `json:"trade_paid_time"             `                                   // 付款时间
	TradeDelete              uint        `json:"trade_delete"                `                                   // 是否删除
	Version                  uint        `json:"version"                     `                                   // 版本
	PaymentTime              *gtime.Time `json:"payment_time"                orm:"payment_time"                ` // 支付时间
	CreatedAt                *gtime.Time `json:"created_at"                  orm:"created_at"                  ` // 创建时间
	UpdatedAt                *gtime.Time `json:"updated_at"                  orm:"updated_at"                  ` // 更新时间
}

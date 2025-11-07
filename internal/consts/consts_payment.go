package consts

import "yinglianai.com/internal/model"

// 支付渠道
const (
	PAYMENT_MET_MONEY         uint = 1 //余额支付
	PAYMENT_MET_RECHARGE_CARD uint = 2 //充值卡支付
	PAYMENT_MET_POINTS        uint = 3 //积分支付
	PAYMENT_MET_CREDIT        uint = 4 //赊账支付
	PAYMENT_MET_REDPACK       uint = 5 //红包支付
	PAYMENT_MET_OFFLINE       uint = 6 //线下支付
	PAYMENT_MET_SP            uint = 7 //众宝支付

)

// 支付渠道
const (
	PAYMENT_CHANNEL_MONEY         uint = 1406 //余额支付
	PAYMENT_CHANNEL_WECHAT        uint = 1403 //微信支付
	PAYMENT_CHANNEL_ALIPAY        uint = 1401 //支付宝支付
	PAYMENT_CHANNEL_BANK_TRANSFER uint = 1418 //银行 app 支付
	PAYMENT_CHANNEL_OFFLINE       uint = 1425 //线下支付
	PAYMENT_CHANNEL_DELIVER       uint = 1422 //货到付款
	PAYMENT_CHANNEL_CREDIT        uint = 1404 //赊账支付
	PAYMENT_CHANNEL_POINTS        uint = 1413 //积分支付
	PAYMENT_CHANNEL_CASH          uint = 1420 //现金支付
)

// payment_type_id  支付方式(ENUM):1301-货到付款; 1302-在线支付; 1303-白条支付; 1304-现金支付; 1305-线下支付;
const (
	PAYMENT_TYPE_DELIVER uint = 1301 //货到付款
	PAYMENT_TYPE_ONLINE  uint = 1302 //现款支付
	PAYMENT_TYPE_CREDIT  uint = 1303 //赊账支付
	PAYMENT_TYPE_OFFLINE uint = 1305 //线下支付
)

var PaymentTypeIdMap = map[uint]string{
	PAYMENT_TYPE_DELIVER: "货到付款",
	PAYMENT_TYPE_ONLINE:  "现款支付",
	PAYMENT_TYPE_CREDIT:  "赊账支付",
	PAYMENT_TYPE_OFFLINE: "线下支付",
}

// TradeTypeId   交易类型(ENUM):1201-购物; 1202-转账; 1203-充值; 1204-提现; 1205-销售; 1206-佣金;
const (
	TRADE_TYPE_SHOPPING            uint = 1201 //购物
	TRADE_TYPE_TRANSFER            uint = 1202 //转账
	TRADE_TYPE_DEPOSIT             uint = 1203 //充值
	TRADE_TYPE_WITHDRAW            uint = 1204 //提现
	TRADE_TYPE_SALES               uint = 1205 //销售
	TRADE_TYPE_COMMISSION          uint = 1206 //佣金
	TRADE_TYPE_REFUND_PAY          uint = 1207 //退货付款
	TRADE_TYPE_REFUND_GATHERING    uint = 1208 //退货收款
	TRADE_TYPE_TRANSFER_GATHERING  uint = 1209 //转账收款
	TRADE_TYPE_COMMISSION_TRANSFER uint = 1210 //佣金付款
	TRADE_TYPE_BONUS               uint = 1211 //分红
	TRADE_TYPE_BUY_SP              uint = 1212 //购买SP
	TRADE_TYPE_SALE_SP             uint = 1213 //销售SP
	TRADE_TYPE_FAVORABLE           uint = 1214 //线下买单
	TRADE_TYPE_OTHER               uint = 1215 //线下买单
	TRADE_TYPE_BUY_SELLER          uint = 1216 //升级为商家
	TRADE_TYPE_SALE_SELLER         uint = 1217 //销售升级为商家
	TRADE_TYPE_WITHDRAW_CANCEL     uint = 1218 //提现驳回
	TRADE_TYPE_RETURN_GROUPBOOKING uint = 1219 //拼团失败退款
	TRADE_TYPE_TRANSFER_COMMISSION uint = 1220 //转单分佣
	TRADE_TYPE_PAOTUI_FEE          uint = 1221 //跑腿运费
	TRADE_TYPE_REBATE              uint = 1222 //购物返利
	TRADE_TYPE_REPAYMENT           uint = 1223 //还款
	TradeTypeSettlement            uint = 1224 // 资金结算
	TradeTypeRepaymentPay          uint = 1225 // 赊账还款支付
	TradeTypeWithdrawFail          uint = 1226 // 提现失败回退
	TradeTypePurchase              uint = 1227 // 采购付款
	TradeTypePurchaseRefund        uint = 1228 // 采购退款
)

// 资金账号
const (
	STATEMENT_ACCOUNT_TYPE_ALL      uint = 0 //全部资金 账号
	STATEMENT_ACCOUNT_TYPE_BALANCE  uint = 1 //店铺余额 账号
	STATEMENT_ACCOUNT_TYPE_MONEY    uint = 2 //现金账户 账号
	STATEMENT_ACCOUNT_TYPE_SECURITY uint = 3 //保证金   账号
)

// 入账类型
const (
	STATEMENT_ACCOUNT_RECORD_INCOME            uint = 1000 //入账：收入，总类型
	STATEMENT_ACCOUNT_RECORD_INCOME_ORDER      uint = 1001 //入账：订单实际收入
	STATEMENT_ACCOUNT_RECORD_EXPANSE           uint = 2000 //入账：支出，总类型
	STATEMENT_ACCOUNT_RECORD_EXPANSE_ORDER_FEE uint = 2001 //入账：支出，订单手续费
)

// 结算方式
const (
	SETTLEMENT_TYPE_PAY_FIRST          string = "PayFirst"         //先款后货：订单未付款会限制订单审核，出库后自动核销冲减
	SETTLEMENT_TYPE_PAY_AFTER_DELIVERY string = "PayAfterDelivery" //货到付款：下单后可先出库，若出库后未即时结清则视为逾期
	SETTLEMENT_TYPE_MONTH_PAY          string = "MonthPay"         //月结：代表每月产生的应收款定期结算。账单周期一般为一个月。结算周期可能超过一个月，如45天、60天等，系统会在对账日之后到结算日之前的时间内提醒
	SETTLEMENT_TYPE_REGULAR_PAY        string = "RegularPay"       //定期结算：同月结的区别是月内多个对账日。对账日若选择30或31日，则默认代表月末最后一天
	SETTLEMENT_TYPE_ROLLING_PAY        string = "RollingPay"       //滚动结算：应收产生后N天必须付款。没有专门的对账流程，默认签收即确定应收款
	SETTLEMENT_TYPE_NON_FIXED_TERM_PAY string = "NonFixedTermPay"  //不固定期限：不限定账期，不计算到期应收款
)

const (
	SettlementAccountTypeWechat  = 1001 // 微信
	SettlementAccountTypeAlipay  = 1002 // 支付宝
	SettlementAccountTypeCash    = 1003 // 现金
	SettlementAccountTypeBank    = 1004 // 银行
	SettlementAccountTypeYopPay  = 1005 // 易宝
	SettlementAccountTypeBalance = 1006 // 余额
)

// YlPayChannel  支付渠道
// 余额支付手续费 + 颖链的手续费 0.0023
// 银行转账支付手续费 + 颖链的手续费 0.0023
// 支付宝 H5 手续费 + 颖链的手续费 0.0023
// 微信 H5 手续费 + 颖链的手续费 0.0023
// 微信 B2B 手续费 + 颖链的手续费 0.0025
// 微信 B2C 手续费 + 颖链的手续费 0.006
const (
	YlPayChannelBalance   model.YlPayChannelEnum = "balance_pay_fee"   // 余额支付
	YlPayChannelBank      model.YlPayChannelEnum = "bank_pay_fee"      // 银行转账
	YlPayChannelAlipay    model.YlPayChannelEnum = "alipay_h5_pay_fee" // 支付宝 H5
	YlPayChannelWechat    model.YlPayChannelEnum = "wx_h5_pay_fee"     // 微信 H5
	YlPayChannelWechatB2B model.YlPayChannelEnum = "wx_b2b_pay_fee"    // 微信 B2B
	YlPayChannelWechatB2C model.YlPayChannelEnum = "wx_b2c_pay_fee"    // 微信 B2C
)

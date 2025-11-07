package pay

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model"
)

type PaymentVo struct {
	OrderId  []string `json:"order_id" v:"required#请输入订单编号"  dc:"订单编号"` //订单编号
	Password string   `json:"password"                                ` // 支付密码
}

type PaymentReq struct {
	g.Meta `path:"/pay/consumeDeposit/moneyPay" tags:"支付" method:"post" summary:"余额支付" auth:"res:BuyerOrderPay:c"`
	PaymentVo
}

type MoneyPayRes struct {
	OrderId    string `json:"order_id"`                  // 订单编号(DOT)
	StatusCode int    `json:"status_code" default:"200"` // 状态码
	Paid       bool   `json:"paid" default:"false"`      // 订单已支付完成
	Code       int    `json:"code" default:"0"`          // 101：需要支付密码
}

// CreditPayReq 赊账支付
type CreditPayReq struct {
	g.Meta `path:"/pay/consumeDeposit/creditPay" tags:"支付" method:"post" summary:"赊账支付" auth:"res:BuyerOrderPay:c"`
	PaymentVo
}

type CreditPayRes struct {
	OrderId string `json:"order_id"`             // 订单编号(DOT)
	Paid    bool   `json:"paid" default:"false"` // 订单已支付完成
	Code    int    `json:"code" default:"0"`     // 101：需要支付密码
}

// DeliveryPayReq 货到付款支付
type DeliveryPayReq struct {
	g.Meta `path:"/pay/consumeDeposit/deliveryPay" tags:"支付" method:"post" summary:"货到付款支付" auth:"res:BuyerOrderPay:c"`
	PaymentVo
}

type DeliveryPayRes struct {
	OrderId string `json:"order_id"`             // 订单编号(DOT)
	Paid    bool   `json:"paid" default:"false"` // 订单已支付完成
	Code    int    `json:"code" default:"0"`     // 101：需要支付密码
}

// OffLinePayReq 线下支付
type OffLinePayReq struct {
	g.Meta `path:"/pay/consumeDeposit/offLinePay" tags:"支付" method:"post" summary:"线下支付" auth:"res:BuyerOrderPay:c"`
	PaymentVo
}

type OffLinePayRes struct {
	OrderId string `json:"order_id"`             // 订单编号(DOT)
	Paid    bool   `json:"paid" default:"false"` // 订单已支付完成
	Code    int    `json:"code" default:"0"`     // 101：需要支付密码
}

// BankTransferPayReq 银行转账支付
type BankTransferPayReq struct {
	g.Meta `path:"/pay/consumeDeposit/bankTransferPay" tags:"支付" method:"post" summary:"银行转账支付" auth:"res:BuyerOrderPay:c"`
	PaymentVo
}

type BankTransferPayRes model.BankTransferPayOutput

type PaymentRes MoneyPayRes

type WechatAppletPayReq struct {
	g.Meta `path:"/pay/consumeDeposit/wechatAppletPay" tags:"支付" method:"post" summary:"微信小程序支付接口" auth:"res:BuyerOrderPay:c"`

	PaymentVo
	WxCode      string `json:"wx_code"`
	IsWechatPay bool   `json:"is_wechat_pay" d:"false"`
}

type WechatAppletPayRes struct {
	TimeStamp string `json:"time_stamp,omitempty"`
	Package   string `json:"package,omitempty"`
	PaySign   string `json:"pay_sign,omitempty"`
	AppId     string `json:"app_id,omitempty"`
	SignType  string `json:"sign_type,omitempty"`
	NonceStr  string `json:"nonce_str,omitempty"`

	// b2b 支付特殊
	SignData  string `c:"signData" json:"sign_data,omitempty"`
	Mode      string `json:"mode,omitempty"`
	Signature string `json:"signature,omitempty"`
	PaySig    string `c:"paySig" json:"pay_sig,omitempty"`
}

type WechatAppletSoloPayReq struct {
	g.Meta `path:"/pay/consumeDeposit/wechatAppletSoloPay" tags:"支付" method:"post" summary:"微信小程序免登录支付接口" auth:"unauthorized"`

	WechatAppletPayReq
}

type WechatAppletSoloPayRes = WechatAppletPayRes

type WechatJSAPIPayReq struct {
	g.Meta `path:"/pay/consumeDeposit/wechatJSAPIPay" tags:"支付" method:"post" summary:"微信WechatJSAPI支付接口" auth:"res:BuyerOrderPay:c"`

	PaymentVo
}

type WechatJSAPIPayRes struct {
	MoneyPayRes
	Data string `json:"data"` //微信V3支付结果
}

type WechatAppPayReq struct {
	g.Meta `path:"/pay/consumeDeposit/wechatAppPay" tags:"支付" method:"post" summary:"微信APP支付接口" auth:"res:BuyerOrderPay:c"`

	PaymentVo
}

type WechatAppPayRes struct {
	MoneyPayRes
	Data string `json:"data"` //微信V3支付结果
}

type WechatH5PayReq struct {
	g.Meta `path:"/pay/consumeDeposit/wechatH5Pay" tags:"支付" method:"post" summary:"微信H5支付接口" auth:"res:BuyerOrderPay:c"`

	PaymentVo
	WechatEnv string `json:"env_version,omitempty" d:"release" v:"in:release,trial,develop"`
}

// WechatH5PayRes 微信 h5 支付
type WechatH5PayRes struct {
	MwebUrl string `json:"mweb_url"` //支付跳转链接
}

// AlipayH5PayReq 支付宝
type AlipayH5PayReq struct {
	g.Meta `path:"/pay/consumeDeposit/alipayH5Pay" tags:"支付" method:"post" summary:"支付宝H5支付接口" auth:"res:BuyerOrderPay:c"`

	PaymentVo
}

type AlipayH5PayRes struct {
	MwebUrl string `json:"mweb_url"` //支付跳转链接

}

// AccountsPayableReq 创建还款订单
type AccountsPayableReq struct {
	g.Meta `path:"/pay/consumeDeposit/accountsPayable" tags:"支付" method:"post" summary:"创建还款订单" auth:"res:BuyerOrderPay:c"`

	OrderId []string `json:"order_id" v:"required#请输入订单编号"  dc:"订单编号"` //订单编号
}

type AccountsPayableRes struct {
	OrderId string `json:"order_id"` // 还款 订单 id
}

// BuyerGetPriceReq 获取订单价格
type BuyerGetPriceReq struct {
	g.Meta `path:"/pay/price/getPrice" tags:"支付" method:"get" summary:"获取订单价格" auth:"res:BuyerOrderPay:r"`

	OrderId            []string `json:"order_id" v:"required#请输入订单编号"  dc:"订单编号"`                                      //订单编号
	PaymentChannelId   uint     `json:"payment_channel_id" v:"required|in:1403,1401,1406,1404,1418,1422,1425#请选择支付渠道"` // 支付渠道，货到付款选1422线下支付渠道
	DepositPaymentType uint     `json:"deposit_payment_type" v:"required|in:1301,1302,1303,1305#请选择支付类型" d:"1302"`     // 支付方式(ENUM):1301-货到付款; 1302-在线支付; 1303-白条支付; 1304-现金支付; 1305-线下支付;
}

type BuyerGetPriceRes struct {
	OrderAmount    float64                        `json:"order_amount"`    // 订单金额
	Amount         float64                        `json:"amount"`          // 支付金额
	DiscountAmount float64                        `json:"discount_amount"` // 支付优惠
	DiscountRules  []*model.PaymentDiscountRuleVo `json:"discount_rules"`  // 优惠规则
}

// GetPayResultReq 获取订单价格
type GetPayResultReq struct {
	g.Meta `path:"/pay/result" tags:"支付" method:"get" summary:"获取订单支付结果" auth:"res:BuyerOrderPay:r"`

	OrderId []string `json:"order_id" v:"required#请输入订单编号"  dc:"订单编号"` //订单编号
}

type GetPayResultRes struct {
	Paid bool `json:"paid" default:"false"` // 订单已支付完成
}

package pay

import (
	"github.com/gogf/gf/v2/frame/g"
)

type WechatMiniProgramNotifyReq struct {
	g.Meta  `path:"/wechat/mini_program/message/{app_id}" tags:"通知回调" method:"get,post" summary:"小程序通知回调" auth:"unauthorized"`
	AppID   string `json:"app_id,omitempty" v:"required"`
	EchoStr string `json:"echostr"`
}

type WechatMiniProgramNotifyRes struct {
}

type PaymentWechatNotifyReq struct {
	g.Meta `path:"/pay/wechat/notify/callback" tags:"通知回调" method:"post" summary:"微信支付回调接口" auth:"unauthorized"`
}

type PaymentWechatNotifyRes struct {
}

// start fo aliay
type PaymentAlipayNotifyReq struct {
	g.Meta `path:"/front/pay/callback/alipayNotify" tags:"通知回调" method:"post" summary:"支付宝支付回调接口" auth:"unauthorized"`
}

type PaymentAlipayNotifyRes struct {
}

type PaymentAlipayReturnReq struct {
	g.Meta `path:"/front/pay/callback/returnUrl" tags:"通知回调" method:"post" summary:"支付宝支付返回接口" auth:"unauthorized"`

	OutTradeNo string `json:"out_trade_no"` // 交易编号
}

type PaymentAlipayReturnRes struct {
}

type PaymentYopPayload struct {
	CustomerIdentification string `json:"customerIdentification" v:"required#参数错误"` // 商户 id
	Response               string `json:"response" v:"required#参数错误"`               // 加密内容
}

// PaymentYopNotifyReq 易宝回调
type PaymentYopNotifyReq struct {
	g.Meta `path:"/pay/yop_notify/callback" tags:"通知回调" method:"post" summary:"易宝聚支付结果通知" mime:"application/x-www-form-urlencoded" auth:"unauthorized"`
	PaymentYopPayload
}

type PaymentYopNotifyRes struct {
	g.Meta `mime:"text/plain"`
}

// PaymentYopRegisterNotifyReq 易宝注册商户回调
type PaymentYopRegisterNotifyReq struct {
	g.Meta `path:"/pay/yop_notify/callback/register" tags:"通知回调" method:"post" summary:"易宝聚注册结果通知" mime:"application/x-www-form-urlencoded" auth:"unauthorized"`
	PaymentYopPayload
}

type PaymentYopRegisterNotifyRes PaymentYopNotifyRes

// PaymentYopClearingNotifyReq 易宝清算通知
type PaymentYopClearingNotifyReq struct {
	g.Meta `path:"/pay/yop_notify/callback/clearing" tags:"通知回调" method:"post" summary:"易宝支付清算通知" mime:"application/x-www-form-urlencoded" auth:"unauthorized"`
	PaymentYopPayload
}

type PaymentYopClearingNotifyRes PaymentYopNotifyRes

// PaymentYopRefundNotifyReq 易宝退款通知
type PaymentYopRefundNotifyReq struct {
	g.Meta `path:"/pay/yop_notify/callback/refund" tags:"通知回调" method:"post" summary:"易宝退款通知" mime:"application/x-www-form-urlencoded" auth:"unauthorized"`
	PaymentYopPayload
}

type PaymentYopRefundNotifyRes PaymentYopNotifyRes

// PaymentYopBalanceRefundNotifyReq 易宝提现退款通知
type PaymentYopBalanceRefundNotifyReq struct {
	g.Meta `path:"/pay/yop_notify/callback/balance/refund" tags:"通知回调" method:"post" summary:"易宝提现通知" mime:"application/x-www-form-urlencoded" auth:"unauthorized"`
	PaymentYopPayload
}

type PaymentYopBalanceRefundNotifyRes PaymentYopNotifyRes

// PaymentYopAccountPayOrderNotifyReq 易宝付款通知
type PaymentYopAccountPayOrderNotifyReq struct {
	g.Meta `path:"/pay/yop_notify/callback/account/pay/order" tags:"通知回调" method:"post" summary:"易宝付款到银行卡通知" mime:"application/x-www-form-urlencoded" auth:"unauthorized"`
	PaymentYopPayload
}

type PaymentYopAccountPayOrderNotifyRes PaymentYopNotifyRes

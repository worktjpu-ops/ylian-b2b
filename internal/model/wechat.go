package model

import "time"

type WechatLoginOutput struct {
	OpenID     string `json:"openid"`
	SessionKey string `json:"session_key"`
	UnionID    string `json:"unionid"`
}

type WechatGetNumberOutput struct {
	PhoneNumber     string `json:"phone_number,omitempty"`
	PurePhoneNumber string `json:"pure_phone_number,omitempty"`
	CountryCode     string `json:"country_code,omitempty"`
}

type WechatB2bPayInput struct {
	TradeNo        string
	Title          string
	OrderAmount    float64
	Amount         float64
	DiscountAmount float64
	SessionKey     string
	IsSandBox      bool
}

type WechatB2bPayOutput struct {
	SignData  string `json:"sign_data"`
	Mode      string `json:"mode"`
	Signature string `json:"signature"`
	PaySig    string `json:"pay_sig"`
}

type WechatB2bPayNotifyAmount struct {
	OrderAmount int64  `json:"order_amount"` // 订单总金额，单位为分
	PayerAmount int64  `json:"payer_amount"` // 用户支付金额，单位为分
	Currency    string `json:"currency"`     // 货币类型，仅支持人民币"CNY"
}

type WechatB2bPayNotifyInput struct {
	AppID              string                    `json:"appid"`                          // 小程序ID，必填
	MchID              string                    `json:"mchid"`                          // 微信商户号，必填
	OutTradeNo         string                    `json:"out_trade_no"`                   // 商户订单号，必填
	OrderID            string                    `json:"order_id"`                       // B2b支付订单号，必填
	PayStatus          string                    `json:"pay_status"`                     // 订单状态，必填
	PayTime            string                    `json:"pay_time,omitempty"`             // 支付完成时间，否
	Attach             string                    `json:"attach"`                         // 附加数据，否
	PayerOpenID        string                    `json:"payer_openid"`                   // 支付者，必填
	Amount             *WechatB2bPayNotifyAmount `json:"amount,omitempty"`               // 订单金额，否
	WxPayTransactionID string                    `json:"wxpay_transaction_id,omitempty"` // 微信支付订单号，否
	Env                int                       `json:"env"`                            // 订单环境，必填
	Content            []byte                    `json:"-"`
}

type WechatB2bGetOrderOutput struct {
	AppID              string  `json:"appid"`                          // 小程序ID
	MchID              string  `json:"mchid"`                          // 微信商户号
	OutTradeNo         string  `json:"out_trade_no"`                   // 商户订单号
	OrderID            string  `json:"order_id"`                       // B2b支付订单号
	PayStatus          string  `json:"pay_status"`                     // 订单状态
	PayTime            string  `json:"pay_time,omitempty"`             // 支付完成时间
	Attach             string  `json:"attach,omitempty"`               // 附加数据
	PayerOpenid        string  `json:"payer_openid"`                   // 支付者
	OrderAmount        float64 `json:"order_amount"`                   // 订单总金额
	PayerAmount        float64 `json:"payer_amount"`                   // 用户支付金额
	WxPayTransactionID string  `json:"wxpay_transaction_id,omitempty"` // 微信支付订单号
	Env                int     `json:"env"`                            // 订单环境
}

type WechatB2bRefundOrderInput struct {
	OrderId string `json:"order_id"`
	Amount  float64
}

type WechatB2bRefundOrderOutput struct {
	RefundID    string `json:"refund_id"`     // 商户退款单号
	OutRefundNo string `json:"out_refund_no"` // B2b支付退款单号
	OrderID     string `json:"order_id"`      // 商户订单号
	OutTradeNo  string `json:"out_trade_no"`  // B2b支付订单号
}

type WechatB2bQueryRefundOrderInput struct {
	RefundOrderId string
}

type WechatB2bQueryRefundOrderOutput struct {
	RefundID      string  `json:"refund_id"`       // B2b支付退款单号
	OutRefundNo   string  `json:"out_refund_no"`   // 商户退款单号
	OrderID       string  `json:"order_id"`        // B2b支付订单号
	OutTradeNo    string  `json:"out_trade_no"`    // 商户订单号
	CreateTime    string  `json:"create_time"`     // 退款创建时间
	RefundTime    string  `json:"refund_time"`     // 退款成功时间
	RefundStatus  string  `json:"refund_status"`   // 退款状态
	RefundDesc    string  `json:"refund_desc"`     // 退款说明
	OrderAmount   float64 `json:"order_amount"`    // 订单总金额
	RefundAmount  float64 `json:"refund_amount"`   // 退款金额
	WxPayRefundID string  `json:"wxpay_refund_id"` // 微信支付退款单号
}

type WechatB2bAddProfitSharingAccountInput struct {
	ProfitSharingRelationType string `json:"profit_sharing_relation_type"` // 分账接收方关系类型
	PayeeType                 string `json:"payee_type"`                   // 分账接收方类型
	PayeeID                   string `json:"payee_id"`                     // 分账接收方标识
	PayeeName                 string `json:"payee_name"`                   // 分账接收方名称
}

type WechatB2bDelProfitSharingAccountInput struct {
	PayeeType string `json:"payee_type"` // 分账接收方类型
	PayeeID   string `json:"payee_id"`   // 分账接收方标识
}

type WechatB2bCreateProfitSharingOrderInput struct {
	OrderId string
	Amount  float64
}

type WechatB2bQueryProfitSharingOrderInput struct {
	OrderId string
	Amount  float64
}

type WechatB2bQueryProfitSharingRemainAmtInput struct {
	OrderId string
	Amount  float64
}

type WechatB2bFinishProfitSharingOrderInput struct {
	OrderId string
}

type WechatB2bQueryRefundProfitSharingOrderInput struct {
	OrderId string
}

type WechatB2bRetailInfoItem struct {
	MobilePhone     string  `json:"mobile_phone"`      // 手机号
	RetailType      string  `json:"retail_type"`       // 一级门店类型
	SubRetailType   string  `json:"sub_retail_type"`   // 二级门店类型
	RetailAddress   string  `json:"retail_address"`    // 门店地址
	RetailName      string  `json:"retail_name"`       // 门店名称
	Identification  string  `json:"identification"`    // 营业执照注册号
	Principal       string  `json:"principal"`         // 企业名称
	LegalPersonName string  `json:"legal_person_name"` // 法人姓名
	OpenID          string  `json:"openid"`            // 门店负责人openid
	Status          int     `json:"status"`            // 认证状态 1：已完成认证
	AuthMode        int     `json:"auth_mode"`         //
	AuthTime        int     `json:"auth_time"`         // 认证时间
	GrantTime       int     `json:"grant_time"`        // 授权时间
	Longitude       float64 `json:"longitude"`         // 经度
	Latitude        float64 `json:"latitude"`          // 纬度
}

type WechatB2bRetailInfoOutput = []*WechatB2bRetailInfoItem

type WechatB2bBill struct {
	SuccessBillURL       string `json:"success_bill_url,omitempty"`        // 支付成功订单下载链接（当天）
	RefundBillURL        string `json:"refund_bill_url,omitempty"`         // 退款单下载链接（当天）
	AllBillURL           string `json:"all_bill_url,omitempty"`            // 全量账单（支付+退款）
	FundBillURL          string `json:"fund_bill_url,omitempty"`           // 资金账单下载链接
	EndedDayAvailAmt     int64  `json:"ended_day_avail_amt,omitempty"`     // 日终可提现金额（单位：分）
	EndedDayFrozenAmt    int64  `json:"ended_day_frozen_amt,omitempty"`    // 日终待结算金额（单位：分）
	EndedDayTotalAmt     int64  `json:"ended_day_total_amt,omitempty"`     // 日终总金额（可提现 + 待结算）
	ProfitSharingBillURL string `json:"profit_sharing_bill_url,omitempty"` // 分账成功订单下载链接（当天）
	ProfitRefundBillURL  string `json:"profit_refund_bill_url,omitempty"`  // 分账回退单下载链接（当天）
}

type WechatB2bBillOutput = WechatB2bBill

type WechatGenerateURLSchemeInput struct {
	Path       string
	Query      string
	EnvVersion string
	ExpireTime *time.Time
}

type WechatSendMessageInput struct {
	MsgType    string   `json:"type"`
	Content    string   `json:"content"`
	ToUserList []string `json:"to_user_list"` // 门店负责人openid列表
}

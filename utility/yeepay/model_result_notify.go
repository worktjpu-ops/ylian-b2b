package yeepay

// SubOrderInfo 子单列表
type SubOrderInfo struct {
	MerchantNo    string  `json:"merchantNo"`    // 商户编号
	UniqueOrderNo string  `json:"uniqueOrderNo"` // 易宝统一订单号
	OrderId       string  `json:"orderId"`       // 子单商户订单号
	OrderAmount   float64 `json:"orderAmount"`   // 订单金额
}

// TransactionResultNotify 交易结果通知
type TransactionResultNotify struct {
	OrderId          string `json:"orderId"`          // 交易下单传入的商户收款请求号
	UniqueOrderNo    string `json:"uniqueOrderNo"`    // 易宝统一订单号
	OrderAmount      string `json:"orderAmount"`      // 单位:元
	PayAmount        string `json:"payAmount"`        // 单位:元 商户承担手续费:支付金额=订单金额用户承担手续费:支付金额= 订单金额 手续费金额
	ParentMerchantNo string `json:"parentMerchantNo"` // 交易发起方的商编
	MerchantNo       string `json:"merchantNo"`       // 收款商户编号
	Status           string `json:"status"`           // SUCCESS（订单支付成功）

	MerchantName         string       `json:"merchantName"`   // 商户名字 如 颖链
	BankOrderId          string       `json:"bankOrderId"`    // 银行订单号
	Channel              string       `json:"channel"`        // WECHAT：微信 ALIPAY：支付宝 OPEN_UPOP: 银联 APPLEPAY：苹果支付仅聚合支付返回该参数 NCPAY：无卡支付 ACCOUNTPAY: 账户支付 MEMBERPAY: 会员支付 NET: 网银 DCEP: 数字人民币 PLATFORM_TYPE: 渠道提供方
	PayWay               string       `json:"payWay"`         // USER_SCAN：用户扫码MERCHANT_SCAN：商家扫码JS_PAY：JS支付MINI_PROGRAM：小程序支付WECHAT_OFFIACCOUNT：微信公众号支付ALIPAY_LIFE：生活号支付FACE_SCAN_PAY：刷脸支付SDK_PAY：SDK支付H5_PAY：H5支付ONEKEYPAY：一键支付BINDCARDPAY：绑卡支付E_BANK：网银支付ENTERPRISE_ACCOUNT_PAY：企业账户支付 STATICQR ：静态台牌
	RealPayAmount        string       `json:"realPayAmount"`  // 没描述，但应该是真实支付
	TradeType            string       `json:"tradeType"`      // 资金到账类型 REALTIME:实时 PREAUTH:预授权
	ChannelOrderId       string       `json:"channelOrderId"` // 该笔订单在微信、支付宝或银行侧系统生成的单号
	PaySuccessDate       string       `json:"paySuccessDate"` // 支付成功时间 示例值：2021-01-01 00:00:00
	OutClearChannel      string       `json:"outClearChannel"`
	PayerInfo            PayerInfoStr `json:"payerInfo"`
	ChannelPromotionInfo string       `json:"channelPromotionInfo"` // 渠道优惠信息
	ChannelTrxId         string       `json:"channelTrxId"`         // 微信/支付宝订单号 该笔订单在微信、支付宝侧系统生成的单号

	SubOrderInfoList []*SubOrderInfo `json:"subOrderInfoList"`

	BasicsProductFirst  string `json:"basicsProductFirst"`  // 收方一级基础产品码
	BasicsProductSecond string `json:"basicsProductSecond"` // 收方二级基础产品码
	BasicsProductThird  string `json:"basicsProductThird"`  // 收方三级基础产品码 B2B or B2C
}

// ClearingResultNotify 清算结果通知
type ClearingResultNotify struct {
	ParentMerchantNo string `json:"parentMerchantNo"` // 交易发起方商编
	MerchantNo       string `json:"merchantNo"`       // 收款商户编号
	OrderId          string `json:"orderId"`          // 商户收款请求号
	UniqueOrderNo    string `json:"uniqueOrderNo"`    // 易宝收款订单号
	Status           string `json:"status"`           // 状态，SUCCESS（订单清算成功）
	OrderAmount      string `json:"orderAmount"`      // 订单金额
	CsSuccessDate    string `json:"csSuccessDate"`    // 清算完成时间。格式：yyyy-MM-dd HH:mm:ss
	MerchantFee      string `json:"merchantFee"`      // 商户手续费
	YpSettleAmount   string `json:"ypSettleAmount"`   // 入账金额
	FeeMerchantNo    string `json:"feeMerchantNo"`    // 手续费承担方商编
	FeeType          string `json:"feeType"`          // 手续费收取方式
	UnSplitAmount    string `json:"unSplitAmount"`    // 剩余可分账金额
}

// RegisterResultNotify 注册入网结果通知
type RegisterResultNotify struct {
	RequestNo         string            `json:"requestNo"`         // 商户入网请求号，由商户自定义生成
	ApplicationStatus ApplicationStatus `json:"applicationStatus"` // 申请状态
	AuditOpinion      string            `json:"auditOpinion"`      // “申请已驳回”或者“申请已完成”时，回传的审核意见

	MerchantNo          string `json:"merchantNo"`          // 商户编号
	ApplicationNo       string `json:"applicationNo"`       // 入网申请单编号
	ProgressDescription string `json:"progressDescription"` // 当申请状态为“真实性验证中”时，回调给商户入网进度说明。 \"REMIT_AUTH\"(待打款验资)
	AgreementSignUrl    string `json:"agreementSignUrl"`    // 协议签署链接
}

// BookRefundResultNotify 记账薄退款通知商户
type BookRefundResultNotify struct {
	ParentMerchantNo        string `json:"parentMerchantNo"`            // 发起方商户编号。
	MerchantNo              string `json:"merchantNo"`                  // 商户商编
	RefundStatus            string `json:"refundStatus"`                // 退款状态 SUCCESS：退款成功FAILED:退款失败CANCEL:退款关闭(商户线下通知易宝结束该笔退款后返回该状态)
	OriginalOrderNo         string `json:"originalOrderNo"`             // 易宝原单号
	RefundOrderNo           string `json:"refundOrderNo"`               // 易宝退款单号
	MerchantRefundRequestNo string `json:"merchantRefundRequestNo"`     // 商户退款请求号
	RefundAmount            string `json:"refundAmount"`                // 退款金额，保留两位小数
	BankPostscrip           string `json:"bankPostscrip"`               // 银行附言 展示在收款银行系统中的附言，由数字、字母、汉字组成（最终附言内容以银行实际账单为准） 示例值：xx平台退款
	RefundFailMessage       string `json:"refundFailMessage,omitempty"` // 退款失败原因（只有退款失败的时候才有值）
	RefundCreateTime        string `json:"refundCreateTime"`            // 退款创建时间
	RefundFinishTime        string `json:"refundFinishTime,omitempty"`  // 退款完成时间（退款订单完成时间）
}

// RefundResultNotify 标准退款结果通知
type RefundResultNotify struct {
	ParentMerchantNo       string `json:"parentMerchantNo"`       // 发起方商编
	MerchantNo             string `json:"merchantNo"`             // 商户编号
	OrderId                string `json:"orderId"`                // 商户收款请求号
	UniqueOrderNo          string `json:"uniqueOrderNo"`          // 易宝收款订单号
	RefundAmount           string `json:"refundAmount"`           // 退款申请金额
	RealRefundAmount       string `json:"realRefundAmount"`       // 实际退款金额 用户付手续费场景下,实际退款金额=退款金额+退费金额
	ResidualAmount         string `json:"residualAmount"`         // 剩余可退金额
	ReturnMerchantFee      string `json:"returnMerchantFee"`      // 商户手续费退款金额
	ReturnCustomerFee      string `json:"returnCustomerFee"`      // 用户手续费退款金额
	RealDeductAmount       string `json:"realDeductAmount"`       // 实扣金额
	SettlementRefundFee    string `json:"settlementRefundFee"`    // 退款应结算金额
	RefundRequestId        string `json:"refundRequestId"`        // 商户退款请求号
	UniqueRefundNo         string `json:"uniqueRefundNo"`         // 易宝退款订单号 商户退款请求对应在易宝的退款单号
	RefundRequestDate      string `json:"refundRequestDate"`      // 退款请求时间
	Status                 string `json:"status"`                 // 退款状态 SUCCESS：退款成功FAILED:退款失败CANCEL:退款关闭(商户线下通知易宝结束该笔退款后返回该状态)
	RefundSuccessDate      string `json:"refundSuccessDate"`      // 退款成功时间，只有退款成功时回传
	ErrorMessage           string `json:"errorMessage"`           // 退款失败原因，只有退款失败时回传
	CashRefundFee          string `json:"cashRefundFee"`          // 用户实退金额
	Description            string `json:"description"`            // 退款说明
	ChannelPromotionInfo   string `json:"channelPromotionInfo"`   // 渠道侧优惠退回列表，当有微信/支付宝/云闪付渠道侧营销退款退回优惠时会展示此字段
	YpPromotionInfoDTOList string `json:"ypPromotionInfoDTOList"` // 易宝侧优惠退回列表
	PaymentMethod          string `json:"paymentMethod"`          // 支付方式 支付方式:ACCOUNTBOOKPAY:记账簿支付ALIPAY:支付宝WECHAT:微信UNIONPAY:云闪付BANKACCOUNTPAY:银行账户支付DCEP:数字人民币支付E_BANK:网银支付ENTERPRISEACCOUNTPAY:企业账户支付INSTALLMENT:信用卡分期支付MEMBERACCOUNTPAY:个人账户支付NCPAY:快捷支付OVERSEASCARDPAY:境外卡支付POS:刷卡支付YZS:一站式还款
}

// AccountPayOrderNotify 付款结果通知
type AccountPayOrderNotify struct {
	MerchantNo              string `json:"merchantNo"`              // 商户编号: 易宝支付分配的商户唯一标识
	RequestNo               string `json:"requestNo"`               // 商户请求号: 由商户自定义生成
	OrderNo                 string `json:"orderNo"`                 // 易宝付款订单号: 易宝支付系统生成的付款订单号
	Status                  string `json:"status"`                  // 订单状态: SUCCESS: 已到账, FAIL: 失败
	FailReason              string `json:"failReason,omitempty"`    // 失败原因: 当付款失败时会返回失败原因，如：银行账户冻结
	OrderTime               string `json:"orderTime"`               // 付款下单时间: 返回易宝接收付款请求后创建订单时间
	FinishTime              string `json:"finishTime"`              // 付款完成时间: 返回付款订单有明确结果时的时间
	OrderAmount             string `json:"orderAmount"`             // 付款金额
	DebitAmount             string `json:"debitAmount"`             // 扣账金额: 返回易宝账户扣账金额（包含付款金额和手续费）
	ReceiveAmount           string `json:"receiveAmount"`           // 收款金额: 返回收款银行账户入账金额
	Fee                     string `json:"fee"`                     // 手续费
	FeeUndertakerMerchantNo string `json:"feeUndertakerMerchantNo"` // 手续费承担方商编: 服务商承担时返回服务商商编, 商户承担时返回商户编号
	ReceiveType             string `json:"receiveType"`             // 到账类型: REAL_TIME: 实时到账, TWO_HOUR: 2小时到账, NEXT_DAY: 次日到账
	ReceiverAccountNo       string `json:"receiverAccountNo"`       // 银行账号: 返回收款账户-银行账号
	ReceiverAccountName     string `json:"receiverAccountName"`     // 开户名: 返回收款账户-开户名称
	BankCode                string `json:"bankCode"`                // 开户行编码: 返回收款账户-开户行编码
	IsReversed              bool   `json:"isReversed,omitempty"`    // 冲退标识: 由于银行原因，会发生付款已到账又通知冲退的情况
	ReverseTime             string `json:"reverseTime,omitempty"`   // 冲退时间: 返回银行通知冲退的时间
}

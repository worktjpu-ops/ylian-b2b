package yeepay

type FeeContributeInfo struct {
	MerchantNo   string `json:"merchantNo"`
	Amount       string `json:"amount"`
	Type         string `json:"type"`
	MarketSource string `json:"marketSource"`
}

type QueryTradeOrderRes struct {
	CommonCode

	BizSystemNo            string               `json:"bizSystemNo"`            // 业务系统编号
	ParentMerchantNo       string               `json:"parentMerchantNo"`       // 交易发起方商编
	MerchantNo             string               `json:"merchantNo"`             // 收款商户编号
	OrderId                string               `json:"orderId"`                // 商户收款请求号
	UniqueOrderNo          string               `json:"uniqueOrderNo"`          // 易宝收款订单号
	Status                 string               `json:"status"`                 // 订单状态 PROCESSING：订单待支付 SUCCESS：订单支付成功 TIME_OUT：订单已过期 FAIL:订单支付失败 CLOSE:订单关闭
	OrderAmount            float64              `json:"orderAmount"`            // 订单金额.单位:元
	PayAmount              float64              `json:"payAmount"`              // 用户支付金额.单位:元
	MerchantFee            float64              `json:"merchantFee"`            // 商户手续费.单位:元
	CustomerFee            float64              `json:"customerFee"`            // 用户手续费.单位:元
	PaySuccessDate         string               `json:"paySuccessDate"`         // 支付成功时间 示例值：2021-01-01 00:00:00
	Memo                   string               `json:"memo"`                   // 对账备注
	PayWay                 string               `json:"payWay"`                 // 支付方式
	Token                  string               `json:"token"`                  // 支付授权token
	FundProcessType        string               `json:"fundProcessType"`        // 分账订单标识 DELAY_SETTLE:分账 REAL_TIME:不分账
	BankOrderId            string               `json:"bankOrderId"`            // 银行订单号
	ChannelOrderId         string               `json:"channelOrderId"`         // 渠道订单号 该笔订单在银网联的唯一流水号
	Channel                string               `json:"channel"`                // 渠道类型 仅聚合支付会返回该参数
	RealPayAmount          float64              `json:"realPayAmount"`          // 用户实际支付金额
	UnSplitAmount          float64              `json:"unSplitAmount"`          // 剩余可分账金额
	TotalRefundAmount      float64              `json:"totalRefundAmount"`      // 退款总金额
	PayerInfo              PayerInfo            `json:"payerInfo"`              // 支付人信息
	ChannelPromotionInfo   any                  `json:"channelPromotionInfo"`   // 渠道侧优惠列表
	YpPromotionInfo        any                  `json:"ypPromotionInfo"`        // 易宝优惠列表
	TerminalInfo           string               `json:"terminalInfo"`           // 终端信息
	InstallmentInfo        any                  `json:"installmentInfo"`        // 分期信息
	EnterprisePayInfo      any                  `json:"enterprisePayInfo"`      // 企业支付信息
	FailReason             string               `json:"failReason"`             // 支付失败的原因
	FailCode               string               `json:"failCode"`               // 支付失败的code码
	ClearStatus            string               `json:"clearStatus"`            // 清算状态 订单状态为成功时有值 SUCCESS:成功 PROCESSING:处理中
	FeeContributeInfo      []*FeeContributeInfo `json:"feeContributeInfo"`      //
	TradeType              string               `json:"tradeType"`              // 资金到账类型
	PreAuthStatus          string               `json:"preAuthStatus"`          // 预授权状态
	PreAuthAmount          float64              `json:"preAuthAmount"`          // 预授权金额
	ChannelMerchantInfo    any                  `json:"channelMerchantInfo"`    // 渠道商户信息
	CsSuccessDate          string               `json:"csSuccessDate"`          // 清算成功时间
	YpSettleAmount         float64              `json:"ypSettleAmount"`         // 入账金额
	FeeMerchantNo          string               `json:"feeMerchantNo"`          // 手续费承担商编
	FeeType                string               `json:"feeType"`                // 手续费类型
	OutClearChannel        string               `json:"outClearChannel"`        //清算核验渠道: NUCC：网联 UP : 银联 OTHER : 三方
	ChannelTrxId           string               `json:"channelTrxId"`           // 微信/支付宝订单号 该笔订单在微信、支付宝侧系统生成的单号
	FundControlCsStatus    string               `json:"fundControlCsStatus"`    // 订单管控状态 INIT:处理中 FROZEN:已冻结 UN_FROZEN:已解冻
	CsUnFrozenCompleteDate string               `json:"csUnFrozenCompleteDate"` // 管控订单解冻时间
	BasicsProductFirst     string               `json:"basicsProductFirst"`     // 收方一级基础产品码
	BasicsProductSecond    string               `json:"basicsProductSecond"`    // 收方二级基础产品码
	BasicsProductThird     string               `json:"basicsProductThird"`     // 收方三级基础产品码 B2B or B2C
}

type TradeRefundRes struct {
	CommonCode

	ParentMerchantNo    string `json:"parentMerchantNo"`    // 发起方商编
	MerchantNo          string `json:"merchantNo"`          // 商户编号
	OrderId             string `json:"orderId"`             // 商户收款请求号
	RefundRequestId     string `json:"refundRequestId"`     // 商户退款请求号
	UniqueRefundNo      string `json:"uniqueRefundNo"`      // 易宝退款订单号 商户退款请求对应在易宝的退款单号
	Status              string `json:"status"`              // 退款订单状态 PROCESSING：退款处理中 SUCCESS：退款成功 FAILED：退款失败 CANCEL:退款关闭,商户通知易宝结束该笔退款后返回该状态 SUSPEND:退款中断,如需继续退款,请调用上送卡信息退款进行打款退款;如想结束退款,请调用结束退款来关闭退款订单 说明:调用申请极速退款、上送卡信息退款、结束退款前,请联系易宝提前开通相应的退款服务。
	RefundAmount        string `json:"refundAmount"`        // 退款申请金额
	RefundRequestDate   string `json:"refundRequestDate"`   // 退款受理时间
	RefundMerchantFee   string `json:"refundMerchantFee"`   // 退还商户手续费，在退款成功时返回
	RefundAccountDetail string `json:"refundAccountDetail"` // 退款资金来源信息 debitAmount：扣账金额 accountType：扣账资金来源 扣账资金来源枚举值： FUND_ACCOUNT：资金账户余额 DIVIDE_ACCOUNT：分账账户余额 SETTLE_ACCOUNT：待结算账户余额 示例值：[{"accountType":"FUND_ACCOUNT","debitAmount":6.00}]
	RefundCsFinishDate  string `json:"refundCsFinishDate"`  // 扣账时间 格式：yyyy-MM-dd HH:mm:ss
}

type QueryTradeRefundRes struct {
	CommonCode

	ParentMerchantNo    string  `json:"parentMerchantNo"`    // 发起方商编
	MerchantNo          string  `json:"merchantNo"`          // 商户编号
	OrderId             string  `json:"orderId"`             // 商户收款请求号
	RefundRequestId     string  `json:"refundRequestId"`     // 商户退款请求号
	UniqueRefundNo      string  `json:"uniqueRefundNo"`      // 易宝退款订单号 商户退款请求对应在易宝的退款单号
	Status              string  `json:"status"`              // 退款订单状态 PROCESSING：退款处理中 SUCCESS：退款成功 FAILED：退款失败 CANCEL:退款关闭,商户通知易宝结束该笔退款后返回该状态 SUSPEND:退款中断,如需继续退款,请调用上送卡信息退款进行打款退款;如想结束退款,请调用结束退款来关闭退款订单 说明:调用申请极速退款、上送卡信息退款、结束退款前,请联系易宝提前开通相应的退款服务。
	RefundAmount        float64 `json:"refundAmount"`        // 退款申请金额
	RefundRequestDate   string  `json:"refundRequestDate"`   // 退款受理时间
	RefundMerchantFee   string  `json:"refundMerchantFee"`   // 退还商户手续费，在退款成功时返回
	RefundAccountDetail string  `json:"refundAccountDetail"` // 退款资金来源信息 debitAmount：扣账金额 accountType：扣账资金来源 扣账资金来源枚举值： FUND_ACCOUNT：资金账户余额 DIVIDE_ACCOUNT：分账账户余额 SETTLE_ACCOUNT：待结算账户余额 示例值：[{"accountType":"FUND_ACCOUNT","debitAmount":6.00}]
	RefundCsFinishDate  string  `json:"refundCsFinishDate"`  // 扣账时间 格式：yyyy-MM-dd HH:mm:ss

	UniqueOrderNo            string  `json:"uniqueOrderNo"`            // 易宝收款订单号
	ReturnMerchantFee        float64 `json:"returnMerchantFee"`        // 退款申请金额,单位:元
	Description              string  `json:"description"`              //退款原因的简要描述
	RefundSuccessDate        string  `json:"refundSuccessDate"`        // 退款成功日期 退款成功时间 示例值：2021-01-01 00:00:00
	FailReason               string  `json:"failReason"`               // 退款失败原因
	RealRefundAmount         float64 `json:"realRefundAmount"`         // 实际退款金额 用户付手续费场景下,实际退款金额即退款金额和退费金额之和
	CashRefundFee            float64 `json:"cashRefundFee"`            // 用户实退金额
	BankPromotionInfoDTOList string  `json:"bankPromotionInfoDTOList"` // 渠道侧优惠退回列表
	YpPromotionInfoDTOList   string  `json:"ypPromotionInfoDTOList"`   // 易宝优惠退回列表
	ChannelReceiverInfo      string  `json:"channelReceiverInfo"`      // 退款入账信息
	BankRefundOrderNo        string  `json:"bankRefundOrderNo"`        // 退款银行订单号
	BankRefundOrderId        string  `json:"bankRefundOrderId"`        // 退款银行流水号
	PaymentMethod            string  `json:"paymentMethod"`            // 支付方式: ACCOUNTBOOKPAY:记账簿支付 ALIPAY:支付宝 WECHAT:微信 UNIONPAY:云闪付 BANKACCOUNTPAY:银行账户支付 BANKTRANSFERPAY:银行转账支付 DCEP:数字人民币支付 E_BANK:网银支付 ENTERPRISEACCOUNTPAY:企业账户支付 INSTALLMENT:信用卡分期支付 MEMBERACCOUNTPAY:个人账户支付 NCPAY:快捷支付 OVERSEASCARDPAY:境外卡支付 POS:刷卡支付 YZS:一站式还款
	DisAccountAmount         float64 `json:"disAccountAmount"`         // 商户账户扣账金额
}

type ApplyTradeDivideRes struct {
	CommonCode

	CreateDate        string `json:"createDate"`        // 分账申请时间
	DivideDetail      string `json:"divideDetail"`      // 分账详情: JSON字符串； divideDetailNo:易宝分账明细单号 ledgerNo  分账接收方编号 amount 分账金额 divideDetailDesc 分账说明
	DivideRequestID   string `json:"divideRequestId"`   // 商户分账请求号
	DivideSuccessDate string `json:"divideSuccessDate"` // 分账完成时间
	OrderID           string `json:"orderId"`           // 商户收款请求号
	Status            string `json:"status"`            // 分账状态<br>PROCESSING:处理中<br>SUCCESS:分账成功<br>FAIL:分账失败
	UniqueOrderNo     string `json:"uniqueOrderNo"`     // 易宝收款订单号
}

type QueryTradeDivideRes struct {
	CommonCode

	ParentMerchantNo  string `json:"parentMerchantNo"`  // 发起方商编
	MerchantNo        string `json:"merchantNo"`        // 商户编号
	OrderId           string `json:"orderId"`           // 商户收款请求号
	DivideRequestID   string `json:"divideRequestId"`   // 商户分账请求号
	UniqueOrderNo     string `json:"uniqueOrderNo"`     // 易宝收款订单号
	Status            string `json:"status"`            // 分账状态<br>PROCESSING:处理中<br>SUCCESS:分账成功<br>FAIL:分账失败
	DivideDetail      string `json:"divideDetail"`      // 分账详情: JSON字符串； divideDetailNo:易宝分账明细单号 ledgerNo  分账接收方编号 amount 分账金额 divideDetailDesc 分账说明
	CreateDate        string `json:"createDate"`        // 分账申请时间
	DivideSuccessDate string `json:"divideSuccessDate"` // 分账完成时间
}

type CompleteTradeDivideRes struct {
	CommonCode

	DivideStatus      string  `json:"divideStatus"`      // 分账状态 FAIL：失败 SUCCESS：成功 PROCESSING：处理
	Amount            float64 `json:"amount"`            // 分账金额 完结分账的金额
	CreateDate        string  `json:"createDate"`        // 分账申请时间
	DivideSuccessDate string  `json:"divideSuccessDate"` // 分账完成时间
}

type ApplyTradeDivideRefundRes struct {
	CommonCode

	BizSystemNo             string `json:"bizSystemNo"`             // 业务方标识
	ParentMerchantNo        string `json:"parentMerchantNo"`        // 发起方商编
	MerchantNo              string `json:"merchantNo"`              // 商户编号
	OrderId                 string `json:"orderId"`                 // 商户收款请求号
	UniqueOrderNo           string `json:"uniqueOrderNo"`           // 易宝收款订单号
	DivideRequestId         string `json:"divideRequestId"`         // 商户分账请求号
	DivideBackRequestId     string `json:"divideBackRequestId"`     // 商户分账资金归还请求号
	UniqueDivideBackNo      string `json:"uniqueDivideBackNo"`      // 易宝分账资金归还订单号
	DivideBackDetail        string `json:"divideBackDetail"`        // 分账资金归还明细
	Status                  string `json:"status"`                  // 分账资金归还状态 PROCESSING 处理中 SUCCESS 归还成功 FAIL 归还失败
	CreateDate              string `json:"createDate"`              // 分账申请时间
	FailReason              string `json:"failReason"`              // 分账退回失败原因
	DivideBackAccountDetail string `json:"divideBackAccountDetail"` // 分账退回资金来源详情 JSON字符 debitAmount：扣账金额accountType：扣账账户类型ledgerNo：分账接收方扣账资金来源枚举值：FUND_ACCOUNT：资金账户余额SETTLE_ACCOUNT：待结算账户余额
	DivideBackSuccessDate   string `json:"divideBackSuccessDate"`   // 申请分账资金归还成功时间
}

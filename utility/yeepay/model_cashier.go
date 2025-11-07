package yeepay

type QueryBankTransferRes struct {
	Code    string `json:"code"`
	Message string `json:"msg"`

	ReceiveName      string `json:"receiveName"`      // 收款人姓名
	ReceiveAccountNo string `json:"receiveAccountNo"` // 收款人银行账号
	AccountName      string `json:"accountName"`      // 收款方开户行
}

type BankTransferPayRes struct {
	Code    string `json:"code"`
	Message string `json:"msg"`

	PayStatus        string  `json:"payStatus"`        // 支付状态 WAIT_CHECK:等待付款方转账 FAIL:支付失败
	RemitRemarkCode  string  `json:"remitRemarkCode"`  // 附言 校验模式为固定账户号+动态附言模式（REMARKCODE）时，该参数内容为10位小写英文字母+数字的附言码。 校验模式为动态账户号模式（ACCOUNTNO）时，该参数为空。
	ReceiveName      string  `json:"receiveName"`      // 收款人姓名
	ReceiveAccountNo string  `json:"receiveAccountNo"` // 收款人银行账号
	AccountName      string  `json:"accountName"`      // 收款方开户行
	AreaInfo         string  `json:"areaInfo"`         // 收款方开户行所在地区
	Amount           float64 `json:"amount"`           // 转账金额
	UniqueOrderNo    string  `json:"uniqueOrderNo"`    // 易宝收款订单号
}

type RequestBindCardRes struct {
	CommonCode

	ParentMerchantNo string `json:"parentMerchantNo"` // 主商户编号 原样返回
	MerchantNo       string `json:"merchantNo"`       // 商户编号 原样返回
	MerchantFlowId   string `json:"merchantFlowId"`   // 绑卡请求号 原样返回
	NopOrderId       string `json:"nopOrderId"`       // 易宝唯一绑卡流水号
	BindId           string `json:"bindId"`           // 绑卡ID 无短验情况下，直接返回绑卡ID
	SignStatus       string `json:"signStatus"`       // 签约状态,若返回空代表签约状态未知 SIGNED:已签约 UNSIGNED:未签约
}

type ResendSMSBindCardRes struct {
	CommonCode

	ParentMerchantNo string `json:"parentMerchantNo"` // 主商户编号 原样返回
	MerchantNo       string `json:"merchantNo"`       // 商户编号 原样返回
	MerchantFlowId   string `json:"merchantFlowId"`   // 绑卡请求号 原样返回
	NopOrderId       string `json:"nopOrderId"`       // 易宝唯一绑卡流水号
}

type ConfirmBindCardRes struct {
	CommonCode

	ParentMerchantNo string `json:"parentMerchantNo"` // 主商户编号 原样返回
	MerchantNo       string `json:"merchantNo"`       // 商户编号 原样返回
	MerchantFlowId   string `json:"merchantFlowId"`   // 绑卡请求号 原样返回
	NopOrderId       string `json:"nopOrderId"`       // 易宝唯一绑卡流水号
	BindId           string `json:"bindId"`           // 绑卡ID 无短验情况下，直接返回绑卡ID
	SignStatus       string `json:"signStatus"`       // 签约状态,若返回空代表签约状态未知 SIGNED:已签约 UNSIGNED:未签约
}

type CardBinInfoRes struct {
	CommonCode

	BankCardType string `json:"bankCardType"` // 银行卡类型 DEBIT:借记卡 CREDIT:贷记卡
	BankName     string `json:"bankName"`     // 银行名称
	BankCode     string `json:"bankCode"`     // 银行编码
}

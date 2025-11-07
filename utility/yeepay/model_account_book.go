package yeepay

type OpenAccountBookRes struct {
	ReturnCode string `json:"returnCode"` // 响应编码
	ReturnMsg  string `json:"returnMsg"`  // 响应信息

	MerchantNo            string `json:"merchantNo"`            // 申请记账簿的商户编号
	MerchantAccountBookNo string `json:"merchantAccountBookNo"` // 商户侧记账簿编号
	YpAccountBookNo       string `json:"ypAccountBookNo"`       // 易宝记账薄编号（用于汇款时填写的收款账号）
	Status                string `json:"status"`                // 结果状态 可选项如下: SUCCESS:成功 PROCESSING:处理中,需要原参数重试 FAIL:处理失败
	CreateTime            string `json:"createTime"`            // 记账簿创建时间 示例值：2021-12-25 12:49:30
}

type AccountBookBindCardList struct {
	BankCardNo     string `json:"bankCardNo"`     // 银行账户号
	BankCode       string `json:"bankCode"`       // 总行编码
	BranchBankCode string `json:"branchBankCode"` // 支行编码
}

type QueryAccountBookRes struct {
	ReturnCode string `json:"returnCode"` // 响应编码
	ReturnMsg  string `json:"returnMsg"`  // 响应信息

	MerchantNo              string                   `json:"merchantNo"`              // 申请记账簿的商户编号
	MerchantAccountBookNo   string                   `json:"merchantAccountBookNo"`   // 商户侧记账簿编号
	MerchantAccountBookName string                   `json:"merchantAccountBookName"` // 商户侧记账簿名称
	YpAccountBookNo         string                   `json:"ypAccountBookNo"`         // 易宝记账薄编号（用于汇款时填写的收款账号）
	Balance                 float64                  `json:"balance"`                 // 可用余额 单位元，精确到两位小数
	FreezeBalance           float64                  `json:"freezeBalance"`           // 冻结余额 单位元，精确到两位小数``
	AccountBookType         string                   `json:"accountBookType"`         // 记账簿类型 BUSINESS 企业 PERSON 个人
	CertificateType         string                   `json:"certificateType"`         // 证件类型类型 BIZ_LICENSEES 统一信信用代码 ID_CARD 身份证
	CertificateNo           string                   `json:"certificateNo"`           // 证件号
	BindCardList            *AccountBookBindCardList `json:"bindCardList"`            // 绑卡信息
}

type QueryAccountBalanceRes struct {
	ReturnCode string `json:"returnCode"` // 响应编码
	ReturnMsg  string `json:"returnMsg"`  // 响应信息

	MerchantNo        string  `json:"merchantNo"`        // 商户编号
	AccountNo         string  `json:"accountNo"`         // 账户编号
	Balance           float64 `json:"balance"`           // 可用余额 单位元，精确到两位小数
	AccountCreateTime string  `json:"accountCreateTime"` // 账户创建时间
	AccountStatus     string  `json:"accountStatus"`     //账户状态 AVAILABLE：可用（账户状态可用，可使用余额进行交易）FROZEN：冻结（账户状态不可用，请勿发起交易）FROZEN_CREDIT：冻结止收（当前账户请勿发起资金入账交易）FROZEN_DEBIT：冻结止付（当前账户状态下请勿发起资金出款交易）
}

type AccountInfo struct {
	AccountType   string  `json:"accountType"`   // 账户类型 账户类型 SETTLE_ACCOUNT:待结算账户 FUND_ACCOUNT:商户资金账户 MARKET_ACCOUNT:营销账户 DIVIDE_ACCOUNT:待分账账户 FEE_ACCOUNT:手续费账户 SPECIAL_FUND_ACCOUNT:专款账户
	Balance       float64 `json:"balance"`       // 账户余额
	AccountStatus string  `json:"accountStatus"` // 账户状态 可选项如下: AVAILABLE:可用 FROZEN:冻结 FROZEN_CREDIT:冻结止收 FROZEN_DEBIT:冻结止付 CANCELLATION:销户
	CreateTime    string  `json:"createTime"`    // 账户创建时间
}

type QueryAccountInfoRes struct {
	ReturnCode string `json:"returnCode"` // 响应编码
	ReturnMsg  string `json:"returnMsg"`  // 响应信息

	InitiateMerchantNo  string         `json:"initiateMerchantNo"`  // 发起方商户编号
	MerchantNo          string         `json:"merchantNo"`          // 商户编号
	TotalAccountBalance float64        `json:"totalAccountBalance"` // 账户总余额
	AccountInfoList     []*AccountInfo `json:"accountInfoList"`     // 账户信息列表
}

type RefundAccountBookRes struct {
	ReturnCode string `json:"returnCode"` // 响应编码
	ReturnMsg  string `json:"returnMsg"`  // 响应信息

	RefundStatus              string  `json:"refundStatus"`              // 退款状态 REFUNDPROCESS:退款处理中 FAIL:退款失败
	RefundAmount              float64 `json:"refundAmount"`              // 退款金额 单位元，精确到两位小数
	MerchantRefundRequestNo   string  `json:"merchantRefundRequestNo"`   // 商户退款请求号。可包含字母、数字、下划线；需保证在商户端不重复
	MerchantOriginalRequestNo string  `json:"merchantOriginalRequestNo"` // 商户原单请求号
	RefundOrderNo             string  `json:"refundOrderNo"`             // 易宝退款单号，里面可以辨别到具体的时间，在易宝侧是唯一的
}

type AccountBookPayOrderRes struct {
	CommonCode

	UniqueOrderNo string `json:"uniqueOrderNo"` // 易宝唯一订单号
	OrderId       string `json:"orderId"`       // 商户请求号
	OrderStatus   string `json:"orderStatus"`   // 订单状态 ACCEPT:已受理（易宝正在处理中，最终结果请以支付结果回调为准） SUCCESS:成功 FAIL:失败
}

type AccountPayOrderRes struct {
	ReturnCode string `json:"returnCode"` // 响应编码
	ReturnMsg  string `json:"returnMsg"`  // 响应信息

	RequestNo string `json:"requestNo"` // 商户请求号
	OrderNo   string `json:"orderNo"`   // 易宝支付系统生成的付款订单号
	Status    string `json:"status"`    // 订单状态 REQUEST_RECEIVE:请求已接收（易宝正在处理中，收到最终结果前请勿重复下单） REQUEST_ACCEPT:请求已受理（易宝正在处理中，收到最终结果前请勿重复下单）REMITING:银行处理中（银行正在处理中，收到最终结果前请勿重复下单）FAIL:失败
}

package yeepay

type AggPayTutelagePrePayRes struct {
	*AggPayPrePayRes

	AppId            string `json:"appId"`            // 小程序appId
	MiniProgramPath  string `json:"miniProgramPath"`  // 跳转小程序的路径
	MiniProgramOrgId string `json:"miniProgramOrgId"` // 小程序原始id
}

type AggPayPrePayRes struct {
	CommonCode

	OrderId       string `json:"orderId"`       // 商户收款请求号
	UniqueOrderNo string `json:"uniqueOrderNo"` // 易宝收款订单号
	BankOrderId   string `json:"bankOrderId"`   // 渠道侧商户请求号 支付机构在微信侧的外部商户订单号，用于服务商用于点金计划商户小票功能
	PrePayTn      string `json:"prePayTn"`      // 预支付标识信息
}

type CloseAggPayOrderRes struct {
	CommonCode

	OrderId          string `json:"orderId"`          // 商户收款请求号
	ParentMerchantNo string `json:"parentMerchantNo"` // 发起方商编
	MerchantNo       string `json:"merchantNo"`       // 商户编号
}

type WechatConfigRes struct {
	CommonCode

	Status       string `json:"status"`       // 受理状态 ACCEPT:受理成功 SUCCESS:配置成功 FAILED:配置失败
	ConfigResult string `json:"configResult"` // 配置结果 reportMerchantNo 报备商户号 tradeAuthDirList 支付授权目录列表 tradeAuthDir 支付授权目录 status 配置状态 failReason 失败原因 appId 支付appId appSecret 支付appSecret appIdType appId类型
}

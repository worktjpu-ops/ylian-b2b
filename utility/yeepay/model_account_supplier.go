package yeepay

type ApplyAccountSupplierRes struct {
	ReturnCode string `json:"returnCode"` // 响应编码
	ReturnMsg  string `json:"returnMsg"`  // 响应信息

	RequestNo         string `json:"requestNo"`         // 商户请求号
	MerchantNo        string `json:"merchantNo"`        // 商户编号
	ApplicationStatus string `json:"applicationStatus"` // 申请状态 可选项如下: RECEIVE:已接收 REVIEWING:协议待签署 SUCCESS:成功 REJECT:失败
}

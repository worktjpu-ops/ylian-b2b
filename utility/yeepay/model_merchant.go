package yeepay

type ApplicationStatus string

const (
	Reviewing        ApplicationStatus = "REVIEWING"         // 申请审核中
	ReviewBack       ApplicationStatus = "REVIEW_BACK"       // 申请已驳回
	AgreementSigning ApplicationStatus = "AGREEMENT_SIGNING" // 协议待签署
	BusinessOpening  ApplicationStatus = "BUSINESS_OPENING"  // 业务开通中
	Completed        ApplicationStatus = "COMPLETED"         // 申请已完成
)

type RegisterMerchant struct {
	ReturnCode string `json:"returnCode"` // 响应编码
	ReturnMsg  string `json:"returnMsg"`  // 响应信息

	RequestNo         string            `json:"requestNo"`         // 入网请求号 示例值：1234567890
	ApplicationNo     string            `json:"applicationNo"`     // 申请单编号 示例值：TYSHRW20200713999999
	ApplicationStatus ApplicationStatus `json:"applicationStatus"` // 申请状态 REVIEWING:申请审核中 REVIEW_BACK:申请已驳回 AGREEMENT_SIGNING:协议待签署 BUSINESS_OPENING:业务开通中 COMPLETED:申请已完成 示例值：REVIEWING
	MerchantNo        string            `json:"merchantNo"`        // 商户编号
}

type RegisterMicroMerchant RegisterMerchant

type QueryRegisterMerchantRes struct {
	ReturnCode string `json:"returnCode"` // 响应编码
	ReturnMsg  string `json:"returnMsg"`  // 响应信息

	RequestNo           string            `json:"requestNo"`           // 入网请求号
	ApplicationNo       string            `json:"applicationNo"`       // 申请单编号
	MerchantNo          string            `json:"merchantNo"`          // 商户编号
	ApplicationStatus   ApplicationStatus `json:"applicationStatus"`   // 申请状态 REVIEWING:申请审核中 REVIEW_BACK:申请已驳回 AGREEMENT_SIGNING:协议待签署 BUSINESS_OPENING:业务开通中 COMPLETED:申请已完成 示例值：REVIEWING
	AuditOpinion        string            `json:"auditOpinion"`        // 审核意见，申请已驳回时或者申请已完成时，回传的审核意见
	ProgressDescription string            `json:"progressDescription"` // 入网进度说明 当申请状态为AUTHENTICITY_VERIFYING(真实性验证中)时，返回的入网进度说明
	ElecSignUrl         string            `json:"elecSignUrl"`         // 电子签约地址
}

type MerchantUploadFile struct {
	ReturnMsg  string `json:"returnMsg"`  // 响应信息
	ReturnCode string `json:"returnCode"` // 响应编码

	MerQualUrl string `json:"merQualUrl"` // 商户资质存储url
}

type RepeatMerchantNotifyRes struct {
	ReturnMsg  string `json:"returnMsg"`  // 响应信息
	ReturnCode string `json:"returnCode"` // 响应编码

	RequestNo     string `json:"requestNo"`     // 入网请求号
	ApplicationNo string `json:"applicationNo"` // 申请单编号
}

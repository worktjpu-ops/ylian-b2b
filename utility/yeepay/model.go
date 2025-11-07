package yeepay

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type SignInfo struct {
	RequestId     string // 请求ID
	Sign          string // 响应体签名
	ContentSha256 string
	Crc64ECMA     string // 文件摘要
	SignBody      []byte
}

type CommonRsp[T any] struct {
	*SvrError
	*ApiError `json:"error"`

	State  string `json:"state"`
	Result T      `json:"result"`
	Ts     int64  `json:"ts"`
	Sign   string `json:"sign"`
}

type CommonCode struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func (err *CommonCode) Error() string {
	return fmt.Sprintf("Error Code: %s ; Message: %s", err.Code, err.Message)
}

type ApiError struct {
	StatusCode int `json:"-"`
	Response   *http.Response

	Code      string        `json:"code"`
	Message   string        `json:"message"`
	Solution  string        `json:"solution"`
	SubErrors []*CommonCode `json:"subErrors"`
}

func NewApiError(code, message string) error {
	return &ApiError{Code: code, Message: message}
}

func (err *ApiError) Error() string {
	// todo 补充 错误信息
	s := fmt.Sprintf("Error Code: %s ; Message: %s ;", err.Code, err.Message)
	for _, subErr := range err.SubErrors {
		s += subErr.Error()
	}
	return s
}

type SvrError struct {
	RequestId  string `json:"requestId,omitempty"`
	Code       string `json:"code,omitempty"`
	Message    string `json:"message,omitempty"`
	SubCode    string `json:"subCode,omitempty"`
	SubMessage string `json:"subMessage,omitempty"`
	DocUrl     string `json:"docUrl,omitempty"`
}

func (err *SvrError) Error() string {
	return err.Message + "(Error Code: " + err.Code + "; Sub Code: " + err.SubCode + "; Sub Message: " + err.SubMessage + "; Request ID: " + err.RequestId + "; docUrl: " + err.DocUrl + ")"
}

// PayerInfo 支付信息
type PayerInfo struct {
	BankId          string `json:"bankId"`          // 银行编号，如：ABC、CBC等 银行编码与名称
	AccountName     string `json:"accountName"`     // 账户名称.网银B2B支付会返回付款企业账户名称 示例值：易宝支付有限公司
	BankCardNo      string `json:"bankCardNo"`      // 银行卡号（前6后4）示例值：622848****0000
	MobilePhoneNo   string `json:"mobilePhoneNo"`   // 手机号（前3后4) 示例值：181****5651
	CardType        string `json:"cardType"`        // 卡类型 DEBIT：借记卡CREDIT：贷记卡CFT：微信零钱QUASI_CREDIT：准贷记卡PUBLIC_ACCOUNT：对公账户（网银B2B支付返回）
	UserID          string `json:"userID"`          // 用户ID 微信支付返回openID 支付宝支付返回userID 银联支付返回userID 账户支付返回付款方商编
	BuyerLogonId    string `json:"buyerLogonId"`    // 支付宝买家登录账号 支付宝支付返回buyerLogonId
	YpAccountBookNo string `json:"ypAccountBookNo"` // 记帐簿编号
}

// PayerInfoStr 支付信息, 自动解包
type PayerInfoStr PayerInfo

func (t *PayerInfoStr) UnmarshalJSON(data []byte) error {
	var str string
	if err := json.Unmarshal(data, &str); err != nil {
		return err
	}
	p := &PayerInfo{}
	if err := json.Unmarshal([]byte(str), &p); err != nil {
		return err
	}
	*t = *(*PayerInfoStr)(p)
	return nil
}

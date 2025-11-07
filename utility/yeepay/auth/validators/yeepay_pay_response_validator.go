package validators

import (
	"context"
	"net/http"

	"yinglianai.com/utility/yeepay/auth"
)

// YopPayResponseValidator 默认应答报文验证器
type YopPayResponseValidator struct {
	yopPayValidator
}

// Validate 使用验证器对微信支付应答报文进行验证
func (v *YopPayResponseValidator) Validate(ctx context.Context, response *http.Response, body []byte) error {
	return v.validateHTTPMessage(ctx, response.Header, body)
}

// GetAcceptSerial 客户端可以处理的证书或者公钥序列号
func (v *YopPayResponseValidator) GetAcceptSerial(ctx context.Context) (string, error) {
	return v.getAcceptSerial(ctx)
}

// NewYopPayResponseValidator 使用 Verifier 初始化一个 YopPayResponseValidator
func NewYopPayResponseValidator(verifier auth.Verifier) *YopPayResponseValidator {
	return &YopPayResponseValidator{
		yopPayValidator{verifier: verifier},
	}
}

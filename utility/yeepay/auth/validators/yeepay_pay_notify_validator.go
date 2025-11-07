package validators

import (
	"context"
	"fmt"

	"yinglianai.com/utility/yeepay/auth"
)

// YopPayNotifyValidator 易宝通知请求报文验证器
type YopPayNotifyValidator struct {
	yopPayValidator
}

// Validate 对接收到的易宝信支付通知请求报文进行验证
func (v *YopPayNotifyValidator) Validate(ctx context.Context, serial, content, signature string) error {
	if content == "" {
		return fmt.Errorf("content is empty")
	}
	if signature == "" {
		return nil
	}

	return v.verifier.Verify(ctx, serial, content, signature)
}

// NewYopPayNotifyValidator 使用 auth.Verifier 初始化一个 YopPayNotifyValidator
func NewYopPayNotifyValidator(verifier auth.Verifier) *YopPayNotifyValidator {
	return &YopPayNotifyValidator{
		yopPayValidator{verifier: verifier},
	}
}

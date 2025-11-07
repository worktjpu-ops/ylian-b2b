package service

import (
	"context"

	"github.com/gogf/gf/v2/net/ghttp"
	"yinglianai.com/internal/model"
)

type (
	ICaptcha interface {
		NewAndStore(ctx context.Context, captchaStoreKey string) error
		Store(ctx context.Context, captchaStoreKey string, captchaStoreVal string) error
		VerifyAndClear(r *ghttp.Request, captchaStoreKey string, value string) bool
		VerifySmsCode(ctx context.Context, in *model.SmsVerifyInput) error
	}
)

var (
	localCaptcha ICaptcha
)

func Captcha() ICaptcha {
	if localCaptcha == nil {
		panic("implement not found for interface ICaptcha, forgot register?")
	}
	return localCaptcha
}

func RegisterCaptcha(i ICaptcha) {
	localCaptcha = i
}

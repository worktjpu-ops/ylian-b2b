package captcha

import (
	"context"
	"fmt"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/service"
	"yinglianai.com/utility/code"
	"yinglianai.com/utility/phone"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/mojocn/base64Captcha"
)

type sCaptcha struct{}

var (
	captchaStore  = base64Captcha.DefaultMemStore
	captchaDriver = newDriver()
)

func init() {
	service.RegisterCaptcha(New())
}

// Captcha 验证码管理服务
func New() *sCaptcha {
	return &sCaptcha{}
}

func newDriver() *base64Captcha.DriverString {
	driver := &base64Captcha.DriverString{
		Height:          44,
		Width:           126,
		NoiseCount:      5,
		ShowLineOptions: base64Captcha.OptionShowSineLine | base64Captcha.OptionShowSlimeLine | base64Captcha.OptionShowHollowLine,
		Length:          4,
		Source:          "1234567890",
		Fonts:           []string{"wqy-microhei.ttc"},
	}
	return driver.ConvertFonts()
}

// IOS 12 的 Safari 以及老版本的一些 Chrome 会把 SameSite=none 识别成 SameSite=Strict，所以服务端必须在下发 Set-Cookie 响应头时进行 User-Agent 检测，对这些浏览器不下发 SameSite=none 属性

// NewAndStore 创建验证码，直接输出验证码图片内容到HTTP Response.
func (s *sCaptcha) NewAndStore(ctx context.Context, captchaStoreKey string) error {
	var (
		request = g.RequestFromCtx(ctx)
		captcha = base64Captcha.NewCaptcha(captchaDriver, captchaStore)
	)
	_, content, answer := captcha.Driver.GenerateIdQuestionAnswer()
	item, _ := captcha.Driver.DrawCaptcha(content)

	captcha.Store.Set(captchaStoreKey, answer)
	_, err := item.WriteTo(request.Response.Writer)
	return err
}

func (s *sCaptcha) Store(ctx context.Context, captchaStoreKey string, captchaStoreVal string) error {
	var (
		captcha = base64Captcha.NewCaptcha(captchaDriver, captchaStore)
	)

	captcha.Store.Set(captchaStoreKey, captchaStoreVal)

	return nil
}

// VerifyAndClear 校验验证码，并清空缓存的验证码信息
func (s *sCaptcha) VerifyAndClear(r *ghttp.Request, captchaStoreKey string, value string) bool {
	return captchaStore.Verify(captchaStoreKey, value, true)
}

// VerifySmsCode 短信验证
func (s *sCaptcha) VerifySmsCode(ctx context.Context, in *model.SmsVerifyInput) error {
	num := fmt.Sprintf("%s%s", in.CountryCode, in.Phone)
	if !phone.IsValidNumber(num) {
		return gerror.NewCode(code.SmsPhoneValidFail)
	}
	phoneModelWithCountry := phone.GetPhoneModelWithCountry(num)
	phoneNumber := gconv.String(phoneModelWithCountry.NationalNumber)

	key := fmt.Sprintf("sms:verify:%s:%s", phoneNumber, in.SmsKey)
	res, err := g.Redis().Get(ctx, key)
	if err != nil {
		return gerror.NewCode(code.SmsExpire)
	}
	if res.String() != in.Code {
		g.Log().Debugf(ctx, "key:%s, code:%s, in.Code:%s", key, res.String(), in.Code)
		return gerror.NewCode(code.SmsValidFail)
	}
	_, errDel := g.Redis().Del(ctx, key)
	if errDel != nil {
		g.Log().Errorf(ctx, "SMS del redis key:%s err: %s", key, errDel)
	}
	return nil
}

package sys

import (
	"context"
	"fmt"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/api/sys"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/service"
	"yinglianai.com/utility"
	"yinglianai.com/utility/email"
	"yinglianai.com/utility/phone"
	"yinglianai.com/utility/webhook"
)

// 用户控制器管理对象
var Captcha = new(cCaptcha)

type cCaptcha struct{}

// Captcha 验证码
func (c *cCaptcha) Captcha(ctx context.Context, req *sys.CaptchaReq) (out sys.CaptchaRes, err error) {
	captchaStoreKey := req.IdKey
	//captchaStoreKey := guid.S()
	err = service.Captcha().NewAndStore(ctx, captchaStoreKey)
	return
}

// SendMobileVerifyCode 发送手机验证码
func (c *cCaptcha) SendMobileVerifyCode(ctx context.Context, req *sys.SendMobileVerifyCodeReq) (res sys.SendMobileVerifyCodeRes, err error) {
	verifyCode := gconv.String(utility.GenerateRandomNumbers(4))

	if !phone.IsValidNumber(req.Mobile) {
		err = gerror.New("手机号码不准确！")
		return
	}

	phoneModelWithCountry := phone.GetPhoneModelWithCountry(req.Mobile)

	// todo 控制发送频率，记录发送信息，防止恶意发送
	content := fmt.Sprintf("%s 您的验证码: [%s] 5分钟内有效", gconv.String(phoneModelWithCountry.NationalNumber), verifyCode)
	err = webhook.NewHook().Send(ctx, content)
	if err != nil {
		err = gerror.New(err.Error())
		return
	}

	err = service.Captcha().Store(ctx, req.Mobile, verifyCode)

	return
}

// 发送邮件验证码
func (c *cCaptcha) SendEmailVerifyCode(ctx context.Context, req *sys.SendEmailVerifyCodeReq) (res sys.SendEmailVerifyCodeRes, err error) {
	verifyCode := gconv.String(utility.GenerateRandomNumbers(4))

	/*
		// 验证email格式
		if err := g.Validator().Rules("email").Data(req.Email).Run(ctx); err != nil {
			return res, gerror.New("Email不准确！")
		}

		if !gstr.IsEmail(req.Email) {
			err = gerror.New("Email不准确！")
			return
		}
	*/

	queryWrapper := dao.ConfigBase.Ctx(ctx).Where("config_type_id", "12")
	configs, err := queryWrapper.All()
	if err != nil {
		return
	}

	emailDto := &email.SmtpConf{}
	configMap := make(map[string]string)
	for _, config := range configs {
		if config["ConfigKey"].String() == "email_host" {
			emailDto.SmtpHost = gconv.String(config["ConfigValue"])
		}

		if config["ConfigKey"].String() == "email_port" {
			emailDto.SmtpPort = gconv.Int(config["ConfigValue"])
		}

		if config["ConfigKey"].String() == "email_id" {
			emailDto.SmtpUserName = gconv.String(config["ConfigValue"])
		}

		if config["ConfigKey"].String() == "email_pass" {
			emailDto.SmtpPassword = gconv.String(config["ConfigValue"])
		}

		if config["ConfigKey"].String() == "email_fromname" {
			emailDto.Fromname = gconv.String(config["ConfigValue"])
		}
	}

	gconv.Struct(configMap, emailDto)

	subject := fmt.Sprintf("%s 注册验证码", service.ConfigBase().GetStr(ctx, "site_name", "MallSuite"))
	body := fmt.Sprintf("您的验证码: [%s] 5分钟内有效", verifyCode)

	err = email.SendSMTPMail(emailDto, req.Email, subject, body)

	if err != nil {
		return res, gerror.New("邮件发送失败！")
	}

	err = service.Captcha().Store(ctx, req.Email, verifyCode)

	return
}

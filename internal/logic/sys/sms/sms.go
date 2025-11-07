package sms

import (
	"context"
	"fmt"
	"yinglianai.com/utility"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/internal/consts"
	"yinglianai.com/utility/code"
	"yinglianai.com/utility/phone"

	openapi "github.com/alibabacloud-go/darabonba-openapi/v2/client"
	dysmsapi20170525 "github.com/alibabacloud-go/dysmsapi-20170525/v4/client"
	util "github.com/alibabacloud-go/tea-utils/v2/service"
	"github.com/alibabacloud-go/tea/tea"
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/service"
)

type sSms struct{}

func (s *sSms) client(ctx context.Context) (*dysmsapi20170525.Client, error) {
	config := &openapi.Config{
		AccessKeyId:     tea.String(g.Cfg("sms").MustGet(ctx, "sms.aliyun.accessKeyId").String()),
		AccessKeySecret: tea.String(g.Cfg("sms").MustGet(ctx, "sms.aliyun.accessKeySecret").String()),
		Endpoint:        tea.String(g.Cfg("sms").MustGet(ctx, "sms.aliyun.endpoint").String()),
	}
	return dysmsapi20170525.NewClient(config)
}

// Send 发送短信
func (s *sSms) Send(ctx context.Context, in *model.SmsSendInput) error {
	if utility.IsDemo(ctx) {
		return nil
	}
	num := fmt.Sprintf("%s%s", in.CountryCode, in.Phone)
	if !phone.IsValidNumber(num) {
		return gerror.NewCode(code.SmsPhoneValidFail)
	}
	phoneModelWithCountry := phone.GetPhoneModelWithCountry(num)
	phoneNumber := gconv.String(phoneModelWithCountry.NationalNumber)

	client, err := s.client(ctx)
	if err != nil {
		g.Log().Error(ctx, err)
		return gerror.NewCode(code.SmsSendFail, "执行短信服务失败，请稍后再试")
	}
	sendSmsRequest := &dysmsapi20170525.SendSmsRequest{
		SignName:      tea.String(in.Req.SignName),
		TemplateCode:  tea.String(in.Req.TemplateCode),
		PhoneNumbers:  tea.String(phoneNumber),
		TemplateParam: tea.String(in.Req.TemplateParam),
	}

	res, errSend := client.SendSmsWithOptions(sendSmsRequest, &util.RuntimeOptions{})
	if errSend != nil || *res.Body.Code != "OK" {
		g.Log().Errorf(ctx, "in %+v res: %+v, sms send err: %s", in, res, errSend)
		return gerror.NewCode(code.SmsSendFail)
	}

	return nil
}

// SendCode 发送验证码
func (s *sSms) SendCode(ctx context.Context, in *model.SmsCodeInput) error {
	timeOut := int64(5)
	req := &model.SmsSendInput{
		Phone:       in.Phone,
		CountryCode: in.CountryCode,
		Req: model.SmsReq{
			SignName:      g.Cfg("sms").MustGet(ctx, "template.login.signName").String(),
			TemplateCode:  g.Cfg("sms").MustGet(ctx, "template.login.templateCode").String(),
			TemplateParam: fmt.Sprintf(`{"code":"%s"}`, in.Code),
		},
	}

	key := fmt.Sprintf("sms:verify:%s:%s", in.Phone, in.SmsKey)

	if !utility.IsDemo(ctx) {
		exists, errExists := g.Redis().Exists(ctx, key)
		if errExists != nil {
			g.Log().Errorf(ctx, "SMS: %+v send err: %v", req, errExists)
			return gerror.NewCode(code.SmsSendFail)
		}
		if exists > 0 {
			return gerror.NewCode(code.SmsHasSend)
		}
	}

	errSetEX := g.Redis().SetEX(ctx, key, in.Code, timeOut*60)
	if errSetEX != nil {
		return gerror.NewCode(code.SmsSendFail)
	}

	errSend := s.Send(ctx, req)
	if errSend != nil {
		g.Log().Errorf(ctx, "SMS: %+v send err: %v", req, errSend)

		if _, errDel := g.Redis().Del(ctx, key); errDel != nil {
			g.Log().Errorf(ctx, "SMS: %+v send err: %v", req, errDel)
		}
		return gerror.NewCode(code.SmsSendFail)
	}

	_ = g.Redis().SetEX(ctx, key, in.Code, timeOut*60)
	if utility.IsDemo(ctx) {
		return gerror.NewCodef(code.SmsSendFail, "演示环境，不发送短信，验证码为：%s", in.Code)
	}

	return nil
}

// SendPwd 发送密码
func (s *sSms) SendPwd(ctx context.Context, in *model.SmsPwdInput) error {
	req := &model.SmsSendInput{
		Phone:       in.Phone,
		CountryCode: in.CountryCode,
		Req: model.SmsReq{
			SignName:      g.Cfg("sms").MustGet(ctx, "template.pwd.signName").String(),
			TemplateCode:  g.Cfg("sms").MustGet(ctx, "template.pwd.templateCode").String(),
			TemplateParam: fmt.Sprintf(`{"account":"%s","pwd":"%s"}`, in.AccountName, in.Pwd),
		},
	}

	return s.Send(ctx, req)
}

// SendCertAudit 发送入驻审核结果
func (s *sSms) SendCertAudit(ctx context.Context, in *model.SmsCertAuditInput) error {
	smsReq := model.SmsReq{
		SignName:     g.Cfg("sms").MustGet(ctx, "template.certSuccess.signName").String(),
		TemplateCode: g.Cfg("sms").MustGet(ctx, "template.certSuccess.templateCode").String(),
		TemplateParam: fmt.Sprintf(
			`{"account":"%s","store":"%s"}`,
			in.AccountName,
			in.StoreName,
		),
	}

	if in.StoreType == consts.StoreTypeSeller {
		if !in.IsSuccess {
			smsReq.SignName = g.Cfg("sms").MustGet(ctx, "template.certFail.signName").String()
			smsReq.TemplateCode = g.Cfg("sms").MustGet(ctx, "template.certFail.templateCode").String()
		}
	} else {
		smsReq.TemplateParam = fmt.Sprintf(`{"account":"%s"}`, in.AccountName)
		if in.IsSuccess {
			smsReq.SignName = g.Cfg("sms").MustGet(ctx, "template.certBuyerSuccess.signName").String()
			smsReq.TemplateCode = g.Cfg("sms").MustGet(ctx, "template.certBuyerSuccess.templateCode").String()
		} else {
			smsReq.SignName = g.Cfg("sms").MustGet(ctx, "template.certBuyerFail.signName").String()
			smsReq.TemplateCode = g.Cfg("sms").MustGet(ctx, "template.certBuyerFail.templateCode").String()
		}
	}
	req := &model.SmsSendInput{
		Phone:       in.Phone,
		CountryCode: in.CountryCode,
		Req:         smsReq,
	}

	return s.Send(ctx, req)
}
func init() {
	service.RegisterSms(New())
}

func New() *sSms {
	return &sSms{}
}

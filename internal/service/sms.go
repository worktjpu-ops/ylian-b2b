package service

import (
	"context"

	"yinglianai.com/internal/model"
)

type (
	ISms interface {
		Send(ctx context.Context, in *model.SmsSendInput) error
		SendCode(ctx context.Context, in *model.SmsCodeInput) error
		SendPwd(ctx context.Context, in *model.SmsPwdInput) error
		// SendCertAudit 发送入驻审核结果
		SendCertAudit(ctx context.Context, in *model.SmsCertAuditInput) error
	}
)

var (
	localSms ISms
)

func Sms() ISms {
	if localSms == nil {
		panic("implement not found for interface ISms, forgot register?")
	}
	return localSms
}

func RegisterSms(i ISms) {
	localSms = i
}

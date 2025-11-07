package model

type SmsReq struct {
	SignName      string
	TemplateCode  string
	TemplateParam string
}

type SmsSendInput struct {
	Phone       string
	CountryCode string
	Req         SmsReq
}

// SmsCodeInput Sms
type SmsCodeInput struct {
	Phone       string
	CountryCode string
	Code        string
	SmsKey      string
}

// SmsVerifyInput Sms
type SmsVerifyInput struct {
	Phone       string
	CountryCode string
	Code        string
	SmsKey      string
}

// SmsPwdInput 发送账号和密码
type SmsPwdInput struct {
	Phone       string
	CountryCode string
	AccountName string
	Pwd         string
}

type SmsCertAuditInput struct {
	Phone       string
	CountryCode string
	AccountName string
	StoreName   string
	StoreType   StoreTypeEnum
	IsSuccess   bool
}

// SmsSendOutput 短信输出
type SmsSendOutput struct {
}

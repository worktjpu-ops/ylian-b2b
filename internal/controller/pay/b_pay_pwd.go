package pay

import (
	"context"

	"yinglianai.com/api/pay"
	"yinglianai.com/internal/consts"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/service"
)

var (
	BuyerPayPwd = cBuyerPayPwd{}
)

type cBuyerPayPwd struct{}

func (c *cBuyerPayPwd) AddPayPasswd(ctx context.Context, req *pay.BuyerAddPayPwdReq) (res *pay.BuyerAddPayPwdRes, err error) {
	errVerify := service.Captcha().VerifySmsCode(ctx, &model.SmsVerifyInput{
		Phone:       req.Phone,
		CountryCode: req.CountryCode,
		Code:        req.Sms,
		SmsKey:      consts.SmsKeyPwdPassword,
	})
	if errVerify != nil {
		return res, errVerify
	}

	// 获取登录用户ID
	storeId := service.BizCtx().GetStoreId(ctx)

	err = service.StorePay().AddPayPassword(ctx, req.OldPassword, req.Password, storeId)

	if err != nil {
		return nil, err
	}

	return &pay.BuyerAddPayPwdRes{}, nil
}

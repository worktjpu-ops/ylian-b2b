package account

import (
	"context"

	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/api/account"
	"yinglianai.com/internal/consts"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/service"
)

// BuyerRegister 用户控制器管理对象
var BuyerRegister = new(cBuyerRegister)

type cBuyerRegister struct{}

// Register 系统注册
func (c *cBuyerRegister) Register(ctx context.Context, req *account.BuyerRegisterReq) (out account.LoginRes, err error) {
	errVerify := service.Captcha().VerifySmsCode(ctx, &model.SmsVerifyInput{
		Phone:       req.Phone,
		CountryCode: req.CountryCode,
		Code:        req.Sms,
		SmsKey:      consts.SmsKeyRegister,
	})
	if errVerify != nil {
		return account.LoginRes{}, errVerify
	}

	input := &model.StoreRegisterInput{}

	if errScan := gconv.Struct(req, input); errScan != nil {
		return account.LoginRes{}, errScan
	}
	input.UserType = consts.UserTypeBuyer
	// 系统登录
	userId, errDoRegister := service.Register().StoreRegister(ctx, input)

	if errDoRegister != nil {
		return out, errDoRegister
	}

	res, errLogin := service.Login().LoginById(ctx, userId)
	if errLogin != nil {
		return out, errLogin
	}

	if errScan := gconv.Struct(res, &out); errScan != nil {
		return account.LoginRes{}, errScan
	}

	return
}

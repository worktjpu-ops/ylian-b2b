package account

import (
	"context"

	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/api/account"
	"yinglianai.com/internal/consts"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/service"
)

// SellerRegister 用户控制器管理对象
var SellerRegister = new(cSellerRegister)

type cSellerRegister struct{}

// Register 系统注册
func (c *cSellerRegister) Register(ctx context.Context, req *account.SellerRegisterReq) (out account.LoginRes, err error) {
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

	input.UserType = consts.UserTypeSeller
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

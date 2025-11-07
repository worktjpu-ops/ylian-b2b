package account

import (
	"context"
	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/api/account"
	"yinglianai.com/internal/consts"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/service"
)

// YlSellerRegister 用户控制器管理对象
var YlSellerRegister = new(cYlSellerRegister)

type cYlSellerRegister struct{}

// RegisterSeller 系统注册
func (c *cYlSellerRegister) RegisterSeller(ctx context.Context, req *account.YlSellerRegisterReq) (out account.LoginRes, err error) {
	/*errVerify := service.Sms().Verify(ctx, &model.SmsVerifyInput{
		Phone:       req.Phone,
		CountryCode: req.CountryCode,
		Code:        req.Sms,
		SmsKey:      consts.SmsKeyRegister,
	})
	if errVerify != nil {
		return account.LoginRes{}, errVerify
	}*/

	input := &model.StoreRegisterInput{}

	if errScan := gconv.Struct(req, input); errScan != nil {
		return account.LoginRes{}, errScan
	}

	input.UserType = consts.UserTypeSeller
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

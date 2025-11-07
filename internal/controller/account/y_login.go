package account

import (
	"context"

	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/api/account"
	"yinglianai.com/internal/consts"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/packed"
	"yinglianai.com/internal/service"
	"yinglianai.com/utility"
	"yinglianai.com/utility/rsa"
)

// YlAdminLogin 用户控制器管理对象
var YlAdminLogin = new(cYlAdminLogin)

type cYlAdminLogin struct{}

// Login 系统登录
func (c *cYlAdminLogin) Login(ctx context.Context, req *account.YlAdminLoginReq) (out account.LoginRes, err error) {
	//if !g.IsEmpty(req.IdKey) && !service.Captcha().VerifyAndClear(g.RequestFromCtx(ctx), req.IdKey, req.Captcha) {
	//	return out, gerror.NewCode(gcode.CodeBusinessValidationFailed, "请输入正确的验证码")
	//}

	//密码是否加密
	if req.Encrypt {
		decrypt, errDecrypt := rsa.ParesPKCS1Ciphertext(packed.LoginRSA(), req.Password)

		if errDecrypt != nil {
			return out, errDecrypt
		}

		req.Password = string(decrypt)
	}

	if err := service.LoginCheck().IsLock(ctx, consts.UserTypeAdmin, req.UserName); err != nil {
		return out, err
	}
	// 系统登录
	res, errSrv := service.Login().DoLoginByPwd(ctx, &model.LoginInput{
		UserAccount: req.UserName,
		Password:    req.Password,
		UserType:    consts.UserTypeAdmin,
	})

	if errSrv != nil {
		service.LoginCheck().Fail(ctx, consts.UserTypeAdmin, req.UserName)
		return out, errSrv
	}

	if errScan := gconv.Struct(res, &out); errScan != nil {
		service.LoginCheck().Fail(ctx, consts.UserTypeAdmin, req.UserName)
		return account.LoginRes{}, errScan
	}
	service.LoginCheck().Success(ctx, consts.UserTypeAdmin, req.UserName)

	return
}

// LoginSms 系统登录
func (c *cYlAdminLogin) LoginSms(ctx context.Context, req *account.YlLoginSmsReq) (out account.LoginRes, err error) {
	errVerify := service.Captcha().VerifySmsCode(ctx, &model.SmsVerifyInput{
		Phone:       req.UserName,
		CountryCode: req.CountryCode,
		Code:        req.Sms,
		SmsKey:      consts.SmsKeyLogin,
	})
	if errVerify != nil {
		return out, errVerify
	}

	if err := service.LoginCheck().IsLock(ctx, consts.UserTypeAdmin, req.UserName); err != nil {
		return out, err
	}
	// 系统登录
	res, errSrv := service.Login().DoLoginRegisterBySms(ctx, &model.LoginSmsInput{
		UserAccount: req.UserName,
		CountryCode: req.CountryCode,
		Sms:         req.Sms,
		UserType:    consts.UserTypeAdmin,
	})

	if errSrv != nil {
		service.LoginCheck().Fail(ctx, consts.UserTypeAdmin, req.UserName)
		return out, errSrv
	}

	if errScan := gconv.Struct(res, &out); errScan != nil {
		service.LoginCheck().Fail(ctx, consts.UserTypeAdmin, req.UserName)
		return account.LoginRes{}, errScan
	}

	service.LoginCheck().Success(ctx, consts.UserTypeAdmin, req.UserName)
	return
}

// Logout 退出登录
func (c *cYlAdminLogin) Logout(ctx context.Context, req *account.BuyerLogoutReq) (out account.BuyerLogoutRes, err error) {

	return
}

// Sms 系统登录
func (c *cYlAdminLogin) Sms(ctx context.Context, req *account.YlSmsReq) (out account.SellerSmsRes, err error) {
	verifyCode := gconv.String(utility.GenerateRandomNumbers(4))

	// todo 控制发送频率，记录发送信息，防止恶意发送
	err = service.Sms().SendCode(ctx, &model.SmsCodeInput{
		Phone:       req.Phone,
		CountryCode: req.CountryCode,
		Code:        verifyCode,
		SmsKey:      req.SmsKey,
	})
	if err != nil {
		return
	}

	return
}

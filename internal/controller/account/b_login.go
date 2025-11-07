package account

import (
	"context"
	"net/http"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/api/account"
	"yinglianai.com/internal/consts"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/packed"
	"yinglianai.com/internal/service"
	"yinglianai.com/utility"
	"yinglianai.com/utility/code"
	"yinglianai.com/utility/rsa"
)

// BuyerLogin 用户控制器管理对象
var BuyerLogin = new(cBuyerLogin)

type cBuyerLogin struct{}

// Login 系统登录
func (c *cBuyerLogin) Login(ctx context.Context, req *account.BuyerLoginReq) (out account.LoginRes, err error) {
	if !g.IsEmpty(req.IdKey) && !service.Captcha().VerifyAndClear(g.RequestFromCtx(ctx), req.IdKey, req.Captcha) {
		return out, gerror.NewCode(gcode.CodeBusinessValidationFailed, "请输入正确的验证码")
	}

	//密码是否加密
	if req.Encrypt {
		decrypt, errDecrypt := rsa.ParesPKCS1Ciphertext(packed.LoginRSA(), req.Password)

		if errDecrypt != nil {
			return out, errDecrypt
		}

		req.Password = string(decrypt)
	}

	if err := service.LoginCheck().IsLock(ctx, consts.UserTypeBuyer, req.UserName); err != nil {
		return out, err
	}
	if req.WxCode != "" {
		login, err := service.MiniProgram().Login(ctx, req.WxCode)
		if err != nil {
			g.Log().Warningf(ctx, "mini program login err: %s", err.Error())
			return out, gerror.NewCode(code.LoginFail)
		}
		ctx = context.WithValue(context.WithValue(ctx, consts.ContextWechatOpenId, login.OpenID), consts.ContextWechatSessionKey, login.SessionKey)
	}
	// 系统登录
	res, errSrv := service.Login().DoLoginByPwd(ctx, &model.LoginInput{
		UserAccount: req.UserName,
		Password:    req.Password,
		UserType:    consts.UserTypeBuyer,
	})

	if errSrv != nil {
		service.LoginCheck().Fail(ctx, consts.UserTypeBuyer, req.UserName)
		return out, errSrv
	}

	if errScan := gconv.Struct(res, &out); errScan != nil {
		service.LoginCheck().Fail(ctx, consts.UserTypeBuyer, req.UserName)
		return account.LoginRes{}, errScan
	}
	service.LoginCheck().Success(ctx, consts.UserTypeBuyer, req.UserName)

	return
}

// LoginSms 系统登录
func (c *cBuyerLogin) LoginSms(ctx context.Context, req *account.BuyerLoginSmsReq) (out account.LoginRes, err error) {
	errVerify := service.Captcha().VerifySmsCode(ctx, &model.SmsVerifyInput{
		Phone:       req.UserName,
		CountryCode: req.CountryCode,
		Code:        req.Sms,
		SmsKey:      consts.SmsKeyLogin,
	})
	if errVerify != nil {
		return out, errVerify
	}

	if err := service.LoginCheck().IsLock(ctx, consts.UserTypeBuyer, req.UserName); err != nil {
		return out, err
	}
	if req.WxCode != "" {
		login, err := service.MiniProgram().Login(ctx, req.WxCode)
		if err != nil {
			g.Log().Warningf(ctx, "mini program login err: %s", err.Error())
			return out, gerror.NewCode(code.LoginFail)
		}
		ctx = context.WithValue(context.WithValue(ctx, consts.ContextWechatOpenId, login.OpenID), consts.ContextWechatSessionKey, login.SessionKey)
	}
	// 系统登录
	res, errSrv := service.Login().DoLoginRegisterBySms(ctx, &model.LoginSmsInput{
		UserAccount: req.UserName,
		CountryCode: req.CountryCode,
		Sms:         req.Sms,
		UserType:    consts.UserTypeBuyer,
	})

	if errSrv != nil {
		service.LoginCheck().Fail(ctx, consts.UserTypeBuyer, req.UserName)
		return out, errSrv
	}

	if errScan := gconv.Struct(res, &out); errScan != nil {
		service.LoginCheck().Fail(ctx, consts.UserTypeBuyer, req.UserName)
		return account.LoginRes{}, errScan
	}

	service.LoginCheck().Success(ctx, consts.UserTypeBuyer, req.UserName)
	return
}

// Logout 退出登录
func (c *cBuyerLogin) Logout(ctx context.Context, req *account.BuyerLogoutReq) (out account.BuyerLogoutRes, err error) {

	return
}

// Sms 系统登录
func (c *cBuyerLogin) Sms(ctx context.Context, req *account.BuyerSmsReq) (out account.BuyerSmsRes, err error) {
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

// Protocol 隐私政策
func (c *cBuyerLogin) Protocol(ctx context.Context, req *account.BuyerLoginPolicyReq) (res account.BuyerLoginPolicyRes, err error) {
	res = account.BuyerLoginPolicyRes{}
	// todo 协议校验
	if req.DocumentType == "store" {
		storeDescription, _ := service.ConfigBase().Get(ctx, "open_store_description")
		if storeDescription != nil {
			res.Document = storeDescription.ConfigValue
		}
	} else {
		configBase, _ := service.ConfigBase().Get(ctx, req.ProtocolsKey)
		if configBase != nil {
			res.Document = configBase.ConfigValue
		}
	}

	return res, nil
}

// RefreshToken 刷新 token
func (c *cBuyerLogin) RefreshToken(ctx context.Context, req *account.BuyerLoginRefreshTokenReq) (res *account.BuyerLoginRefreshTokenRes, err error) {
	claim, err := utility.ParseRefreshToken(ctx, req.RefreshToken)
	r := g.RequestFromCtx(ctx)
	if err != nil {
		r.Response.WriteHeader(http.StatusForbidden)
		r.SetError(gerror.NewCode(code.AuthTokenExpire))
		return
	}
	out, err := service.Login().LoginById(ctx, claim.UserId)
	if err != nil {
		return nil, err
	}
	_ = gconv.Struct(out, &res)
	return
}

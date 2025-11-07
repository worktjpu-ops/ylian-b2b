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
	"yinglianai.com/internal/dao/global"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/packed"
	"yinglianai.com/internal/service"
	"yinglianai.com/utility"
	"yinglianai.com/utility/code"
	"yinglianai.com/utility/rsa"
)

// SellerLogin 用户控制器管理对象
var SellerLogin = new(cSellerLogin)

type cSellerLogin struct{}

// Login 系统登录
func (c *cSellerLogin) Login(ctx context.Context, req *account.SellerLoginReq) (out account.LoginRes, err error) {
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

	if err := service.LoginCheck().IsLock(ctx, consts.UserTypeSeller, req.UserName); err != nil {
		return out, err
	}
	// 系统登录
	res, errSrv := service.Login().DoLoginByPwd(ctx, &model.LoginInput{
		UserAccount: req.UserName,
		Password:    req.Password,
		UserType:    consts.UserTypeSeller,
	})

	if errSrv != nil {
		service.LoginCheck().Fail(ctx, consts.UserTypeSeller, req.UserName)
		return out, errSrv
	}

	if errScan := gconv.Struct(res, &out); errScan != nil {
		service.LoginCheck().Fail(ctx, consts.UserTypeSeller, req.UserName)
		return account.LoginRes{}, errScan
	}
	service.LoginCheck().Success(ctx, consts.UserTypeSeller, req.UserName)

	return
}

// LoginSms 系统登录
func (c *cSellerLogin) LoginSms(ctx context.Context, req *account.SellerLoginSmsReq) (out account.LoginRes, err error) {
	errVerify := service.Captcha().VerifySmsCode(ctx, &model.SmsVerifyInput{
		Phone:       req.UserName,
		CountryCode: req.CountryCode,
		Code:        req.Sms,
		SmsKey:      consts.SmsKeyLogin,
	})
	if errVerify != nil {
		return out, errVerify
	}

	if err := service.LoginCheck().IsLock(ctx, consts.UserTypeSeller, req.UserName); err != nil {
		return out, err
	}
	// 系统登录
	res, errSrv := service.Login().DoLoginRegisterBySms(ctx, &model.LoginSmsInput{
		UserAccount: req.UserName,
		CountryCode: req.CountryCode,
		Sms:         req.Sms,
		UserType:    consts.UserTypeSeller,
	})

	if errSrv != nil {
		service.LoginCheck().Fail(ctx, consts.UserTypeSeller, req.UserName)
		return out, errSrv
	}

	if errScan := gconv.Struct(res, &out); errScan != nil {
		service.LoginCheck().Fail(ctx, consts.UserTypeSeller, req.UserName)
		return account.LoginRes{}, errScan
	}

	service.LoginCheck().Success(ctx, consts.UserTypeSeller, req.UserName)
	return
}

// Logout 退出登录
func (c *cSellerLogin) Logout(ctx context.Context, req *account.SellerLogoutReq) (out account.SellerLogoutRes, err error) {

	return
}

// Sms 系统登录
func (c *cSellerLogin) Sms(ctx context.Context, req *account.SellerSmsReq) (out account.SellerSmsRes, err error) {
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
func (c *cSellerLogin) Protocol(ctx context.Context, req *account.SellerLoginPolicyReq) (res account.SellerLoginPolicyRes, err error) {
	res = account.SellerLoginPolicyRes{}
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
func (c *cSellerLogin) RefreshToken(ctx context.Context, req *account.SellerLoginRefreshTokenReq) (res *account.SellerLoginRefreshTokenRes, err error) {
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
func (c *cSellerLogin) SSO(ctx context.Context, req *account.SellerRedirectMReq) (res *account.BuyerSmsRes, err error) {
	claim, err := utility.ParseRefreshToken(ctx, req.RefreshToken)
	r := g.RequestFromCtx(ctx)
	if err != nil {
		r.Response.WriteHeader(http.StatusForbidden)
		r.SetError(gerror.NewCode(code.AuthTokenExpire))
		r.Exit()
		return
	}
	out, err := service.Login().LoginById(ctx, claim.UserId)
	if err != nil {
		return nil, err
	}
	_ = gconv.Struct(out, &res)

	r.Response.ClearBuffer()
	_, _ = r.Response.WriteString(`<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <title>Redirect</title>
</head>
<body>
</body>
<script>localStorage.setItem("auth", '{"token": ` + gconv.String(out) + `}');location.href=location.origin+'/#/pages/seller/entryInfo'</script>
</html>`)
	r.Exit()
	return
}

func (c *cSellerLogin) Redirect(ctx context.Context, req *account.SellerRedirectReq) (res *account.BuyerSmsRes, err error) {
	claim, err := utility.ParseRefreshToken(ctx, req.RefreshToken)
	r := g.RequestFromCtx(ctx)
	if err != nil {
		r.Response.WriteHeader(http.StatusForbidden)
		r.SetError(gerror.NewCode(code.AuthTokenExpire))
		r.Exit()
		return
	}
	out, err := service.Login().LoginById(ctx, claim.UserId)
	if err != nil {
		return nil, err
	}
	_ = gconv.Struct(out, &res)

	r.Response.ClearBuffer()
	u := *r.URL
	u.Host = global.SellerDomain
	u.Path = "/s/v1/account/redirect/mobile"
	r.Response.RedirectTo(u.String())
	r.Exit()
	return
}

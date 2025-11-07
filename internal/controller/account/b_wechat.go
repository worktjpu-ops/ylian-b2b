package account

import (
	"context"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/util/grand"
	"yinglianai.com/api/account"
	"yinglianai.com/internal/consts"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/service"
	"yinglianai.com/utility/code"
)

// LoginWechat 系统登录
func (c *cBuyerLogin) LoginWechat(ctx context.Context, req *account.BuyerLoginWechatReq) (out account.BuyerLoginWechatRes, err error) {
	wechat, err := service.Login().LoginByWechat(ctx, &model.LoginByWechatInput{Code: req.Code, UserType: consts.UserTypeBuyer})
	if err != nil {
		return account.BuyerLoginWechatRes{}, err
	}
	return account.BuyerLoginWechatRes(wechat), nil
}

// LoginWechatPhoneNumber 授权注册
func (c *cBuyerLogin) LoginWechatPhoneNumber(ctx context.Context, req *account.BuyerLoginWechatPhoneNumberReq) (out *account.BuyerLoginWechatPhoneNumberRes, err error) {
	mini, err := service.MiniProgram().Login(ctx, req.Code)
	if err != nil {
		g.Log().Warningf(ctx, "mini program login err: %s", err.Error())
		return nil, gerror.NewCode(code.LoginFail)
	}
	ctx = context.WithValue(context.WithValue(ctx, consts.ContextWechatOpenId, mini.OpenID), consts.ContextWechatSessionKey, mini.SessionKey)
	number, err := service.MiniProgram().GetPhoneNumber(ctx, req.PhoneCode)
	if err != nil {
		g.Log().Warningf(ctx, "LoginWechatPhoneNumber %d", err)
		return nil, gerror.New("获取微信信息失败")
	}
	user, errGetByAccount := service.UserBase().GetByAccount(ctx, number.PurePhoneNumber, consts.UserTypeBuyer)

	if errGetByAccount != nil {
		return out, gerror.NewCode(code.LoginSmsFailed)
	}
	if user == nil {
		pwd := grand.Letters(4) + grand.Digits(4)
		r := &model.RegisterInput{
			Phone:       number.PurePhoneNumber,
			Sms:         "",
			CountryCode: number.CountryCode,
			Password:    pwd,
			UserType:    consts.UserTypeBuyer,
		}
		_, errReg := service.Register().DoRegister(ctx, r)
		if errReg != nil {
			return out, gerror.NewCode(code.RegisterFail)
		}
		user, errGetByAccount = service.UserBase().GetByAccount(ctx, number.PurePhoneNumber, consts.UserTypeBuyer)
		if errGetByAccount != nil {
			return out, gerror.NewCode(code.LoginSmsFailed)
		}
		err = service.Sms().SendPwd(ctx, &model.SmsPwdInput{
			Phone:       r.Phone,
			CountryCode: number.CountryCode,
			AccountName: r.Phone,
			Pwd:         r.Password,
		})
		if err != nil {
			g.Log().Error(ctx, err)
		}
	}

	login, err := service.Login().Login(ctx, user)
	if err != nil {
		return nil, err
	}

	return (*account.BuyerLoginWechatPhoneNumberRes)(&login), nil
}

func (c *cBuyerUser) BindWechat(ctx context.Context, req *account.BuyerWechatBindOpenIdReq) (res *account.BuyerWechatBindOpenIdRes, err error) {
	user := service.BizCtx().GetUser(ctx)
	err = service.User().WechatBind(ctx, &model.UserWechatBindInput{
		UserId:   user.UserId,
		UserType: user.UserType,
		Code:     req.Code,
	})
	return &account.BuyerWechatBindOpenIdRes{}, err
}

func (c *cBuyerUser) UnbindWechat(ctx context.Context, _ *account.BuyerWechatUnbindOpenIdReq) (res *account.BuyerWechatUnbindOpenIdRes, err error) {
	user := service.BizCtx().GetUser(ctx)
	if user.OpenId == "" {
		return
	}
	err = service.User().WechatUnbind(ctx, &model.UserWechatUnbindInput{
		UserId:   user.UserId,
		UserType: user.UserType,
		OpenId:   user.OpenId,
	})
	return &account.BuyerWechatUnbindOpenIdRes{}, err
}

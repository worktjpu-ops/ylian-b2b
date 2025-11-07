package account

import (
	"context"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/text/gstr"
	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/api/account"
	"yinglianai.com/internal/consts"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/service"
)

var (
	AdminUser = cAdminUser{}
)

type cAdminUser struct{}

func (c *cAdminUser) MyInfo(ctx context.Context, _ *account.AdminMyInfoReq) (res *account.AdminMyInfoRes, err error) {
	user := service.BizCtx().GetUser(ctx)
	info, err := service.UserInfo().Get(ctx, user.UserId)
	if err != nil {
		return nil, err
	}
	return &account.AdminMyInfoRes{
		UserInfo:    *info,
		StoreId:     user.StoreId,
		Permissions: service.BizCtx().GetPermissions(ctx),
		Roles:       user.Roles,
	}, err
}

// BindMobileOne 绑定手机号
func (c *cAdminUser) BindMobileOne(ctx context.Context, req *account.YlBindMobileOneReq) (res *account.SellerBindMobileOneRes, err error) {
	// 验证手机号格式
	errVerify := service.Captcha().VerifySmsCode(ctx, &model.SmsVerifyInput{
		Phone:       req.Phone,
		CountryCode: req.CountryCode,
		Code:        req.Sms,
		SmsKey:      consts.SmsKeyModifyMobile,
	})
	if errVerify != nil {
		return nil, errVerify
	}
	return res, nil
}

// BindMobile 绑定手机号
func (c *cAdminUser) BindMobile(ctx context.Context, req *account.YlBindMobileReq) (res *account.SellerBindMobileRes, err error) {
	errVerify2 := service.Captcha().VerifySmsCode(ctx, &model.SmsVerifyInput{
		Phone:       req.NewPhone,
		CountryCode: req.NewCountryCode,
		Code:        req.NewSms,
		SmsKey:      consts.SmsKeyModifyMobile,
	})
	if errVerify2 != nil {
		return nil, errVerify2
	}
	if req.Phone == req.NewPhone {
		return nil, gerror.New("新手机号不能与旧手机号相同")
	}
	userBase, errUserBase := service.UserBase().GetByAccount(ctx, req.Phone, consts.UserTypeSeller)
	if errUserBase != nil || userBase == nil {
		g.Log().Error(ctx, "用户不存在", errUserBase, userBase)
		return nil, gerror.New("用户不存在")
	}
	// 获取当前登录用户
	if userBase.UserId != service.BizCtx().GetUserId(ctx) {
		return nil, gerror.Newf("该手机号：%s，不是当前用户手机号", req.Phone)
	}
	// 绑定手机号
	loginRes, errReBindMobile := service.User().ReBindMobile(ctx, userBase, req.NewCountryCode, req.NewPhone)
	if errReBindMobile != nil {
		return res, errReBindMobile
	}

	if errScan := gconv.Struct(loginRes, &res); errScan != nil {
		return nil, errScan
	}

	return res, nil
}

// ChangePassword 修改密码
func (c *cAdminUser) ChangePassword(ctx context.Context, req *account.YlChangePasswordReq) (res *account.SellerChangePasswordRes, err error) {
	errVerify := service.Captcha().VerifySmsCode(ctx, &model.SmsVerifyInput{
		Phone:       req.Phone,
		CountryCode: req.CountryCode,
		Code:        req.Sms,
		SmsKey:      consts.SmsKeyModifyPassword,
	})
	if errVerify != nil {
		return nil, errVerify
	}

	if gstr.Trim(req.Password) == "" {
		return nil, gerror.NewCode(gcode.CodeBusinessValidationFailed, "密码有误")
	}

	user := service.BizCtx().GetUser(ctx)
	if user == nil {
		return nil, gerror.NewCode(gcode.CodeBusinessValidationFailed, "用户未登录")
	}

	if _, err := service.Login().DoResetPasswd(ctx, user.UserId, req.Password); err != nil {
		return nil, gerror.NewCode(gcode.CodeInternalError, "修改密码失败")
	}

	return &account.SellerChangePasswordRes{}, nil
}

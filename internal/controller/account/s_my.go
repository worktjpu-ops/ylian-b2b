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
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/service"
)

var (
	SellerUser = cSellerUser{}
)

type cSellerUser struct{}

func (c *cSellerUser) Permission(ctx context.Context, req *account.SellerPermissionReq) (res *account.SellerPermissionRes, err error) {

	result, errSrv := service.User().GetPermissions(ctx)
	if errSrv != nil {
		return nil, errSrv
	}

	res = (*account.SellerPermissionRes)(&result)

	return res, err
}

func (c *cSellerUser) MyInfo(ctx context.Context, req *account.SellerMyInfoReq) (res *account.SellerMyInfoRes, err error) {

	result, errSrv := service.User().MyInfo(ctx)
	if errSrv != nil {
		return nil, errSrv
	}
	if errScan := gconv.Scan(result, &res); errScan != nil {
		return nil, errScan
	}

	return res, err
}
func (c *cSellerUser) MyStat(ctx context.Context, _ *account.SellerMyStatReq) (res *account.SellerMyStatRes, err error) {
	result, errSrv := service.User().SellerMyStat(ctx)
	if errSrv != nil {
		return nil, errSrv
	}
	return (*account.SellerMyStatRes)(result), err
}

// EditUser 修改用户信息
func (c *cSellerUser) EditUser(ctx context.Context, req *account.SellerUserEditReq) (res *account.SellerUserEditRes, err error) {
	// 将请求参数转换为数据对象
	userInfo := do.UserInfo{}

	if errScan := gconv.Struct(req, &userInfo); errScan != nil {
		return nil, errScan
	}
	userInfo.UserId = service.BizCtx().GetUserId(ctx)
	// 调用编辑用户信息的服务方法
	_, errSrv := service.User().UserEdit(ctx, &userInfo)
	if errSrv != nil {
		return nil, errSrv
	}

	return res, err
}

// BindMobileOne 绑定手机号
func (c *cSellerUser) BindMobileOne(ctx context.Context, req *account.SellerBindMobileOneReq) (res *account.SellerBindMobileOneRes, err error) {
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
func (c *cSellerUser) BindMobile(ctx context.Context, req *account.SellerBindMobileReq) (res *account.SellerBindMobileRes, err error) {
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
func (c *cSellerUser) ChangePassword(ctx context.Context, req *account.SellerChangePasswordReq) (res *account.SellerChangePasswordRes, err error) {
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

// SaveCertificate 实名认证
func (c *cSellerUser) SaveCertificate(ctx context.Context, req *account.SellerCertificateReq) (res *account.SellerCertificateRes, err error) {
	res = &account.SellerCertificateRes{}

	// 将请求参数转换为数据对象
	userInfo := &do.UserInfo{}
	gconv.Struct(req, userInfo)

	userInfo.UserId = service.BizCtx().GetUserId(ctx)
	userInfo.UserIsAuthentication = consts.USER_CERTIFICATION_VERIFY

	// 调用编辑用户信息的服务方法
	success, err := service.User().SaveCertificate(ctx, userInfo)
	if err != nil {
		return res, err
	}

	// 根据编辑结果返回对应的响应
	if success {
		return res, err
	} else {
		return res, gerror.New("操作失败")
	}
}

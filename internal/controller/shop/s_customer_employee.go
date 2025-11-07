package shop

import (
	"context"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/text/gstr"
	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/api/shop"
	"yinglianai.com/internal/consts"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/service"
)

var (
	SellerCustomerEmployee = cSellerCustomerEmployee{}
)

type cSellerCustomerEmployee struct{}

// List 员工列表
func (c *cSellerCustomerEmployee) List(ctx context.Context, req *shop.SellerCustomerEmployeeListReq) (res *shop.SellerCustomerEmployeeListRes, err error) {
	input := model.MyEmployeeListInput{}
	if err := gconv.Scan(req, &input); err != nil {
		return nil, err
	}

	var result, errSrv = service.StoreEmployee().GetMyEmployeeList(ctx, &input)

	if errSrv != nil {
		return nil, errSrv
	}

	res = (*shop.SellerCustomerEmployeeListRes)(result)

	return
}

// BindMobileOne 绑定手机号
func (c *cSellerCustomerEmployee) BindMobileOne(ctx context.Context, req *shop.SellerCustomerBindMobileOneReq) (res *shop.SellerCustomerBindMobileOneRes, err error) {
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
func (c *cSellerCustomerEmployee) BindMobile(ctx context.Context, req *shop.SellerCustomerBindMobileReq) (res *shop.SellerCustomerBindMobileRes, err error) {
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
	userBase, errUserBase := service.UserBase().GetByAccount(ctx, req.Phone, consts.UserTypeBuyer)
	if errUserBase != nil || userBase == nil {
		g.Log().Error(ctx, "用户不存在", errUserBase, userBase)
		return nil, gerror.New("用户不存在")
	}
	userBase2, errUserBase2 := service.UserBase().GetByAccount(ctx, req.NewPhone, consts.UserTypeBuyer)
	if errUserBase2 != nil {
		return nil, errUserBase2
	}
	if userBase2 != nil {
		return nil, gerror.New("新手机号已被绑定")
	}

	// 是否是客户
	n, err := dao.StoreCustomer.Count(ctx, &do.StoreCustomerListInput{
		Where: do.StoreCustomer{StoreId: service.BizCtx().GetStoreId(ctx), BuyerStoreId: req.StoreId},
	})
	if err != nil {
		return nil, err
	}
	if n == 0 {
		return nil, gerror.New("当前采购商不是我的客户")
	}
	// 是否是客户的员工
	n, err = dao.StoreEmployee.Count(ctx, &do.StoreEmployeeListInput{
		Where: do.StoreEmployee{
			StoreId: req.StoreId, UserId: userBase.UserId,
		},
	})
	if err != nil {
		return nil, err
	}
	// 获取当前登录用户
	if n == 0 {
		return nil, gerror.Newf("该手机号：%s，不是当前客户的员工", req.Phone)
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
func (c *cSellerCustomerEmployee) ChangePassword(ctx context.Context, req *shop.SellerCustomerChangePasswordReq) (res *shop.SellerCustomerChangePasswordRes, err error) {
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

	// 是否是客户
	n, err := dao.StoreCustomer.Count(ctx, &do.StoreCustomerListInput{
		Where: do.StoreCustomer{StoreId: service.BizCtx().GetStoreId(ctx), BuyerStoreId: req.StoreId},
	})
	if err != nil {
		return nil, err
	}
	if n == 0 {
		return nil, gerror.New("当前采购商不是我的客户")
	}
	// 是否是客户的员工
	n, err = dao.StoreEmployee.Count(ctx, &do.StoreEmployeeListInput{
		Where: do.StoreEmployee{
			StoreId: req.StoreId, UserId: req.UserId,
		},
	})
	if err != nil {
		return nil, err
	}
	if n == 0 {
		return nil, gerror.Newf("该手机号：%s，不是当前客户的员工", req.Phone)
	}

	// 查询账号
	user, err := service.UserInfo().Get(ctx, req.UserId)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, gerror.NewCode(gcode.CodeBusinessValidationFailed, "用户未登录")
	}

	if _, err := service.Login().DoResetPasswd(ctx, user.UserId, req.Password); err != nil {
		return nil, gerror.NewCode(gcode.CodeInternalError, "修改密码失败")
	}

	return &shop.SellerCustomerChangePasswordRes{}, nil
}

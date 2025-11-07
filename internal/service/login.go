package service

import (
	"context"

	"yinglianai.com/internal/model/entity"

	"yinglianai.com/internal/model"
)

type (
	ILogin interface {
		LoginById(ctx context.Context, userId uint) (out model.LoginOutput, err error)
		LoginByWechat(ctx context.Context, in *model.LoginByWechatInput) (out model.LoginOutput, err error)
		Login(ctx context.Context, user *entity.UserBase) (out model.LoginOutput, err error)
		DoLoginByPwd(ctx context.Context, in *model.LoginInput) (out model.LoginOutput, err error)
		DoLoginBySms(ctx context.Context, in *model.LoginSmsInput) (out model.LoginOutput, err error)
		// DoLoginRegisterBySms 登录注册
		DoLoginRegisterBySms(ctx context.Context, in *model.LoginSmsInput) (out model.LoginOutput, err error)

		DoResetPasswd(ctx context.Context, userId uint, password string) (bool, error)
		EncodePassword(ctx context.Context, password, userSalt string) string
		Logout(ctx context.Context) error
	}

	IRegister interface {
		StoreRegister(ctx context.Context, in *model.StoreRegisterInput) (userId uint, err error)
		DoStoreRegister(ctx context.Context, in *model.StoreRegisterInput) (userId, storeId uint, err error)
		DoRegister(ctx context.Context, in *model.RegisterInput) (userId uint, err error)
		// DoBindUserToStore 绑定用户到店铺
		DoBindUserToStore(ctx context.Context, employeeIn *model.EmployeeAddInput, in *model.StoreCreateInput) error
	}

	ILoginCheck interface {
		// IsLock 判断账号是否被锁定
		IsLock(ctx context.Context, pfx model.UserTypeEnum, UserAccount string) error
		// Success 登录成功，清除登录失败次数
		Success(ctx context.Context, pfx model.UserTypeEnum, UserAccount string)
		// Fail 登录失败，记录登录失败次数
		Fail(ctx context.Context, pfx model.UserTypeEnum, UserAccount string)
	}
)

var (
	localLogin      ILogin
	localLoginCheck ILoginCheck
	localRegister   IRegister
)

func Login() ILogin {
	if localLogin == nil {
		panic("implement not found for interface ILogin, forgot register?")
	}
	return localLogin
}

func RegisterLogin(i ILogin) {
	localLogin = i
}

func LoginCheck() ILoginCheck {
	if localLoginCheck == nil {
		panic("implement not found for interface ILoginCheck, forgot register?")
	}
	return localLoginCheck
}

func RegisterLoginCheck(i ILoginCheck) {
	localLoginCheck = i
}

func Register() IRegister {
	if localRegister == nil {
		panic("implement not found for interface IRegister, forgot register?")
	}
	return localRegister
}

func RegisterRegister(i IRegister) {
	localRegister = i
}

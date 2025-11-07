package login

import (
	"context"
	"fmt"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/service"
	"yinglianai.com/utility/code"
)

type sLoginCheck struct{}

func init() {
	service.RegisterLoginCheck(NewLoginCheck())
}

func NewLoginCheck() *sLoginCheck {
	return &sLoginCheck{}
}

// IsLock 判断账号是否被锁定
func (s sLoginCheck) IsLock(ctx context.Context, pfx model.UserTypeEnum, UserAccount string) error {
	maxLoginFailCount := g.Cfg("yinglian").MustGet(ctx, "login.maxLoginFailCount")
	loginFailLockTime := g.Cfg("yinglian").MustGet(ctx, "login.loginFailLockTime")

	key := s.getKey(ctx, pfx, UserAccount)
	g.Log().Debugf(ctx, "LoginCheck IsLock key: %s %d %d", key, maxLoginFailCount.Int(), loginFailLockTime.Int())

	res, err := g.Redis().Get(ctx, key)
	if err != nil {
		g.Log().Errorf(ctx, "LoginCheck IsLock get: %s fail: %v", key, err)
		return nil
	}
	if res.Int() < maxLoginFailCount.Int() {
		return nil
	}
	ttl, errTTL := g.Redis().TTL(ctx, key)
	if errTTL != nil {
		g.Log().Errorf(ctx, "LoginCheck IsLock ttl: %s fail: %v", key, errTTL)
		return nil
	}
	// 如果ttl为-2,0，表示key不存在，不需要处理
	if ttl == -2 || ttl == 0 {
		return nil
	}

	if ttl > 0 {
		return gerror.NewCodef(code.LoginFailedLock, "账号已被锁定，请%d秒后再试", ttl)
	}

	// 如果ttl为-1，表示key不存在，需要设置过期时间
	if ttl == -1 {
		if _, err := g.Redis().Expire(ctx, key, loginFailLockTime.Int64()); err != nil {
			g.Log().Errorf(ctx, "LoginCheck IsLock expire: %s fail: %v", key, err)
		}
	}
	return gerror.NewCodef(code.LoginFailedLock, "账号已被锁定，请%d秒后再试", loginFailLockTime.Int())
}

// Success 登录成功，清除登录失败次数
func (s sLoginCheck) Success(ctx context.Context, pfx model.UserTypeEnum, UserAccount string) {
	key := s.getKey(ctx, pfx, UserAccount)
	for i := 0; i < 3; i++ {
		_, err := g.Redis().Del(ctx, key)
		if err == nil {
			return
		}
		g.Log().Errorf(ctx, "LoginCheck Success del: %s fail: %v", key, err)
	}
}

// Fail 登录失败，记录登录失败次数
func (s sLoginCheck) Fail(ctx context.Context, pfx model.UserTypeEnum, UserAccount string) {
	loginFailLockTime := g.Cfg("yinglian").MustGet(ctx, "login.loginFailLockTime")

	key := s.getKey(ctx, pfx, UserAccount)
	_, err := g.Redis().Incr(ctx, key)
	if err != nil {
		g.Log().Errorf(ctx, "LoginCheck Fail incr: %s fail: %v", key, err)
	}
	_, err = g.Redis().Expire(ctx, key, loginFailLockTime.Int64())
	if err != nil {
		g.Log().Errorf(ctx, "LoginCheck Fail expire: %s fail: %v", key, err)
	}
}

func (s sLoginCheck) getKey(ctx context.Context, pfx model.UserTypeEnum, UserAccount string) string {
	return fmt.Sprintf("login:fail:%s:%s", pfx, UserAccount)
}

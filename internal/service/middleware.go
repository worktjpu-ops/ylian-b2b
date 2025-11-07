// ================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// You can delete these comments if you wish manually maintain this interface file.
// ================================================================================

package service

import (
	"context"

	"github.com/gogf/gf/v2/net/ghttp"
)

type (
	IMiddleware interface {
		// I18N I18N
		I18N(r *ghttp.Request)
		// Ctx injects custom business context variable into context of current request.
		Ctx(r *ghttp.Request)
		// Auth validates the request to allow only signed-in users visit.
		Auth(ctx context.Context) ghttp.HandlerFunc
		// BindShareCode 绑定分享码
		BindShareCode(r *ghttp.Request)
		// CORS allows Cross-origin resource sharing.
		CORS(r *ghttp.Request)
		// NeverDoneCtx
		NeverDoneCtx(r *ghttp.Request)
		// 登录验证中间件
		// MiddlewareHandlerResponse is the default middleware handling handler response object and its error.
		MiddlewareHandlerResponse(r *ghttp.Request)
		MiddlewareErrorHandler(r *ghttp.Request)
		StripUnsafeHeaders(ctx context.Context) ghttp.HandlerFunc
	}

	IMiddlewareIpLimiter interface {
		// Limit ip限流
		Limit(ctx context.Context) ghttp.HandlerFunc
	}
)

var (
	localMiddleware          IMiddleware
	localMiddlewareIpLimiter IMiddlewareIpLimiter
)

func Middleware() IMiddleware {
	if localMiddleware == nil {
		panic("implement not found for interface IMiddleware, forgot register?")
	}
	return localMiddleware
}

func RegisterMiddleware(i IMiddleware) {
	localMiddleware = i
}

func MiddlewareIpLimiter() IMiddlewareIpLimiter {
	if localMiddlewareIpLimiter == nil {
		panic("implement not found for interface IMiddlewareIpLimiter, forgot register?")
	}
	return localMiddlewareIpLimiter
}

func RegisterMiddlewareIpLimiter(i IMiddlewareIpLimiter) {
	localMiddlewareIpLimiter = i
}

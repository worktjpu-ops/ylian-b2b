package middleware

import (
	"context"
	"net/http"
	"time"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/internal/service"
	"yinglianai.com/utility/limiter"
)

type (
	sMiddlewareIpLimiter struct {
		limitMp map[string]*limiter.IpLimiter
	}
)

func init() {
	service.RegisterMiddlewareIpLimiter(NewMiddlewareIpLimiter())
}

func NewMiddlewareIpLimiter() *sMiddlewareIpLimiter {
	return &sMiddlewareIpLimiter{}
}

// Limit ip限流
func (s *sMiddlewareIpLimiter) Limit(ctx context.Context) ghttp.HandlerFunc {

	type LimitCfg struct {
		Url string `json:"url"   v:"required"`
		limiter.IpLimiterOpts
	}

	limitCfgList := make([]LimitCfg, 0)
	si := g.Cfg("req_limit").MustGet(ctx, "limit")

	if err := gconv.Scan(si.Interfaces(), &limitCfgList); err != nil {
		g.Log().Errorf(ctx, "ip limit config scan err:%v", err)
		panic(gerror.New("限流器配置错误"))
	}

	g.Log().Debugf(ctx, "ip limit config:%+v", limitCfgList)

	s.limitMp = make(map[string]*limiter.IpLimiter, len(limitCfgList))
	for i := range limitCfgList {
		if err := g.Validator().Data(limitCfgList[i]).Run(context.Background()); err != nil {
			g.Log().Errorf(ctx, "ip limit config validate err:%v", err)
			panic(gerror.New("限流器配置错误"))
		}

		s.limitMp[limitCfgList[i].Url] = limiter.NewIpLimiter(&limitCfgList[i].IpLimiterOpts)
		s.limitMp[limitCfgList[i].Url].Init(ctx)
	}

	return s.limit
}

// limit ip限流
func (s *sMiddlewareIpLimiter) limit(r *ghttp.Request) {
	url := r.Request.URL.Path
	l, ok := s.limitMp[url]

	if !ok {
		r.Middleware.Next()
		return
	}

	ip := r.GetClientIp()
	err := l.Wait(r.Context(), ip)
	g.Log().Debugf(r.Context(), "IpLimiter url:%s %s %v %v", url, ip, time.Now(), err)
	if err == nil {
		r.Middleware.Next()
		return
	}
	r.Response.WriteHeader(http.StatusTooManyRequests)
	r.SetError(gerror.NewCode(gcode.New(http.StatusTooManyRequests, "服务器繁忙，请稍后重试", nil)))

	return
}

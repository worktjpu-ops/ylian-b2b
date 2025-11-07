package router

import (
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/util/gmode"
)

func init() {
	registerRoute(func(s *ghttp.Server) {
		// HOOK, 开发阶段禁止浏览器缓存,方便调试
		if gmode.IsDevelop() {
			s.BindHookHandler("/*", ghttp.HookBeforeServe, func(r *ghttp.Request) {
				r.Response.Header().Set("Cache-Control", "no-store")
			})
			// 跨域处理
			//s.Use(service.Middleware().CORS)
		}
	})
}

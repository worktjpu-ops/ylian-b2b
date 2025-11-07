package router

import (
	"reflect"
	"regexp"

	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/util/gmeta"
	"yinglianai.com/internal/custom/casbin"
)

func init() {
	registerRoute(func(s *ghttp.Server) {
		// 内部 api ，无需登录即可访问，谨慎使用
		s.Group("/internal", func(group *ghttp.RouterGroup) {
			group.POST("/upgrade/auth", func(r *ghttp.Request) {
				if err := UpdateAuthPolicy(r.Server); err != nil {
					panic(err)
				}
				r.Response.Write("ok")
			})
		})
	})
}

// UpdateAuthPolicy 更新权限策略
func UpdateAuthPolicy(s *ghttp.Server) error {
	policy := make([][]string, 0)
	var re = regexp.MustCompile(`(?m)\{[^\}]+\}`)
	for _, item := range s.GetRoutes() {
		switch item.Type {
		case ghttp.HandlerTypeMiddleware, ghttp.HandlerTypeHook:
			continue
		}
		if item.Handler.Info.IsStrictRoute {
			if item.Handler.Info.Type != nil && item.Handler.Info.Type.NumIn() == 2 {
				var objectReq = reflect.New(item.Handler.Info.Type.In(1))
				if v := gmeta.Get(objectReq, "auth"); !v.IsEmpty() {
					policy = append(policy, []string{v.String(), re.ReplaceAllString(item.Route, "*"), item.Method})
				}
			}
		}
	}
	if len(policy) == 0 {
		return nil
	}
	_, err := casbin.DefaultCasbin().AddPoliciesEx(policy)
	return err
}

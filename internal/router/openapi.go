package router

import (
	"context"
	"strings"

	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/net/goai"
	"github.com/gogf/gf/v2/text/gstr"
	mycasbin "yinglianai.com/internal/custom/casbin"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/packed"
)

func init() {
	registerRoute(enhanceOpenAPIDoc)
}

func enhanceOpenAPIDoc(s *ghttp.Server) {
	s.BindHandler("/api.json", openapiSpec)
	s.BindHandler("/swagger-ui/", func(r *ghttp.Request) {
		r.Response.Write(packed.Swagger())
		r.ExitAll()
	})

	openapi := s.GetOpenApi()
	openapi.Config.CommonResponse = model.DefaultHandlerResponse{}
	openapi.Config.CommonResponseDataField = `Data`
	openapi.Config.IgnorePkgPath = true

	openapi.Info = goai.Info{
		Title:       `颖链智能 API`,
		Description: `颖链智能服务 API. Enjoy 💖`,
	}

	openapi.Security = &goai.SecurityRequirements{{"bearerAuth": []string{}}}
	openapi.Components.SecuritySchemes = goai.SecuritySchemes{
		"bearerAuth": goai.SecuritySchemeRef{
			Value: &goai.SecurityScheme{
				Type:         "http",
				Scheme:       "bearer",
				BearerFormat: "JWT",
			},
		},
		"xAuth": goai.SecuritySchemeRef{
			Value: &goai.SecurityScheme{
				Type: "oauth2",
				Flows: &goai.OAuthFlows{
					Password: &goai.OAuthFlow{
						TokenURL:   "/v1/account/login",
						RefreshURL: "/v1/account/token/refresh",
						Scopes:     map[string]string{"unauthorized": "unauthorized", "a:read": "a"},
					},
				},
			},
		},
	}
}

func genOpenapi(s *ghttp.Server) {
	var (
		ctx     = context.TODO()
		err     error
		methods []string
	)
	for _, item := range s.GetRoutes() {
		switch item.Type {
		case ghttp.HandlerTypeMiddleware, ghttp.HandlerTypeHook:
			continue
		}
		if item.Handler.Info.IsStrictRoute {
			methods = []string{item.Method}
			if gstr.Equal(item.Method, "ALL") {
				methods = ghttp.SupportedMethods()
			}
			for _, method := range methods {
				err = s.GetOpenApi().Add(goai.AddInput{
					Path:   item.Route,
					Method: method,
					Object: item.Handler.Info.Value.Interface(),
				})
				if err != nil {
					s.Logger().Fatalf(ctx, `%+v`, err)
				}
			}
		}
	}
}

func openapiSpec(req *ghttp.Request) {
	genOpenapi(req.Server)
	casbin := mycasbin.DefaultCasbin()

	appendTag := func(path string, tags []string) []string {
		if len(tags) == 0 {
			return tags
		}
		tag := "admin"
		if strings.Contains(path, "/s/") {
			tag = "seller"
		} else if strings.Contains(path, "/b/") {
			tag = "buyer"
		}
		tags[0] = tags[0] + " - " + tag
		return tags
	}

	// 过滤免登录的接口
	subjects, err := casbin.GetFilteredNamedPolicy("p", 0, "unauthorized")
	if err != nil {
		return
	}
	unauthenticated := make(map[string]struct{})
	for _, url := range subjects {
		unauthenticated[url[1]] = struct{}{}
	}
	for url, path := range req.Server.GetOpenApi().Paths {
		if path.Get != nil {
			path.Get.Tags = appendTag(url, path.Get.Tags)
			if _, ok := unauthenticated[url]; ok {
				path.Get.Security = &goai.SecurityRequirements{}
			}
		}
		if path.Post != nil {
			path.Post.Tags = appendTag(url, path.Post.Tags)
			if _, ok := unauthenticated[url]; ok {
				path.Post.Security = &goai.SecurityRequirements{}
			}
		}
		if path.Put != nil {
			path.Put.Tags = appendTag(url, path.Put.Tags)
			if _, ok := unauthenticated[url]; ok {
				path.Put.Security = &goai.SecurityRequirements{}
			}
		}
		if path.Delete != nil {
			path.Delete.Tags = appendTag(url, path.Delete.Tags)
			if _, ok := unauthenticated[url]; ok {
				path.Delete.Security = &goai.SecurityRequirements{}
			}
		}
	}

	req.Response.Write(req.Server.GetOpenApi())
}

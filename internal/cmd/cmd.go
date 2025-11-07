package cmd

import (
	"context"

	"yinglianai.com/internal/custom/otel"
	"yinglianai.com/internal/service"
	"yinglianai.com/utility/valid"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/net/gtrace"
	"github.com/gogf/gf/v2/os/gcmd"
	"yinglianai.com/internal/custom/gconv"
	"yinglianai.com/internal/router"
)

var (
	Main = gcmd.Command{
		Name:  "ylian",
		Usage: "ylian",
		Brief: "start ylian http server",

		Func: func(ctx context.Context, parser *gcmd.Parser) (err error) {
			s := g.Server(gcmd.GetOptWithEnv("service.name", "ylian").String())
			shutdown, err := otel.SetupOTel(s.GetName())
			if err != nil {
				g.Log().Fatal(ctx, err)
			}
			defer shutdown()

			serverInit(s)

			s.Run()
			return nil
		},
	}
)

func serverInit(s *ghttp.Server) {
	ctx, span := gtrace.NewSpan(context.Background(), "ServerInit")
	defer span.End()

	router.InitRouter(s)
	service.ConfigBase().Init(ctx)
	service.OSS().Init(ctx)

	err := gconv.Init()
	if err != nil {
		g.Log().Fatal(ctx, err)
	}
	valid.Init()
}

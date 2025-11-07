package cmd

import (
	"context"
	"os"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcmd"
	"github.com/gogf/gf/v2/os/gcron"
	"github.com/gogf/gf/v2/os/gproc"
	"yinglianai.com/internal/custom/otel"
	"yinglianai.com/internal/service"
)

var Cron = gcmd.Command{
	Name:  "cron",
	Usage: "cron",
	Brief: "start ylian cron server",

	Func: func(ctx context.Context, parser *gcmd.Parser) (err error) {
		g.Log().SetAsync(false)
		serviceName := gcmd.GetOptWithEnv("service.name", "ylian_cron").String()

		cancelCtx, cancel := context.WithCancel(ctx)
		defer cancel()
		shutdown, err := otel.SetupOTel(serviceName)
		if err != nil {
			g.Log().Fatal(cancelCtx, err)
		}
		defer shutdown()

		AddCron(cancelCtx)

		gproc.AddSigHandlerShutdown(func(sig os.Signal) {
			g.Log().Infof(cancelCtx, "Received signal: %s", sig)
			cancel()
			for _, v := range gcron.Entries() {
				v.Stop()
			}
		})
		gproc.Listen()
		return nil
	},
}

func init() {
	_ = Main.AddCommand(&Cron)
}

func AddCron(ctx context.Context) {
	// todo 这个是够精确的写法，更精确的应该放到 redis 队列中处理
	_, err := gcron.AddSingleton(ctx, "# * * * * *", service.CrontabBase().CancelOverdueOrderJob, "CancelOverdueOrderJob")
	if err != nil {
		panic(err)
	}

	_, err = gcron.AddSingleton(ctx, "@every 1h", service.CrontabBase().SettlementOrderJob, "SettlementOrderJob")
	if err != nil {
		panic(err)
	}

	_, err = gcron.AddSingleton(ctx, "@every 1h", service.CrontabBase().CleanExcelErrReportJob, "CleanExcelErrReportJob")
	if err != nil {
		panic(err)
	}
}

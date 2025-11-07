package cmd

import (
	"context"
	"os"
	"strings"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcmd"
	"github.com/gogf/gf/v2/os/gproc"
	"yinglianai.com/internal/custom/otel"
	"yinglianai.com/internal/jobs"
	"yinglianai.com/internal/service"
)

type (
	cJob struct {
		g.Meta `name:"job" brief:"job tools"`
	}
	cJobOutput struct{}
)

type cJobDaemonInput struct {
	g.Meta `name:"daemon" brief:"start daemon"`
}

// JobDaemon 守护进程
func (c *cJob) JobDaemon(ctx context.Context, _ cJobDaemonInput) (_ *cJobOutput, err error) {
	g.Log().SetAsync(false)
	serviceName := gcmd.GetOptWithEnv("service.name", "ylian_job").String()

	cancelCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	shutdown, err := otel.SetupOTel(serviceName)
	if err != nil {
		g.Log().Fatal(cancelCtx, err)
	}
	defer shutdown()

	go c.addJob(cancelCtx)
	gproc.AddSigHandlerShutdown(func(sig os.Signal) {
		g.Log().Infof(cancelCtx, "Received signal: %s", sig)
		cancel()
	})
	g.Log().Infof(cancelCtx, "start job daemon")
	gproc.Listen()

	return
}

func (c *cJob) addJob(ctx context.Context) {
	queueJobs := []map[string][]service.IJob{
		{jobs.QueueOrderCreated: {&jobs.OrderCreated{}}},
		{jobs.QueueOrderTimeoutCancel: {&jobs.OrderTimeoutCancelJob{}}},
	}

	var queues []string
	for _, job := range queueJobs {
		for s, i := range job {
			queues = append(queues, s)
			service.MQ().AddQueueHandler(s, i...)
		}
	}
	_ = service.MQ().Daemon(ctx, strings.Join(queues, ","))
}

func init() {
	_ = Main.AddObject(&cJob{})
}

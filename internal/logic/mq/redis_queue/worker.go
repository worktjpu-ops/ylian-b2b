package redis_queue

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/gtrace"
	"github.com/gogf/gf/v2/util/gutil"
	"yinglianai.com/internal/service"
)

type Worker struct {
	name         string
	queue        *RedisQueue
	sleep        time.Duration
	maxTries     int
	queueHandler map[string][]service.IJob
}

func (w *Worker) getNextJob(ctx context.Context, queue string) *RedisJob {
	for _, s := range strings.Split(queue, ",") {
		job, err := w.queue.Pop(ctx, s)
		if err != nil {
			time.Sleep(time.Second) // 防止过快
			g.Log().Error(ctx, "getNextJob", s, err)
			return nil
		}
		if job != nil {
			return job
		}
	}
	return nil
}

func (w *Worker) runJob(ctx context.Context, job *RedisJob) (err error) {
	err = gutil.Try(ctx, func(ctx context.Context) {
		err = w.process(ctx, job)
		if err != nil {
			panic(err)
		}
		_ = job.Delete(ctx)
	})
	if err != nil {
		g.Log().Warningf(ctx, "runJob %s, err %s", job.Queue, err)
	}
	if !job.IsDeleted() && !job.IsReleased() && !job.HasFailed() {
		err = job.Release(ctx, w.calculateBackoff())
	}
	return
}

// process the given job from the queue.
func (w *Worker) process(ctx context.Context, job *RedisJob) error {
	err := w.markJobAsFailedIfAlreadyExceedsMaxAttempts(ctx, job, w.maxTries)
	if err != nil {
		return err
	}
	if job.IsDeleted() {
		return nil
	}
	handler, exist := w.queueHandler[job.Queue]
	if !exist {
		return errors.New(fmt.Sprintf("queue %s handler not exist", job.Queue))
	}

	return gutil.Try(ctx, func(ctx context.Context) {
		handlerErr := handler[0].Clone().Fire(context.TODO(), job.RawBody)
		if handlerErr != nil {
			panic(handlerErr)
		}
		err = job.Delete(ctx)
		if err != nil {
			panic(handlerErr)
		}
	})
}

func (w *Worker) markJobAsFailedIfAlreadyExceedsMaxAttempts(ctx context.Context, job *RedisJob, maxAttempts int) error {
	maxTries := maxAttempts
	if job.GetMaxTries() > 0 {
		maxTries = job.GetMaxTries()
	}
	if time.Since(job.RetryUntil()) <= 0 {
		return nil
	}
	if job.GetAttempts() < maxTries {
		return nil
	}
	err := errors.New("has been attempted too many times or run too long. The job may have previously timed out")
	w.failJob(ctx, job, err)
	return err
}

func (w *Worker) failJob(ctx context.Context, job *RedisJob, e error) {
	job.Fail(ctx, e)
	w.queueHandler[job.Queue][0].Clone().Failed(ctx, job.RawBody, e)
}

func (w *Worker) calculateBackoff() time.Duration {
	return w.queue.retryAfter
}

// Daemon 守护进程
func (w *Worker) Daemon(ctx context.Context, queue string) {
	jobsProcessed := 0
	ticker := time.NewTicker(w.sleep)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			jobCtx := ctx
			job := w.getNextJob(ctx, queue)
			if job != nil {
				jobsProcessed++
				if job.TraceID != "" {
					jobCtx, _ = gtrace.WithTraceID(context.Background(), job.TraceID)
				}
				_ = w.runJob(jobCtx, job)
			}
		case <-ctx.Done():
			return
		}
	}
}

// AddQueueHandler 添加队列处理函数
func (w *Worker) AddQueueHandler(queue string, job ...service.IJob) {
	w.queueHandler[queue] = job
}

func NewWorker() *Worker {
	return &Worker{
		queue: &RedisQueue{
			retryAfter: time.Minute,
		},
		sleep:        time.Second,
		maxTries:     3,
		queueHandler: map[string][]service.IJob{},
	}
}

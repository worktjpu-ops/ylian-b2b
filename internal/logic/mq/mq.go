package mq

import (
	"context"

	"github.com/gogf/gf/v2/os/gctx"
	"yinglianai.com/internal/logic/mq/redis_queue"
	"yinglianai.com/internal/service"
)

type sMQ struct {
	worker *redis_queue.Worker
}

func init() {
	service.RegisterMQ(NewMQ())
}

// Dispatch 分发到队列,队列 id 格式为 模块.业务类型.id, 必须是唯一的
func (s *sMQ) Dispatch(ctx context.Context, id string, job service.IJob) error {
	r := redis_queue.RedisQueue{}
	queue := job.Queue()
	if queue == "" {
		queue = "default"
	}
	traceID := gctx.CtxId(ctx)
	redisJob := &redis_queue.RedisJob{JobID: id, Queue: queue, RawBody: job.String(), TraceID: traceID}
	if job.Delay() > 0 {
		return r.Later(ctx, queue, redisJob, job.Delay())
	}
	return r.Push(ctx, queue, redisJob)
}

func (s *sMQ) QueueSize(ctx context.Context, queue string) error {
	panic("todo: implement me")
}

func (s *sMQ) QueueClear(ctx context.Context, queue string) error {
	panic("todo: implement me")
}

func (s *sMQ) DeleteFromQueue(ctx context.Context, queue, id string) error {
	panic("todo: implement me")
}

func (s *sMQ) AddQueueHandler(queue string, job ...service.IJob) {
	s.worker.AddQueueHandler(queue, job...)
}

func (s *sMQ) Daemon(ctx context.Context, queue string) error {
	s.worker.Daemon(ctx, queue)
	return nil
}

func NewMQ() *sMQ {
	return &sMQ{redis_queue.NewWorker()}
}

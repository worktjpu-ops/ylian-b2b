package service

import (
	"context"
	"fmt"
	"time"
)

type (
	IMQ interface {
		Dispatch(ctx context.Context, id string, job IJob) error
		AddQueueHandler(queue string, job ...IJob)
		Daemon(ctx context.Context, queue string) error
	}
	IJob interface {
		// Queue 获取队列名
		Queue() string
		// Delay 获取延迟时间
		Delay() time.Duration
		// Clone 克隆一个实例
		Clone() IJob
		// Fire 执行任务
		Fire(ctx context.Context, payload string) error
		// Failed 处理失败
		Failed(ctx context.Context, payload string, err error)
		fmt.Stringer
	}
)

var (
	localMQ IMQ
)

func MQ() IMQ {
	if localMQ == nil {
		panic("implement not found for interface IMQ, forgot register?")
	}
	return localMQ
}

func RegisterMQ(i IMQ) {
	localMQ = i
}

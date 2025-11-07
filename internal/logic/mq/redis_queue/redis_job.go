package redis_queue

import (
	"context"
	"time"
)

type RedisJob struct {
	JobID      string      `json:"job_id,omitempty"`    // 任务ID
	Queue      string      `json:"queue,omitempty"`     // 队列名	Deleted  bool   `json:"deleted,omitempty"`   // 使用已经删除
	Deleted    bool        `json:"deleted,omitempty"`   // 该作业是否已删除。
	Released   bool        `json:"released,omitempty"`  // 该作业是否已被释放。
	Failed     bool        `json:"failed,omitempty"`    // 任务是否失败
	RawBody    string      `json:"raw_body,omitempty"`  // 任务内容
	UUID       string      `json:"uuid,omitempty"`      // 任务唯一标识
	Timeout    int64       `json:"timeout,omitempty"`   // 任务超时时间
	MaxTries   int         `json:"max_tries,omitempty"` // 任务最大重试次数
	Attempts   int         `json:"attempts"`
	TraceID    string      `json:"trace_id,omitempty"`
	RedisQueue *RedisQueue `json:"-"`
}

func (j *RedisJob) JobId() string {
	return j.JobID
}

func (j *RedisJob) GetMaxTries() int {
	return j.MaxTries
}

func (j *RedisJob) Delete(ctx context.Context) error {
	j.Deleted = true
	return j.RedisQueue.deleteReserved(ctx, j.Queue, j.JobID)
}

func (j *RedisJob) IsDeleted() bool {
	return j.Deleted
}

func (j *RedisJob) Release(ctx context.Context, delay time.Duration) error {
	j.Released = true
	return j.RedisQueue.deleteAndRelease(ctx, j.Queue, j.JobID, delay)
}

func (j *RedisJob) IsReleased() bool {
	return j.Released
}

func (j *RedisJob) IsDeletedOrReleased() bool {
	return j.IsDeleted() || j.IsReleased()
}

func (j *RedisJob) HasFailed() bool {
	return j.Failed
}

func (j *RedisJob) MarkAsFailed() {
	j.Failed = true
}

func (j *RedisJob) Fail(ctx context.Context, err error) {
	j.MarkAsFailed()
	if j.IsDeleted() {
		return
	}
	_ = j.Delete(ctx)
	j.CallFailed(err)
}

func (j *RedisJob) CallFailed(err error) {
	// todo 告诉失败
}

func (j *RedisJob) RetryUntil() time.Time {
	return time.Time{}
}

func (j *RedisJob) GetAttempts() int {
	return j.Attempts
}

func (j *RedisJob) GetQueue() string {
	return j.Queue
}

package redis_queue

import (
	"context"
	"fmt"
	"time"

	"github.com/gogf/gf/v2/database/gredis"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/util/gconv"
)

type RedisQueue struct {
	retryAfter time.Duration
}

func (r *RedisQueue) getQueue(queue string) string {
	if queue == "" {
		queue = "default"
	}
	return "queues:" + queue
}

func (r *RedisQueue) Size(ctx context.Context, queue string) (int64, error) {
	queue = r.getQueue(queue)
	eval, err := g.Redis().Eval(ctx, luaSize, 3, []string{queue, queue + ":delayed", queue + ":reserved"}, nil)
	if err != nil {
		return 0, err
	}
	return eval.Int64(), nil
}

func (r *RedisQueue) Push(ctx context.Context, queue string, job *RedisJob) error {
	prefixed := r.getQueue(queue)
	key := prefixed + ":meta"
	v, err := g.Redis().HSetNX(ctx, key, job.JobId(), gconv.String(job))
	if err != nil {
		return err
	}
	if v == 0 {
		return fmt.Errorf("job already exists: %v", job.JobId())
	}
	_, err = g.Redis().Eval(ctx, luaPush, 2, []string{prefixed, prefixed + ":notify"}, []any{job.JobId()})
	if err != nil {
		return err
	}
	return nil
}

func (r *RedisQueue) Later(ctx context.Context, queue string, job *RedisJob, delay time.Duration) error {
	job.Queue = queue
	prefixed := r.getQueue(queue)
	key := prefixed + ":meta"
	v, err := g.Redis().HSetNX(ctx, key, job.JobId(), gconv.String(job))
	if err != nil {
		return err
	}
	if v == 0 {
		return fmt.Errorf("job already exists: %v", job.JobId())
	}
	_, err = g.Redis().ZAdd(ctx, prefixed+":delayed", &gredis.ZAddOption{}, gredis.ZAddMember{
		Score:  float64(time.Now().Add(delay).Unix()),
		Member: job.JobId(),
	})
	return err
}

func (r *RedisQueue) Bulk(ctx context.Context, queue string, job []*RedisJob) {
	for _, j := range job {
		r.Push(ctx, queue, j)
	}
	return
}

func (r *RedisQueue) Pop(ctx context.Context, queue string) (*RedisJob, error) {
	prefixed := r.getQueue(queue)
	err := r.migrate(ctx, prefixed)
	if err != nil {
		return nil, nil
	}
	return r.retrieveNextJob(ctx, prefixed, true)
}

func (r *RedisQueue) Delete(ctx context.Context, queue string, id string) error {
	return r.deleteReserved(ctx, queue, id)
}

func (r *RedisQueue) deleteReserved(ctx context.Context, queue string, jobId string) error {
	prefixed := r.getQueue(queue)
	_, err := g.Redis().Eval(ctx, luaDelete, 2, []string{prefixed + ":meta", prefixed + ":reserved"}, []any{jobId})
	return err
}

func (r *RedisQueue) availableAt(delay time.Duration) int64 {
	return time.Now().Add(delay).Unix()
}

func (r *RedisQueue) deleteAndRelease(ctx context.Context, queue string, jobId string, delay time.Duration) error {
	queue = r.getQueue(queue)
	retryAfter := r.availableAt(delay)
	_, err := g.Redis().Eval(ctx, luaRelease, 2, []string{queue + ":delayed", queue + ":reserved"}, []any{jobId, retryAfter})
	if err != nil {
		return err
	}
	return nil
}

// 从队列中检索下一个作业。
func (r *RedisQueue) retrieveNextJob(ctx context.Context, queue string, block bool) (job *RedisJob, err error) {
	retryAfter := r.availableAt(r.retryAfter)
	val, err := g.Redis().Eval(ctx, luaPop, 4, []string{queue, queue + ":meta", queue + ":reserved", queue + ":notify"}, []any{retryAfter})
	if err != nil {
		return nil, err
	}
	if val.IsEmpty() {
		if block {
			_, err1 := g.Redis().BLPop(ctx, 3, queue+":notify")
			if err1 != nil {
				return nil, err1
			}
			return r.retrieveNextJob(ctx, queue, false)
		}
		return nil, nil
	}
	err = val.Struct(&job)
	if err != nil {
		return nil, err
	}
	job.RedisQueue = r
	return job, nil
}

// 将任何延迟或过期的作业迁移到主队列。
func (r *RedisQueue) migrate(ctx context.Context, queue string) error {
	return r.migrateExpiredJobs(ctx, queue+":delayed", queue)
}

// 将已准备就绪的延迟作业迁移至常规队列。
func (r *RedisQueue) migrateExpiredJobs(ctx context.Context, from, to string) error {
	_, err := g.Redis().Eval(ctx, luaMigrateExpiredJobs, 3, []string{from, to, to + ":notify"}, []any{time.Now().Unix()})
	if err != nil {
		return err
	}
	return nil
}

func (r *RedisQueue) Clear(ctx context.Context, queue string) (int64, error) {
	queue = r.getQueue(queue)
	eval, err := g.Redis().Eval(ctx, luaClear, 4, []string{queue, queue + ":meta", queue + ":delayed", queue + ":reserved"}, nil)
	if err != nil {
		return 0, err
	}
	return eval.Int64(), nil
}

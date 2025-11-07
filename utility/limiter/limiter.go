package limiter

import (
	"context"
	"sync"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"golang.org/x/time/rate"
)

// Limiter 限流器
type Limiter struct {
	lastTime time.Time
	limiter  *rate.Limiter
}

// IpLimiterOpts ip限流器配置
type IpLimiterOpts struct {
	Limit        int `json:"limit"            v:"required"`
	Burst        int `json:"burst"            v:"required"`
	CacheTimeOut int `json:"cache_time_out"   v:"required"`
	WaitTimeOut  int `json:"wait_time_out"    v:"required"`
}

// IpLimiter ip限流器
type IpLimiter struct {
	cache *sync.Map
	ops   *IpLimiterOpts
}

func NewIpLimiter(ops *IpLimiterOpts) *IpLimiter {
	return &IpLimiter{ops: ops, cache: &sync.Map{}}
}

func (t *IpLimiter) Init(ctx context.Context) {

	go func() {
		tk := time.NewTicker(time.Duration(t.ops.CacheTimeOut) * time.Second)
		defer tk.Stop()
		for {
			select {
			case <-ctx.Done():
				g.Log().Info(ctx, "ctx done")
				return
			case <-tk.C:

				t.cache.Range(func(key, value interface{}) bool {
					l := value.(*Limiter)

					g.Log().Debugf(ctx, "Range key %s %s %s\n", key, l.lastTime, time.Now())

					if l.lastTime.Add(time.Duration(t.ops.CacheTimeOut) * time.Second).Before(time.Now()) {

						g.Log().Debugf(ctx, "delete key %s %s %s\n", key, l.lastTime, time.Now())

						t.cache.Delete(key)
					}
					return true
				})
			}
		}
	}()
}

// Wait 等待
func (t *IpLimiter) Wait(ctx context.Context, key string) error {
	myCtx := ctx
	if t.ops.WaitTimeOut > 0 {
		ctxTimeOut, cancel := context.WithTimeout(ctx, time.Duration(t.ops.WaitTimeOut)*time.Second)
		myCtx = ctxTimeOut
		defer cancel()
	}
	g.Log().Debugf(ctx, "IpLimiter key:%s, opts: %v", key, *t.ops)

	if limiter, ok := t.cache.Load(key); !ok {
		l := &Limiter{
			lastTime: time.Now(),
			limiter:  rate.NewLimiter(rate.Limit(t.ops.Limit), t.ops.Burst),
		}
		t.cache.Store(key, l)
		return l.limiter.Wait(myCtx)
	} else {
		l := limiter.(*Limiter)
		l.lastTime = time.Now()
		return l.limiter.Wait(myCtx)
	}
}

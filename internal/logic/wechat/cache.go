package wechat

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/gogf/gf/v2/database/gredis"
)

type warpCache struct {
	ctx   context.Context
	redis *gredis.Redis
}

func (c *warpCache) Get(key string, ptrValue interface{}) (returnValue interface{}, err error) {
	get, err := c.redis.Get(c.ctx, key)
	if err != nil {
		return nil, err
	}
	err = json.Unmarshal(get.Bytes(), &ptrValue)
	returnValue = ptrValue
	return returnValue, err
}

func (c *warpCache) Set(key string, value interface{}, expires time.Duration) error {
	mValue, err := json.Marshal(value)
	if err != nil {
		return err
	}

	err = c.redis.SetEX(c.ctx, key, mValue, int64(expires/time.Second))
	return err
}

func (c *warpCache) Has(key string) bool {
	exists, err := c.redis.Exists(c.ctx, key)
	if err != nil {
		return false
	}
	return exists > 0
}

func (c *warpCache) AddNX(key string, value interface{}, ttl time.Duration) bool {
	px := int64(ttl / time.Millisecond)
	v, err := c.redis.Set(c.ctx, key, value, gredis.SetOption{
		NX: true,
		TTLOption: gredis.TTLOption{
			PX: &px,
		},
	})
	if err != nil {
		return false
	}
	return v.Bool()
}

func (c *warpCache) Add(key string, value interface{}, ttl time.Duration) (err error) {
	// If the store has an "add" method we will call the method on the store so it
	// has a chance to override this logic. Some drivers better support the way
	// this operation should work with a total "atomic" implementation of it.
	if !c.Has(key) {
		return c.Set(key, value, ttl)
	} else {
		return errors.New("this value has been actually added to the cache")
	}
}

func (c *warpCache) Remember(key string, ttl time.Duration, callback func() (interface{}, error)) (obj interface{}, err error) {
	var value interface{}
	value, err = c.Get(key, value)

	// If the item exists in the cache we will just return this immediately and if
	// not we will execute the given Closure and cache the result of that for a
	// given number of seconds so it's available for all subsequent requests.
	if err != nil {
		return nil, err

	} else if value != nil {
		return value, err
	}

	value, err = callback()
	if err != nil {
		return nil, err
	}

	result := c.Set(key, value, ttl)
	if result != nil {
		err = errors.New(fmt.Sprintf("remember cache put err, ttl:%d", ttl))
	}

	// ErrCacheMiss and query value from source
	return value, err
}

func newCacheWithContext(ctx context.Context, redis *gredis.Redis) *warpCache {
	return &warpCache{
		ctx:   ctx,
		redis: redis,
	}
}

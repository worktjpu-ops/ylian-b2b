package redis

import (
	"github.com/gogf/gf/contrib/nosql/redis/v2"
	"github.com/gogf/gf/v2/database/gredis"
	"github.com/gogf/gf/v2/os/genv"
)

func init() {
	gredis.RegisterAdapterFunc(func(config *gredis.Config) gredis.Adapter {
		config.Address = genv.Get("REDIS_ADDRESS", config.Address).String()
		config.User = genv.Get("REDIS_USER", config.Pass).String()
		config.Pass = genv.Get("REDIS_PASS", config.Pass).String()
		config.Db = genv.Get("REDIS_DB", config.Pass).Int()
		return redis.New(config)
	})
}

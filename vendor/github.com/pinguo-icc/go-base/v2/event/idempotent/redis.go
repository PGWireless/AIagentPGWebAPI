package idempotent

import (
	"context"

	"github.com/pinguo-icc/go-base/v2/cache"
)

const storageNameRedis = "redis"

func init() {
	storages[storageNameRedis] = &Redis{}
}

type Redis struct {
	config *RedisConfig
	cache  cache.Cache
}

func (r *Redis) Init(conf any) error {
	r.config = conf.(*RedisConfig)
	var err error
	r.cache, err = cache.NewRedisCache(r.config.Driver, cache.RedisOptionWithBase(
		cache.WithDefaultTTL(r.config.TTL),
	))

	return err
}

// CheckAndMack 检查并标记
func (r *Redis) CheckAndMack(ctx context.Context, key string) error {
	var retValue bool
	hit, err := r.cache.FindOne(ctx, key, &retValue)
	if err != nil {
		return err
	}

	if hit {
		return ProcessedErr
	}

	return r.cache.SaveOne(ctx, key, false)
}

// Done 完成标记
func (r *Redis) Done(ctx context.Context, key string) error {
	return r.cache.SaveOne(ctx, key, true)
}

// Del 删除标记
func (r *Redis) Del(ctx context.Context, key string) error {
	return r.cache.DeleteOne(ctx, key)
}

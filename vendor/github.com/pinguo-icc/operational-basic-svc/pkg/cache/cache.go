package cache

import (
	"context"

	"github.com/pinguo-icc/go-base/v2/cache"
	"github.com/pinguo-icc/go-base/v2/ierr"
	"github.com/pinguo-icc/operational-basic-svc/pkg/denv"
)

type Mode int

const (
	GRPC Mode = iota
	// 以该模式运行时，通过  WithCachePrefix 方法注入 Key 前缀信息
	Background
)

type CacheWrapperOptions func(*cacheWrapperOptions)

func WithCollection(v string) CacheWrapperOptions {
	return func(cwo *cacheWrapperOptions) {
		cwo.coll = v
	}
}

func WithEnvAcquirement(fn denv.EnvAcquirement) CacheWrapperOptions {
	return func(cwo *cacheWrapperOptions) {
		cwo.env = fn
	}
}

type cacheWrapperOptions struct {
	coll string
	env  denv.EnvAcquirement
}

type cacheWrapper struct {
	c    cache.Cache
	mode Mode
	opt  *cacheWrapperOptions
}

// CacheWrapper 从 context 中获取 key 前缀
func CacheWrapper(c cache.Cache, m Mode, opts ...CacheWrapperOptions) (cache.Cache, error) {
	opt := &cacheWrapperOptions{
		env: denv.DefaultEnvAcquirement,
	}
	for _, fn := range opts {
		fn(opt)
	}

	ins := &cacheWrapper{
		c:    c,
		mode: m,
		opt:  opt,
	}

	if m == GRPC {
		if opt.coll == "" {
			return nil, ierr.InvalidArgument("opBasic.pkg.cache: collection required when in gRPC mode", "opBasic.pkg.cache: collection required when in gRPC mode")
		}
	}

	return ins, nil
}

// 查找单条数据，将结果解码后返回
func (w *cacheWrapper) FindOne(ctx context.Context, key string, rev interface{}, opts ...*cache.FindOption) (hit bool, err error) {
	return w.c.FindOne(ctx, w.buildCacheKey(ctx, key), rev, opts...)
}

// 查找单条数据，返回原始数据内容
func (w *cacheWrapper) FindOneRaw(ctx context.Context, key string, opts ...*cache.FindOption) (value string, hit bool, err error) {
	return w.c.FindOneRaw(ctx, w.buildCacheKey(ctx, key), opts...)
}

// 查找多条数据，将结果解码后返回
func (w *cacheWrapper) FindMany(ctx context.Context, keys []string, rev interface{}, opts ...*cache.FindOption) error {
	return w.c.FindMany(ctx, w.buildCacheKeys(ctx, keys), rev, opts...)
}

// 查找多条数据，返回原始数据内容
func (w *cacheWrapper) FindManyRaw(ctx context.Context, keys []string, opts ...*cache.FindOption) (map[string]string, error) {
	return w.c.FindManyRaw(ctx, w.buildCacheKeys(ctx, keys), opts...)
}

// 保存单条数据，数据编码后再写缓存
func (w *cacheWrapper) SaveOne(ctx context.Context, key string, val interface{}, opts ...*cache.SaveOption) error {
	return w.c.SaveOne(ctx, w.buildCacheKey(ctx, key), val, opts...)
}

// 保存单条数据，不对数据编码
func (w *cacheWrapper) SaveOneRaw(ctx context.Context, key, value string, opts ...*cache.SaveOption) error {
	return w.c.SaveOneRaw(ctx, w.buildCacheKey(ctx, key), value, opts...)
}

// 保存多条数据，数据编码后再写缓存
func (w *cacheWrapper) SaveMany(ctx context.Context, kvs map[string]interface{}, opts ...*cache.SaveOption) error {
	keyPrefix := w.keyPrefix(ctx)
	rKvs := make(map[string]interface{}, len(kvs))
	for k, v := range kvs {
		rKvs[keyPrefix+k] = v
	}

	return w.c.SaveMany(ctx, rKvs, opts...)
}

// 保存多条数据，不对写入数据编码
func (w *cacheWrapper) SaveManyRaw(ctx context.Context, kvs map[string]string, opts ...*cache.SaveOption) error {
	keyPrefix := w.keyPrefix(ctx)
	rKvs := make(map[string]string, len(kvs))
	for k, v := range kvs {
		rKvs[keyPrefix+k] = v
	}
	return w.c.SaveManyRaw(ctx, rKvs, opts...)
}

// 删除单条数据
func (w *cacheWrapper) DeleteOne(ctx context.Context, key string, opts ...*cache.DeleteOption) error {
	return w.c.DeleteOne(ctx, w.buildCacheKey(ctx, key), opts...)
}

// 删除多条数据
func (w *cacheWrapper) DeleteMany(ctx context.Context, keys []string, opts ...*cache.DeleteOption) (removed int64, err error) {
	return w.c.DeleteMany(ctx, w.buildCacheKeys(ctx, keys), opts...)
}

// 查找数据，当数据不存在时写入数据
func (w *cacheWrapper) FindOrSet(ctx context.Context, key string, rev interface{},
	finder func(context.Context) (interface{}, error), opt ...*cache.FindOrSetOption) (err error) {
	return w.c.FindOrSet(ctx, w.buildCacheKey(ctx, key), rev, finder, opt...)
}

// 查找数据，当数据不存在里写入数据（不对数据编、解码）
func (w *cacheWrapper) FindOrSetRaw(ctx context.Context, key string,
	finder func(context.Context) (string, error), opt ...*cache.FindOrSetOption) (value string, err error) {
	return w.c.FindOrSetRaw(ctx, w.buildCacheKey(ctx, key), finder, opt...)
}

func (w *cacheWrapper) buildCacheKey(ctx context.Context, key string) string {
	return w.keyPrefix(ctx) + key
}

func (w *cacheWrapper) buildCacheKeys(ctx context.Context, keys []string) []string {
	prefix := w.keyPrefix(ctx)
	if prefix != "" {
		res := make([]string, len(keys))
		for i := range keys {
			res[i] = prefix + keys[i]
		}
		return res
	}

	return keys
}

// prefix format: appId:env:collection:
func (w *cacheWrapper) keyPrefix(ctx context.Context) string {
	switch w.mode {
	case Background:
		v := ctx.Value(cachePrefixCtxKey{})
		if v != nil {
			if s, ok := v.(*appIDEnv); ok {
				return s.appID + ":" + s.env + ":" + s.coll + ":"
			}
		}
	default:
		appID, env := w.opt.env(ctx)
		if appID != "" && env != "" {
			return appID + ":" + env + ":" + w.opt.coll + ":"
		}
		return w.opt.coll + ":"
	}

	return ""
}

type cachePrefixCtxKey struct{}

// WithCachePrefix inject info into context when used in Background mode
func WithCachePrefix(ctx context.Context, appID, env, coll string) context.Context {
	return context.WithValue(ctx, cachePrefixCtxKey{}, &appIDEnv{appID, env, coll})
}

type appIDEnv struct {
	appID, env, coll string
}

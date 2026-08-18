package cache2

import (
	"context"
	"errors"
	"time"

	rv2 "github.com/dgraph-io/ristretto/v2"
	"github.com/dgraph-io/ristretto/z"
	"github.com/pinguo-icc/go-base/v2/ierr"
)

type RistrettoMemCache[T any] CacheBase[T]

var _ CacheBase[any] = (*RistrettoCache[any])(nil)

type RistrettoConfig struct {
	TTLOffset   int
	NumCounters int64
	MaxItem     int64 // 因不能准确计算内存大小，此处设置为最大缓存key数量
	BufferItems int64
	DefaultTTL  time.Duration
	KeyPrefix   string
}

type RistrettoCache[T any] struct {
	cache *rv2.Cache[string, T]

	o         *memoryOptions
	saveOpt   *SaveOption
	findOpt   *FindOption
	deleteOpt *DeleteOption
}

// DeleteMany implements CacheBase.
func (rc *RistrettoCache[T]) DeleteMany(ctx context.Context, keys []string, opts ...*DeleteOption) (int64, error) {
	opt := rc.mergeDeleteOptions(opts...)

	rm := int64(0)
	for _, k := range keys {
		rc.cache.Del(opt.BuildKey(k))
		rm++
	}

	return rm, nil
}

// DeleteOne implements CacheBase.
func (rc *RistrettoCache[T]) DeleteOne(ctx context.Context, key string, opts ...*DeleteOption) error {
	opt := rc.mergeDeleteOptions(opts...)
	rc.cache.Del(opt.BuildKey(key))

	return nil
}

// FindMany implements CacheBase.
func (rc *RistrettoCache[T]) FindMany(ctx context.Context, keys []string, opts ...*FindOption) (rev []T, notFoundKeys []string, err error) {
	res := make([]T, 0, len(keys))
	opt := rc.mergeFindOptions(opts...)

	for _, key := range keys {
		rKey := opt.BuildKey(key)
		item, find := rc.cache.Get(rKey)
		if !find {
			notFoundKeys = append(notFoundKeys, key)
			continue
		}

		res = append(res, item)
	}

	return res, notFoundKeys, nil
}

// FindOne implements CacheBase.
func (rc *RistrettoCache[T]) FindOne(ctx context.Context, key string, opts ...*FindOption) (rev T, err error) {
	opt := rc.mergeFindOptions(opts...)

	cv, ok := rc.cache.Get(opt.BuildKey(key))
	if !ok {
		return cv, ierr.ErrNotfound
	}

	return cv, nil
}

// FindOneRaw 查找单条数据，将结果返回
func (rc *RistrettoCache[T]) FindOneRaw(ctx context.Context, key string, opts ...*FindOption) (rev []byte, err error) {
	res, err := rc.FindOne(ctx, key, opts...)
	if err != nil {
		return rev, nil
	}

	if bts, ok := any(res).([]byte); ok {
		return bts, nil
	}

	if str, ok := any(res).(string); ok {
		return []byte(str), nil
	}

	if strPtr, ok := any(res).(*string); ok {
		if strPtr == nil {
			return nil, nil
		}

		return []byte(*strPtr), nil
	}

	bts, err := rc.o.base.encoder.Marshal(res)
	if err != nil {
		return nil, err
	}

	return bts, nil
}

// FindOrSetRaw 查找数据，当数据不存在时写入数据
// SaveOption.Sync 设置同步写或者异步写，默认异步写
// SaveOption.RawSave 设置无编码写入，默认为编码写入
func (rc *RistrettoCache[T]) FindOrSetRaw(ctx context.Context, key string, finder ByteFinder, opts ...*FindOrSetOption) (rev []byte, err error) {
	res, err := rc.FindOrSet(ctx, key, func(context.Context) (interface{}, error) {
		return finder(ctx)
	}, opts...)

	if bts, ok := any(res).([]byte); ok {
		return bts, nil
	}

	if str, ok := any(res).(string); ok {
		return []byte(str), nil
	}

	if strPtr, ok := any(res).(*string); ok {
		if strPtr == nil {
			return nil, nil
		}

		return []byte(*strPtr), nil
	}

	bts, err := rc.o.base.encoder.Marshal(res)
	if err != nil {
		return nil, err
	}

	return bts, nil
}

// FindOrSet implements CacheBase.
func (rc *RistrettoCache[T]) FindOrSet(ctx context.Context, key string, finder Finder, opts ...*FindOrSetOption) (rev T, err error) {
	opt := rc.mergeFindOrSetOption(opts...)
	res, err := rc.FindOne(ctx, key, opt.FindOpt)
	if err == nil {
		return res, nil
	}

	if !errors.Is(err, ierr.ErrNotfound) {
		if opt.FindOpt.FindOrSetIgnore != nil && *opt.FindOpt.FindOrSetIgnore {
			// 忽略查找错误则继续向下执行
		} else {
			return res, nil
		}

	}

	revF, err := finder(ctx)
	if err != nil {
		return rev, err
	}

	revT, ok := revF.(T)
	if !ok {
		return rev, ierr.InvalidArgument("RistrettoCache FindOrSet finder ret not T")
	}

	b := rc.cache.SetWithTTL(opt.FindOpt.BuildKey(key), revT, 0, opt.SaveOption.RealTTL())
	if !b {
		return rev, ierr.InvalidArgument("RistrettoCache FindOrSet SetWithTTL fail")
	}

	return revT, nil
}

// SaveMany implements CacheBase.
func (rc *RistrettoCache[T]) SaveMany(ctx context.Context, kvs map[string]T, opts ...*SaveOption) (err error) {
	opt := rc.mergeSaveOptions(opts...)
	for key, value := range kvs {
		_ = rc.cache.SetWithTTL(opt.BuildKey(key), value, 0, opt.RealTTL())
	}

	return nil
}

// SaveOne implements CacheBase.
func (rc *RistrettoCache[T]) SaveOne(ctx context.Context, key string, val T, opts ...*SaveOption) (err error) {
	opt := rc.mergeSaveOptions(opts...)

	if ok := rc.cache.SetWithTTL(opt.BuildKey(key), val, 0, opt.RealTTL()); !ok {
		return ierr.InvalidArgument("set memory cache fail, key %s", key)
	}

	return nil
}

func (rc *RistrettoCache[T]) mergeDeleteOptions(opts ...*DeleteOption) *DeleteOption {
	opt := rc.deleteOpt
	if len(opts) > 0 {
		topts := append([]*DeleteOption{opt}, opts...)
		opt = MergeDeleteOptions(topts...)
	}

	return opt
}

func (rc *RistrettoCache[T]) mergeFindOptions(opts ...*FindOption) *FindOption {
	opt := rc.findOpt
	if len(opts) > 0 {
		topts := append([]*FindOption{opt}, opts...)
		opt = MergeFindOptions(topts...)
	}

	return opt
}

func (rc *RistrettoCache[T]) mergeSaveOptions(opts ...*SaveOption) *SaveOption {
	opt := rc.saveOpt
	if len(opts) > 0 {
		topts := append([]*SaveOption{opt}, opts...)
		opt = MergeSaveOptions(topts...)
	}

	return opt
}

func (rc *RistrettoCache[T]) mergeFindOrSetOption(opts ...*FindOrSetOption) *FindOrSetOption {
	opt := &FindOrSetOption{FindOpt: rc.findOpt, SaveOption: rc.saveOpt}
	if len(opts) > 0 {
		topts := append([]*FindOrSetOption{opt}, opts...)
		opt = MergeFindOrSetOptions(topts...)
	}

	return opt
}

// NewRistrettoCache 创建RistrettoCache
func NewRistrettoCache[T any](rCfg *RistrettoConfig) (RistrettoMemCache[T], error) {
	rc, err := rv2.NewCache(&rv2.Config[string, T]{
		NumCounters:        rCfg.NumCounters,
		MaxCost:            rCfg.MaxItem,
		BufferItems:        rCfg.BufferItems,
		IgnoreInternalCost: true,
		KeyToHash: func(key string) (uint64, uint64) {
			return z.KeyToHash(key)
		},
		Cost: func(value T) int64 {
			// 每缓存一项，消耗1个容量
			return int64(1)
		},
	})
	if err != nil {
		return nil, err
	}

	keyPrefix := KeyPrefix(rCfg.KeyPrefix)

	o := &memoryOptions{
		base: &options{
			keyPrefix: &keyPrefix,
			ttl:       rCfg.DefaultTTL,
			ttlOffset: rCfg.TTLOffset,
			encoder:   codec{},
			decoder:   codec{},
		},
	}

	return &RistrettoCache[T]{
		cache:     rc,
		o:         o,
		saveOpt:   o.base.saveOption(),
		findOpt:   o.base.findOtion(),
		deleteOpt: &DeleteOption{KeyPrefix: o.base.keyPrefix},
	}, nil
}

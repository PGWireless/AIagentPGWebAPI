package cache

import (
	"context"
	"fmt"
	"reflect"

	"github.com/bluele/gcache"
)

type GCacheConfig struct {
	MaxNumber int
	Type      string // lru|lfu|arc|simple
}

// NewGMemoryCache 创建内存缓存对象
func NewGMemoryCache(cfg *GCacheConfig, opts ...Option) (MemCache, error) {
	var gc gcache.Cache
	switch cfg.Type {
	case gcache.TYPE_ARC:
		gc = gcache.New(cfg.MaxNumber).ARC().Build()
	case gcache.TYPE_LFU:
		gc = gcache.New(cfg.MaxNumber).LFU().Build()
	case gcache.TYPE_SIMPLE:
		gc = gcache.New(cfg.MaxNumber).Simple().Build()
	default:
		gc = gcache.New(cfg.MaxNumber).LRU().Build()
	}
	o := &memoryOptions{
		base: &options{
			ttl:       defaultTTL,
			ttlOffset: 0,
			encoder:   codec{},
			decoder:   codec{},
		},
	}
	for _, opt := range opts {
		opt(o.base)
	}

	return &gMemoryCache{
		o:         o,
		gc:        gc,
		saveOpt:   o.base.saveOption(),
		findOpt:   o.base.findOtion(),
		deleteOpt: &DeleteOption{KeyPrefix: o.base.keyPrefix},
	}, nil
}

// gMemoryCache Cache接口的内存缓存实现,目前内存缓存基于cache接口的实现
// 都转换为string类型进行缓存，对标redis的string数据类型
type gMemoryCache struct {
	gc        gcache.Cache
	o         *memoryOptions
	saveOpt   *SaveOption
	findOpt   *FindOption
	deleteOpt *DeleteOption
}

func (mc *gMemoryCache) mergeDeleteOptions(opts ...*DeleteOption) *DeleteOption {
	opt := mc.deleteOpt
	if len(opts) > 0 {
		topts := append([]*DeleteOption{opt}, opts...)
		opt = MergeDeleteOptions(topts...)
	}

	return opt
}

func (mc *gMemoryCache) mergeFindOptions(opts ...*FindOption) *FindOption {
	opt := mc.findOpt
	if len(opts) > 0 {
		topts := append([]*FindOption{opt}, opts...)
		opt = MergeFindOptions(topts...)
	}

	return opt
}

func (mc *gMemoryCache) mergeSaveOptions(opts ...*SaveOption) *SaveOption {
	opt := mc.saveOpt
	if len(opts) > 0 {
		topts := append([]*SaveOption{opt}, opts...)
		opt = MergeSaveOptions(topts...)
	}

	return opt
}

func (mc *gMemoryCache) mergeFindOrSetOption(opts ...*FindOrSetOption) *FindOrSetOption {
	opt := &FindOrSetOption{FindOpt: mc.findOpt, SaveOption: mc.saveOpt}
	if len(opts) > 0 {
		topts := append([]*FindOrSetOption{opt}, opts...)
		opt = MergeFindOrSetOptions(topts...)
	}

	return opt
}

// DeleteOne implements Cache
func (mc *gMemoryCache) DeleteOne(_ context.Context, key string, opts ...*DeleteOption) error {
	opt := mc.mergeDeleteOptions(opts...)
	mc.gc.Remove(opt.BuildKey(key))

	return nil
}

// FindMany 只返回命中的keys对应的value
func (mc *gMemoryCache) FindMany(_ context.Context, keys []string, rev interface{}, opts ...*FindOption) error {
	rv := reflect.ValueOf(rev)
	if rv.Kind() != reflect.Ptr {
		return fmt.Errorf("rev argument must be a pointer to a slice, but was a %s", rv.Kind())
	}
	sliceVal := rv.Elem()
	if sliceVal.Kind() == reflect.Interface {
		sliceVal = sliceVal.Elem()
	}

	if sliceVal.Kind() != reflect.Slice {
		return fmt.Errorf("rev argument must be a pointer to a slice, but was a pointer to %s", sliceVal.Kind())
	}

	elementType := sliceVal.Type().Elem()
	opt := mc.mergeFindOptions(opts...)
	for _, key := range keys {
		rKey := opt.BuildKey(key)
		// item, find := mc.cache.Get(rKey)
		// item, find := mc.c.Load(rKey)
		item, err := mc.gc.Get(rKey)
		find := err == nil
		if !find {
			continue
		}

		actualType := reflect.TypeOf(item)
		if actualType != elementType {
			return fmt.Errorf("parse fail: the receive value type is't eq the cache value type")
		}
		sliceVal = reflect.Append(sliceVal, reflect.ValueOf(item))
	}

	rv.Elem().Set(sliceVal.Slice(0, sliceVal.Len()))

	return nil
}

// FindManyRaw 只返回命中的keys对应的value值
func (mc *gMemoryCache) FindManyRaw(_ context.Context, keys []string, opts ...*FindOption) (map[string]string, error) {
	opt := mc.mergeFindOptions(opts...)
	res := make(map[string]string, 0)
	for _, key := range keys {
		v, ex := mc.gc.Get(opt.BuildKey(key))
		if ex != nil {
			continue
		}

		vv, ok := v.([]byte)
		if !ok {
			continue
		}

		res[key] = string(vv)
	}

	return res, nil
}

// FindOne implements Cache
func (mc *gMemoryCache) FindOne(_ context.Context, key string, rev interface{}, opts ...*FindOption) (hit bool, err error) {
	opt := mc.mergeFindOptions(opts...)

	cv, ex := mc.gc.Get(opt.BuildKey(key))
	if ex != nil {
		if ex == gcache.KeyNotFoundError {
			return false, nil
		}

		return false, ex
	}

	if err := iCopy(cv, rev); err != nil {
		return false, err
	}

	return true, nil
}

// FindOneRaw implements Cache
func (mc *gMemoryCache) FindOneRaw(_ context.Context, key string, opts ...*FindOption) (value string, hit bool, err error) {
	opt := mc.mergeFindOptions(opts...)

	v, ex := mc.gc.Get(opt.BuildKey(key))
	if ex != nil {
		if ex == gcache.KeyNotFoundError {
			return "", false, nil
		}

		return "", false, ex
	}

	sv, ok := v.(string)
	if !ok {
		return "", true, fmt.Errorf("hit result value is not expect value")
	}

	return sv, true, nil
}

// FindOrSet implements Cache
func (mc *gMemoryCache) FindOrSet(ctx context.Context, key string, rev interface{}, finder Finder, opts ...*FindOrSetOption) (err error) {
	opt := mc.mergeFindOrSetOption(opts...)
	ok, _ := mc.FindOne(ctx, key, rev, opt.FindOpt)
	if ok {
		return nil
	}

	res, err := finder(ctx)
	if err != nil {
		return err
	}

	_ = mc.gc.SetWithExpire(opt.FindOpt.BuildKey(key), res, opt.SaveOption.RealTTL())

	return iCopy(res, rev)
}

// FindOrSetRaw implements Cache
func (mc *gMemoryCache) FindOrSetRaw(ctx context.Context, key string, finder StringFinder, opts ...*FindOrSetOption) (string, error) {
	opt := mc.mergeFindOrSetOption(opts...)
	rkey := opt.FindOpt.BuildKey(key)

	value, ex := mc.gc.Get(rkey)
	if ok := ex != nil; !ok {
		if rv, yes := value.(string); yes {
			return rv, nil
		}
	}

	fv, err := finder(ctx)
	if err != nil {
		return "", err
	}

	_ = mc.gc.SetWithExpire(rkey, fv, opt.SaveOption.RealTTL())

	return fv, err
}

// SaveMany implements Cache
func (mc *gMemoryCache) SaveMany(_ context.Context, kvs map[string]interface{}, opts ...*SaveOption) error {
	opt := mc.mergeSaveOptions(opts...)
	ttl := opt.RealTTL()
	for key, value := range kvs {
		rk := opt.BuildKey(key)
		err := mc.gc.SetWithExpire(rk, value, ttl)
		if err != nil {
			return err
		}
	}

	return nil
}

// SaveManyRaw implements Cache
func (mc *gMemoryCache) SaveManyRaw(_ context.Context, kvs map[string]string, opts ...*SaveOption) error {
	opt := mc.mergeSaveOptions(opts...)
	for key, value := range kvs {
		rk := opt.BuildKey(key)
		err := mc.gc.SetWithExpire(rk, value, opt.RealTTL())
		if err != nil {
			return fmt.Errorf("save cache %s failed, error=%s", rk, err.Error())
		}
	}

	return nil
}

// SaveOne implements Cache
func (mc *gMemoryCache) SaveOne(_ context.Context, key string, val interface{}, opts ...*SaveOption) error {
	opt := mc.mergeSaveOptions(opts...)

	if err := mc.gc.SetWithExpire(opt.BuildKey(key), val, opt.RealTTL()); err != nil {
		return fmt.Errorf("set memory cache fail, key %s", key)
	}

	return nil
}

// SaveOneRaw implements Cache
func (mc *gMemoryCache) SaveOneRaw(_ context.Context, key string, value string, opts ...*SaveOption) error {
	opt := mc.mergeSaveOptions(opts...)
	if err := mc.gc.SetWithExpire(opt.BuildKey(key), value, opt.RealTTL()); err != nil {
		return fmt.Errorf("set memory cache fail,key %s", key)
	}

	return nil
}

func (mc *gMemoryCache) DeleteMany(_ context.Context, key []string, opts ...*DeleteOption) (int64, error) {
	opt := mc.mergeDeleteOptions(opts...)
	rm := int64(0)
	for _, v := range key {
		mc.gc.Remove(opt.BuildKey(v))
		rm++
	}

	return rm, nil
}

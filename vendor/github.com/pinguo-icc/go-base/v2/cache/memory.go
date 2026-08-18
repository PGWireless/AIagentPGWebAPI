package cache

import (
	"context"
	"fmt"
	"reflect"
	"time"

	"github.com/dgraph-io/ristretto"
)

type MemCache Cache

var _ MemCache = (*memoryCache)(nil)

type MemoryCacheCfg struct {
	TTLOffset   int
	NumCounters int64
	MaxCost     int64
	BufferItems int64
	DefaultTTL  time.Duration
	KeyPrefix   string
}

type memoryOptions struct {
	base *options
	o    []Option
}

type MemoryOption func(*memoryOptions)

func MemoryOptionWithBase(opts ...Option) MemoryOption {
	return func(ro *memoryOptions) {
		ro.o = append(ro.o, opts...)
	}
}

// memoryCache Cache接口的内存缓存实现,目前内存缓存基于cache接口的实现
// 都转换为string类型进行缓存，对标redis的string数据类型
type memoryCache struct {
	cache *ristretto.Cache

	o         *memoryOptions
	saveOpt   *SaveOption
	findOpt   *FindOption
	deleteOpt *DeleteOption
}

func (mc *memoryCache) mergeDeleteOptions(opts ...*DeleteOption) *DeleteOption {
	opt := mc.deleteOpt
	if len(opts) > 0 {
		topts := append([]*DeleteOption{opt}, opts...)
		opt = MergeDeleteOptions(topts...)
	}

	return opt
}

func (mc *memoryCache) mergeFindOptions(opts ...*FindOption) *FindOption {
	opt := mc.findOpt
	if len(opts) > 0 {
		topts := append([]*FindOption{opt}, opts...)
		opt = MergeFindOptions(topts...)
	}

	return opt
}

func (mc *memoryCache) mergeSaveOptions(opts ...*SaveOption) *SaveOption {
	opt := mc.saveOpt
	if len(opts) > 0 {
		topts := append([]*SaveOption{opt}, opts...)
		opt = MergeSaveOptions(topts...)
	}

	return opt
}

func (mc *memoryCache) mergeFindOrSetOption(opts ...*FindOrSetOption) *FindOrSetOption {
	opt := &FindOrSetOption{FindOpt: mc.findOpt, SaveOption: mc.saveOpt}
	if len(opts) > 0 {
		topts := append([]*FindOrSetOption{opt}, opts...)
		opt = MergeFindOrSetOptions(topts...)
	}

	return opt
}

// DeleteOne implements Cache
func (mc *memoryCache) DeleteOne(_ context.Context, key string, opts ...*DeleteOption) error {
	opt := mc.mergeDeleteOptions(opts...)
	mc.cache.Del(opt.BuildKey(key))

	return nil
}

// FindMany 只返回命中的keys对应的value
func (mc *memoryCache) FindMany(_ context.Context, keys []string, rev interface{}, opts ...*FindOption) error {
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
		item, find := mc.cache.Get(rKey)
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
func (mc *memoryCache) FindManyRaw(_ context.Context, keys []string, opts ...*FindOption) (map[string]string, error) {
	opt := mc.mergeFindOptions(opts...)
	res := make(map[string]string, 0)
	for _, key := range keys {
		v, ok := mc.cache.Get(opt.BuildKey(key))
		if !ok {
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
func (mc *memoryCache) FindOne(_ context.Context, key string, rev interface{}, opts ...*FindOption) (hit bool, err error) {
	opt := mc.mergeFindOptions(opts...)

	cv, ok := mc.cache.Get(opt.BuildKey(key))
	if !ok {
		return ok, nil
	}

	if err := iCopy(cv, rev); err != nil {
		return false, err
	}

	return true, nil
}

// FindOneRaw implements Cache
func (mc *memoryCache) FindOneRaw(_ context.Context, key string, opts ...*FindOption) (value string, hit bool, err error) {
	opt := mc.mergeFindOptions(opts...)

	v, ok := mc.cache.Get(opt.BuildKey(key))
	if !ok {
		return "", ok, nil
	}

	sv, ok := v.(string)
	if !ok {
		return "", true, fmt.Errorf("hit result value is not expect value")
	}

	return sv, true, nil
}

// FindOrSet implements Cache
func (mc *memoryCache) FindOrSet(ctx context.Context, key string, rev interface{}, finder Finder, opts ...*FindOrSetOption) (err error) {
	opt := mc.mergeFindOrSetOption(opts...)
	ok, _ := mc.FindOne(ctx, key, rev, opt.FindOpt)
	if ok {
		return nil
	}

	res, err := finder(ctx)
	if err != nil {
		return err
	}

	_ = mc.cache.SetWithTTL(opt.FindOpt.BuildKey(key), res, 0, opt.SaveOption.RealTTL())

	return iCopy(res, rev)
}

// FindOrSetRaw implements Cache
func (mc *memoryCache) FindOrSetRaw(ctx context.Context, key string, finder StringFinder, opts ...*FindOrSetOption) (string, error) {
	opt := mc.mergeFindOrSetOption(opts...)
	rkey := opt.FindOpt.BuildKey(key)

	value, ok := mc.cache.Get(rkey)
	if ok {
		if rv, yes := value.(string); yes {
			return rv, nil
		}
	}

	fv, err := finder(ctx)
	if err != nil {
		return "", err
	}

	_ = mc.cache.SetWithTTL(rkey, fv, int64(len(fv)), opt.SaveOption.RealTTL())

	return fv, err
}

// SaveMany implements Cache
func (mc *memoryCache) SaveMany(_ context.Context, kvs map[string]interface{}, opts ...*SaveOption) error {
	opt := mc.mergeSaveOptions(opts...)
	for key, value := range kvs {
		_ = mc.cache.SetWithTTL(opt.BuildKey(key), value, 0, opt.RealTTL())
	}

	return nil
}

// SaveManyRaw implements Cache
func (mc *memoryCache) SaveManyRaw(_ context.Context, kvs map[string]string, opts ...*SaveOption) error {
	opt := mc.mergeSaveOptions(opts...)
	for key, value := range kvs {
		_ = mc.cache.SetWithTTL(opt.BuildKey(key), value, int64(len(value)), opt.RealTTL())
	}

	return nil
}

// SaveOne implements Cache
func (mc *memoryCache) SaveOne(_ context.Context, key string, val interface{}, opts ...*SaveOption) error {
	opt := mc.mergeSaveOptions(opts...)

	if ok := mc.cache.SetWithTTL(opt.BuildKey(key), val, 0, opt.RealTTL()); !ok {
		return fmt.Errorf("set memory cache fail, key %s", key)
	}

	return nil
}

// SaveOneRaw implements Cache
func (mc *memoryCache) SaveOneRaw(_ context.Context, key string, value string, opts ...*SaveOption) error {
	opt := mc.mergeSaveOptions(opts...)
	if ok := mc.cache.SetWithTTL(opt.BuildKey(key), value, int64(len(value)), opt.RealTTL()); !ok {
		return fmt.Errorf("set memory cache fail,key %s", key)
	}

	return nil
}

func (mc *memoryCache) DeleteMany(_ context.Context, key []string, opts ...*DeleteOption) (int64, error) {
	opt := mc.mergeDeleteOptions(opts...)
	rm := int64(0)
	for _, v := range key {
		mc.cache.Del(opt.BuildKey(v))
		rm++
	}

	return rm, nil
}

// iCopy 从具有相同值类型的一个接口中copy值到另一个接口的值类型中
func iCopy(from, to interface{}) error {
	rvTo := reflect.ValueOf(to)
	if rvTo.Kind() != reflect.Pointer || rvTo.IsNil() {
		return fmt.Errorf("rev argument must be a pointer, but was a %s", rvTo.Kind())
	}

	rvFrom := reflect.ValueOf(from)
	rtFrom := reflect.TypeOf(from)
	rtTo := reflect.TypeOf(to)

	if rvFrom.Kind() == reflect.Pointer || rvTo.IsNil() {
		if rtFrom != rtTo {
			return fmt.Errorf("parse fail: the receive value type %s no't eq the cache value type %s", rtTo, rtFrom)
		}

		rvTo.Elem().Set(rvFrom.Elem())

		return nil
	}

	if rvet := rvTo.Elem().Type(); rvet != rtFrom {
		return fmt.Errorf("parse fail: the receive value type %s is't eq the cache value type %s", rvet, rtFrom)
	}

	rvTo.Elem().Set(rvFrom)

	return nil
}

// NewMemoryCache 创建内存缓存对象
func NewMemoryCache(cfg *ristretto.Config, opts ...MemoryOption) (MemCache, error) {
	cache, err := ristretto.NewCache(cfg)
	if err != nil {
		return nil, err
	}

	o := &memoryOptions{
		base: &options{
			ttl:       defaultTTL,
			ttlOffset: 0,
			encoder:   codec{},
			decoder:   codec{},
		},
	}

	for _, fn := range opts {
		fn(o)
	}

	for _, fn := range o.o {
		fn(o.base)
	}

	return &memoryCache{
		cache:     cache,
		o:         o,
		saveOpt:   o.base.saveOption(),
		findOpt:   o.base.findOtion(),
		deleteOpt: &DeleteOption{KeyPrefix: o.base.keyPrefix},
	}, nil
}

func NewMemoryCacheWithCfg(cfg *MemoryCacheCfg) (MemCache, error) {
	return NewMemoryCache(
		&ristretto.Config{
			MaxCost:     cfg.MaxCost,
			BufferItems: cfg.BufferItems,
			NumCounters: cfg.NumCounters,
		},
		MemoryOptionWithBase(
			WithKeyPrefix(cfg.KeyPrefix),
			WithDefaultTTL(cfg.DefaultTTL),
			WithTTLOffset(cfg.TTLOffset),
		),
	)
}

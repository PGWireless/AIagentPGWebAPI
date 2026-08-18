package cache

import (
	"context"
	"fmt"
	"net"
	"reflect"
	"time"

	"github.com/go-redis/redis/extra/redisotel/v8"
	"github.com/go-redis/redis/v8"
	semconv "go.opentelemetry.io/otel/semconv/v1.7.0"
)

type RedisOption func(*redisOptions)

func RedisOptionWithBase(opts ...Option) RedisOption {
	return func(ro *redisOptions) {
		ro.o = append(ro.o, opts...)
	}
}

func RedisOptionWithOptionConfigure(fn func(*redis.Options)) RedisOption {
	return func(ro *redisOptions) {
		fn(ro.redisOpt)
	}
}

func RedisOptionWithClusterOptionConfigure(fn func(*redis.ClusterOptions)) RedisOption {
	return func(ro *redisOptions) {
		fn(ro.clusterOpt)
	}
}

type redisOptions struct {
	base *options
	o    []Option

	redisOpt   *redis.Options
	clusterOpt *redis.ClusterOptions
}

type redisCache struct {
	o *redisOptions
	c redisClient

	saveOpt   *SaveOption
	findOpt   *FindOption
	deleteOpt *DeleteOption
}

func NewRedisCache(uri string, opts ...RedisOption) (Cache, error) {
	ro, err := redis.ParseURL(uri)
	if err != nil {
		return nil, err
	}

	o := &redisOptions{
		base: &options{
			ttl:       defaultTTL,
			ttlOffset: 0,
			encoder:   codec{},
			decoder:   codec{},
		},
		redisOpt:   ro,
		clusterOpt: &redis.ClusterOptions{},
	}
	for _, fn := range opts {
		fn(o)
	}

	for _, fn := range o.o {
		fn(o.base)
	}

	rc := &redisCache{
		o:         o,
		c:         newRedisClient(o),
		saveOpt:   o.base.saveOption(),
		findOpt:   o.base.findOtion(),
		deleteOpt: &DeleteOption{KeyPrefix: o.base.keyPrefix},
	}

	return rc, nil
}

func NewRedisClusterCache(addrs []string, opts ...RedisOption) (Cache, error) {
	o := &redisOptions{
		base: &options{
			ttl:       defaultTTL,
			ttlOffset: 0,
			encoder:   codec{},
			decoder:   codec{},
		},
		redisOpt: &redis.Options{},
		clusterOpt: &redis.ClusterOptions{
			Addrs: addrs,
		},
	}

	for _, fn := range opts {
		fn(o)
	}
	for _, fn := range o.o {
		fn(o.base)
	}

	rc := &redisCache{
		o:         o,
		c:         redis.NewClusterClient(o.clusterOpt),
		saveOpt:   o.base.saveOption(),
		findOpt:   o.base.findOtion(),
		deleteOpt: &DeleteOption{KeyPrefix: o.base.keyPrefix},
	}

	return rc, nil
}

func (rc *redisCache) FindOne(ctx context.Context, key string, rev interface{}, opts ...*FindOption) (hit bool, err error) {
	opt := rc.findOpt
	if len(opts) > 0 {
		topts := append([]*FindOption{opt}, opts...)
		opt = MergeFindOptions(topts...)
	}

	var val []byte
	val, err = rc.c.Get(ctx, opt.BuildKey(key)).Bytes()
	if err == redis.Nil {
		return false, nil
	} else if err != nil {
		return false, err
	}

	return true, opt.Unmarshal(val, rev)
}

func (rc *redisCache) FindOneRaw(ctx context.Context, key string, opts ...*FindOption) (string, bool, error) {
	opt := rc.findOpt
	if len(opts) > 0 {
		topts := append([]*FindOption{opt}, opts...)
		opt = MergeFindOptions(topts...)
	}

	value, err := rc.c.Get(ctx, opt.BuildKey(key)).Result()
	if err == nil {
		return value, true, nil
	}
	if err == redis.Nil {
		return value, false, nil
	}

	return value, false, err
}

func (rc *redisCache) FindMany(ctx context.Context, keys []string, rev interface{}, opts ...*FindOption) error {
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

	elememtType := sliceVal.Type().Elem()

	opt := rc.findOpt
	if len(opts) > 0 {
		topts := append([]*FindOption{opt}, opts...)
		opt = MergeFindOptions(topts...)
	}

	rKeys := make([]string, len(keys))
	for i, v := range keys {
		rKeys[i] = opt.BuildKey(v)
	}

	ret, err := rc.c.MGet(ctx, rKeys...).Result()
	if err != nil {
		return err
	}

	index := 0
	for _, item := range ret {
		if item == nil {
			continue
		}

		si, ok := item.(string)
		if !ok {
			continue
		}

		if sliceVal.Len() == index {
			elem := reflect.New(elememtType)
			sliceVal = reflect.Append(sliceVal, elem.Elem())
			sliceVal = sliceVal.Slice(0, sliceVal.Cap())
		}

		cur := sliceVal.Index(index).Addr().Interface()

		if err := opt.Unmarshal([]byte(si), cur); err != nil {
			return err
		}

		index++
	}

	rv.Elem().Set(sliceVal.Slice(0, index))

	return nil
}

func (rc *redisCache) FindManyRaw(ctx context.Context, keys []string, opts ...*FindOption) (map[string]string, error) {
	opt := rc.findOpt
	if len(opts) > 0 {
		topts := append([]*FindOption{opt}, opts...)
		opt = MergeFindOptions(topts...)
	}

	rKeys := make([]string, len(keys))
	for i, v := range keys {
		rKeys[i] = opt.BuildKey(v)
	}

	data, err := rc.c.MGet(ctx, rKeys...).Result()
	if err != nil {
		return nil, err
	}
	res := make(map[string]string, len(data))
	for i := 0; i < len(keys); i++ {
		if data[i] == nil {
			continue
		}
		if val, ok := data[i].(string); ok {
			res[keys[i]] = val
		}
	}

	return res, nil
}

func (rc *redisCache) SaveOne(ctx context.Context, key string, val interface{}, opts ...*SaveOption) error {
	opt := rc.saveOpt
	if len(opts) > 0 {
		topts := append([]*SaveOption{rc.saveOpt}, opts...)
		opt = MergeSaveOptions(topts...)
	}

	buf, err := opt.Marshal(val)
	if err != nil {
		return err
	}

	return rc.c.Set(ctx, opt.BuildKey(key), buf, opt.RealTTL()).Err()
}

func (rc *redisCache) SaveOneRaw(ctx context.Context, key, value string, opts ...*SaveOption) error {
	opt := rc.saveOpt
	if len(opts) > 0 {
		topts := append([]*SaveOption{opt}, opts...)
		opt = MergeSaveOptions(topts...)
	}

	return rc.c.Set(ctx, opt.BuildKey(key), value, opt.RealTTL()).Err()
}

func (rc *redisCache) SaveMany(ctx context.Context, kvs map[string]interface{}, opts ...*SaveOption) error {
	opt := rc.saveOpt
	if len(opts) > 0 {
		topts := append([]*SaveOption{opt}, opts...)
		opt = MergeSaveOptions(topts...)
	}

	values := make(map[string][]byte, len(kvs))
	for k, v := range kvs {
		d, err := opt.Marshal(v)
		if err != nil {
			return err
		}

		values[opt.BuildKey(k)] = d
	}

	ttl := opt.RealTTL()
	if ttl == 0 {
		return rc.c.MSet(ctx, values).Err()
	}

	for k, v := range values {
		if err := rc.c.Set(ctx, k, v, ttl).Err(); err != nil {
			return err
		}
	}

	return nil
}

func (rc *redisCache) SaveManyRaw(ctx context.Context, kvs map[string]string, opts ...*SaveOption) error {
	opt := rc.saveOpt
	if len(opts) > 0 {
		topts := append([]*SaveOption{opt}, opts...)
		opt = MergeSaveOptions(topts...)
	}

	values := make([]string, len(kvs)*2)
	var index int
	for k, v := range kvs {
		values[index] = opt.BuildKey(k)
		values[index+1] = v
		index += 2
	}

	ttl := opt.RealTTL()
	if ttl == 0 {
		return rc.c.MSet(ctx, values).Err()
	}

	for i := 0; i < len(values); i += 2 {
		if err := rc.c.Set(ctx, values[i], values[i+1], ttl).Err(); err != nil {
			return err
		}
	}

	return nil
}

func (rc *redisCache) DeleteOne(ctx context.Context, key string, opts ...*DeleteOption) error {
	opt := rc.deleteOpt
	if len(opts) > 0 {
		topts := append([]*DeleteOption{opt}, opts...)
		opt = MergeDeleteOptions(topts...)
	}

	return rc.c.Del(ctx, opt.BuildKey(key)).Err()
}

func (rc *redisCache) DeleteMany(ctx context.Context, keys []string, opts ...*DeleteOption) (int64, error) {
	opt := rc.deleteOpt
	if len(opts) > 0 {
		topts := append([]*DeleteOption{opt}, opts...)
		opt = MergeDeleteOptions(topts...)
	}

	rKeys := make([]string, len(keys))
	for i, v := range keys {
		rKeys[i] = opt.BuildKey(v)
	}

	return rc.c.Del(ctx, rKeys...).Result()
}

func (rc *redisCache) FindOrSet(ctx context.Context, key string, rev interface{}, finder Finder, opts ...*FindOrSetOption) (err error) {
	opt := &FindOrSetOption{FindOpt: rc.findOpt, SaveOption: rc.saveOpt}
	if len(opts) > 0 {
		topts := append([]*FindOrSetOption{opt}, opts...)
		opt = MergeFindOrSetOptions(topts...)
	}

	rKey := opt.FindOpt.BuildKey(key)

	var value []byte
	value, err = rc.c.Get(ctx, rKey).Bytes()
	if err == nil {
		return opt.FindOpt.Unmarshal(value, rev)
	}
	if err != redis.Nil {
		return err
	}

	_rev, err := finder(ctx)
	if err != nil {
		return err
	}

	reflect.Indirect(reflect.ValueOf(rev)).Set(reflect.Indirect(reflect.ValueOf(_rev)))
	value, err = opt.SaveOption.Marshal(_rev)
	if err != nil {
		return err
	}

	return rc.c.Set(ctx, rKey, value, opt.SaveOption.RealTTL()).Err()
}

func (rc *redisCache) FindOrSetRaw(ctx context.Context, key string, finder StringFinder, opts ...*FindOrSetOption) (string, error) {
	opt := &FindOrSetOption{FindOpt: rc.findOpt, SaveOption: rc.saveOpt}
	if len(opts) > 0 {
		topts := append([]*FindOrSetOption{opt}, opts...)
		opt = MergeFindOrSetOptions(topts...)
	}

	rKey := opt.FindOpt.BuildKey(key)
	value, err := rc.c.Get(ctx, rKey).Result()
	if err == nil {
		return value, nil
	}
	if err != redis.Nil {
		return "", err
	}

	value, err = finder(ctx)
	if err != nil {
		return "", err
	}

	err = rc.c.Set(ctx, rKey, value, opt.SaveOption.RealTTL()).Err()

	return value, err
}

type redisClient interface {
	Get(context.Context, string) *redis.StringCmd
	MGet(context.Context, ...string) *redis.SliceCmd
	Set(context.Context, string, interface{}, time.Duration) *redis.StatusCmd
	MSet(context.Context, ...interface{}) *redis.StatusCmd
	Del(context.Context, ...string) *redis.IntCmd
}

func newRedisClient(opt *redisOptions) *redis.Client {
	c := redis.NewClient(opt.redisOpt)
	if opt.base != nil && opt.base.traceProvider != nil {
		h, p, err := net.SplitHostPort(opt.redisOpt.Addr)
		if err != nil {
			h = opt.redisOpt.Addr
		}
		if h == "" {
			h = "localhost"
		}
		if p == "" {
			p = "6379"
		}

		th := redisotel.NewTracingHook(
			redisotel.WithAttributes(semconv.NetPeerNameKey.String(h), semconv.NetPeerPortKey.String(p)),
			redisotel.WithTracerProvider(opt.base.traceProvider),
		)

		c.AddHook(th)
	}

	return c
}

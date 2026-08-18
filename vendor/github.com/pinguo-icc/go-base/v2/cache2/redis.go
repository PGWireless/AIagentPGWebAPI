package cache2

import (
	"context"
	"errors"
	"fmt"
	"net"
	"reflect"
	"time"

	klog "github.com/go-kratos/kratos/v2/log"
	"github.com/redis/go-redis/extra/redisotel/v9"
	"github.com/redis/go-redis/v9"
	semconv "go.opentelemetry.io/otel/semconv/v1.7.0"
	"go.opentelemetry.io/otel/trace"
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

type RedisCache[T any] struct {
	o         *redisOptions
	c         redisClient
	logHelper *klog.Helper

	saveOpt   *SaveOption
	findOpt   *FindOption
	deleteOpt *DeleteOption
}

func NewRedisCachePointer[T any](c *redis.Client, logger klog.Logger, opts ...RedisOption) (*RedisCache[T], error) {
	cache, err := NewRedisCache[T](c, logger, opts...)
	if err != nil {
		return nil, err
	}
	return cache.(*RedisCache[T]), nil
}

func NewRedisCache[T any](c *redis.Client, logger klog.Logger, opts ...RedisOption) (Cache[T], error) {

	o := &redisOptions{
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

	rc := &RedisCache[T]{
		o:         o,
		c:         c,
		logHelper: klog.NewHelper(logger),
		saveOpt:   o.base.saveOption(),
		findOpt:   o.base.findOtion(),
		deleteOpt: &DeleteOption{KeyPrefix: o.base.keyPrefix},
	}

	return rc, nil
}

func NewClusterCachePointer[T any](c *redis.ClusterClient, logger klog.Logger, opts ...RedisOption) (*RedisCache[T], error) {
	cache, err := NewClusterCache[T](c, logger, opts...)
	if err != nil {
		return nil, err
	}
	return cache.(*RedisCache[T]), nil
}

func NewClusterCache[T any](c *redis.ClusterClient, logger klog.Logger, opts ...RedisOption) (Cache[T], error) {
	o := &redisOptions{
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

	rc := &RedisCache[T]{
		o:         o,
		c:         c,
		logHelper: klog.NewHelper(logger),
		saveOpt:   o.base.saveOption(),
		findOpt:   o.base.findOtion(),
		deleteOpt: &DeleteOption{KeyPrefix: o.base.keyPrefix},
	}

	return rc, nil
}

func (rc *RedisCache[T]) unmarshalByInitResultVariable(rev T, opt *FindOption, data []byte, unmarshal UnmarshalFunc) (T, error) {
	var err error
	if opt.InitResultVariable != nil && *opt.InitResultVariable {
		rt := reflect.TypeOf(rev)
		if rt.Kind() != reflect.Ptr {
			return rev, errors.New("redis.InitResultVariable.rev.kind is not point")
		}
		revI := reflect.New(rt.Elem()).Interface()
		var ok bool
		if rev, ok = revI.(T); !ok {
			return rev, errors.New("redis.InitResultVariable.rev type is not T")
		}

		err = unmarshal(data, rev)

		return rev, err
	}

	err = unmarshal(data, &rev)

	return rev, err
}

func (rc *RedisCache[T]) findMergeOpt(opts ...*FindOption) *FindOption {
	opt := rc.findOpt
	if len(opts) > 0 {
		tOpts := append([]*FindOption{opt}, opts...)
		opt = MergeFindOptions(tOpts...)
	}

	return opt
}

func (rc *RedisCache[T]) FindOne(ctx context.Context, key string, opts ...*FindOption) (rev T, err error) {
	val, err := rc.FindOneRaw(ctx, key, opts...)
	if err != nil {
		return rev, err
	}

	if val == nil {
		return rev, nil
	}

	opt := rc.findMergeOpt(opts...)

	return rc.unmarshalByInitResultVariable(rev, opt, val, opt.Unmarshal)
}

func (rc *RedisCache[T]) FindOneRaw(ctx context.Context, key string, opts ...*FindOption) (rev []byte, err error) {
	opt := rc.findMergeOpt(opts...)
	var val []byte
	val, err = rc.c.Get(ctx, opt.BuildKey(key)).Bytes()
	if err == redis.Nil {
		return nil, nil
	} else if err != nil {
		return nil, err
	}

	return val, nil

}

var (
	ErrKeyNotFound = errors.New("key not found")
	ErrEmptyValue  = errors.New("value is empty")
)

func (rc *RedisCache[T]) Find(ctx context.Context, key string, opts ...*FindOption) (result T, err error) {
	opt := rc.findMergeOpt(opts...)
	val, err := rc.c.Get(ctx, opt.BuildKey(key)).Bytes()
	if err != nil {
		if err == redis.Nil {
			return result, ErrKeyNotFound
		}
		return result, err
	}
	if len(val) == 0 {
		return result, ErrEmptyValue
	}
	return rc.unmarshalByInitResultVariable(result, opt, val, opt.Unmarshal)
}

func (rc *RedisCache[T]) genKeys(opt *FindOption, keys []string) []string {
	rKeys := make([]string, len(keys))
	for i, v := range keys {
		rKeys[i] = opt.BuildKey(v)
	}

	return rKeys
}

func (rc *RedisCache[T]) FindMGet(ctx context.Context, keys []string, opts ...*FindOption) ([]interface{}, *FindOption, error) {
	opt := rc.findMergeOpt(opts...)

	rKeys := rc.genKeys(opt, keys)
	var ret = make([]interface{}, 0, len(rKeys))
	var err error
	if _, ok := rc.c.(*redis.ClusterClient); !ok {
		ret, err = rc.c.MGet(ctx, rKeys...).Result()
		return ret, opt, err

	}

	pipe := rc.c.Pipeline()
	for _, key := range rKeys {
		pipe.Get(ctx, key)
	}

	cmds, err := pipe.Exec(ctx)

	if err != nil && err != redis.Nil {
		return nil, nil, err
	}

	for _, cmdI := range cmds {
		if cmdI.Err() != nil {
			ret = append(ret, cmdI.Err())
			continue
		}
		cmd := cmdI.(*redis.StringCmd)
		ret = append(ret, cmd.Val())
	}

	return ret, opt, nil
}

func (rc *RedisCache[T]) FindMany(ctx context.Context, keys []string, opts ...*FindOption) (rev []T, notFoundKeys []string, err error) {
	ret, opt, err := rc.FindMGet(ctx, keys, opts...)

	if err != nil {
		return nil, nil, err
	}
	rev = make([]T, 0, len(ret))
	notFoundKeys = make([]string, 0, 0)

	for index, item := range ret {
		if item == nil || item == redis.Nil {
			notFoundKeys = append(notFoundKeys, keys[index])
			continue
		}

		si, ok := item.(string)
		if !ok {
			continue
		}

		var cur T
		cur, err = rc.unmarshalByInitResultVariable(cur, opt, []byte(si), opt.Unmarshal)
		if err != nil {
			return nil, nil, err
		}

		rev = append(rev, cur)
	}

	return rev, notFoundKeys, nil
}

func (rc *RedisCache[T]) FindManyRaw(ctx context.Context, keys []string, opts ...*FindOption) (map[string]string, []string, error) {
	data, _, err := rc.FindMGet(ctx, keys, opts...)
	if err != nil {
		return nil, nil, err
	}
	res := make(map[string]string, len(data))
	notFoundKeys := make([]string, 0, 0)
	for i := 0; i < len(keys); i++ {
		if data[i] == nil {
			notFoundKeys = append(notFoundKeys, keys[i])
			continue
		}
		if val, ok := data[i].(string); ok {
			res[keys[i]] = val
		}
	}

	return res, notFoundKeys, nil
}

func (rc *RedisCache[T]) SaveMergeOption(opts ...*SaveOption) *SaveOption {
	opt := rc.saveOpt
	if len(opts) > 0 {
		tOpts := append([]*SaveOption{rc.saveOpt}, opts...)
		opt = MergeSaveOptions(tOpts...)
	}

	return opt
}

func (rc *RedisCache[T]) SaveOne(ctx context.Context, key string, val T, opts ...*SaveOption) (err error) {

	opt := rc.SaveMergeOption(opts...)

	exec := func(ctx context.Context) error {
		if opt.RawSave != nil && *opt.RawSave {
			return rc.c.Set(ctx, opt.BuildKey(key), val, opt.RealTTL()).Err()
		}

		buf, err := opt.Marshal(val)
		if err != nil {
			return err
		}

		return rc.c.Set(ctx, opt.BuildKey(key), buf, opt.RealTTL()).Err()
	}

	if opt.SyncSave != nil && *opt.SyncSave {
		return exec(ctx)
	}

	asyncCtx := rc.TraceContext(ctx)
	go func(ctx context.Context) {
		logger := rc.logHelper.WithContext(ctx)
		defer func() {
			if errR := recover(); errR != nil {
				err = fmt.Errorf("RedisCache SaveOne recover err:%+v", errR)
				logger.Log(klog.LevelError, "msg", err.Error())
			}
		}()

		if err := exec(ctx); err != nil {
			logger.Log(klog.LevelError, "RedisCache SaveOne exec err", err.Error())
		}
	}(asyncCtx)

	return nil
}

func (rc *RedisCache[T]) SaveMany(ctx context.Context, kvs map[string]T, opts ...*SaveOption) (err error) {
	opt := rc.SaveMergeOption(opts...)
	exec := func(ctx context.Context) (err error) {
		ttl := opt.RealTTL()
		for k, v := range kvs {
			if opt.RawSave != nil && *opt.RawSave {
				if err = rc.c.Set(ctx, opt.BuildKey(k), v, ttl).Err(); err != nil {
					return err
				}
			} else {
				buf, err := opt.Marshal(v)
				if err != nil {
					return err
				}
				if err = rc.c.Set(ctx, opt.BuildKey(k), buf, ttl).Err(); err != nil {
					return err
				}
			}

		}

		return nil
	}

	if opt.SyncSave != nil && *opt.SyncSave {
		return exec(ctx)
	}

	asyncCtx := rc.TraceContext(ctx)
	go func(ctx context.Context) {
		logger := rc.logHelper.WithContext(ctx)
		defer func() {
			if errR := recover(); errR != nil {
				err = fmt.Errorf("RedisCache SaveMany recover err:%+v", errR)
				logger.Log(klog.LevelError, "msg", err.Error())

			}
		}()
		if err := exec(ctx); err != nil {
			logger.Log(klog.LevelError, "RedisCache SaveMany exec err", err.Error())
		}
	}(asyncCtx)

	return nil
}

func (rc *RedisCache[T]) deleteMergeOption(opts ...*DeleteOption) *DeleteOption {
	opt := rc.deleteOpt
	if len(opts) > 0 {
		tOpts := append([]*DeleteOption{opt}, opts...)
		opt = MergeDeleteOptions(tOpts...)
	}

	return opt
}

func (rc *RedisCache[T]) DeleteOne(ctx context.Context, key string, opts ...*DeleteOption) error {
	opt := rc.deleteMergeOption(opts...)

	return rc.c.Del(ctx, opt.BuildKey(key)).Err()
}

func (rc *RedisCache[T]) DeleteMany(ctx context.Context, keys []string, opts ...*DeleteOption) (int64, error) {
	opt := rc.deleteMergeOption(opts...)

	rKeys := make([]string, len(keys))
	for i, v := range keys {
		rKeys[i] = opt.BuildKey(v)
	}

	if _, ok := rc.c.(*redis.ClusterClient); !ok {
		return rc.c.Del(ctx, rKeys...).Result()
	}
	pipe := rc.c.Pipeline()

	for _, k := range rKeys {
		pipe.Del(ctx, k)

	}
	cmds, err := pipe.Exec(ctx)
	if err != nil && err != redis.Nil {
		return 0, err
	}
	var retNum int64
	for _, cmdI := range cmds {
		if cmdI.Err() != nil {
			continue
		}
		retNum++
	}

	return retNum, nil

}

func (rc *RedisCache[T]) findOrSetOption(opts ...*FindOrSetOption) *FindOrSetOption {
	opt := &FindOrSetOption{FindOpt: rc.findOpt, SaveOption: rc.saveOpt}
	if len(opts) > 0 {
		tOpts := append([]*FindOrSetOption{opt}, opts...)
		opt = MergeFindOrSetOptions(tOpts...)
	}

	return opt
}

func (rc *RedisCache[T]) FindOrSet(ctx context.Context, key string, finder Finder, opts ...*FindOrSetOption) (rev T, err error) {
	opt := rc.findOrSetOption(opts...)
	rKey := opt.FindOpt.BuildKey(key)

	var value []byte
	value, err = rc.c.Get(ctx, rKey).Bytes()
	if err == nil {
		return rc.unmarshalByInitResultVariable(rev, opt.FindOpt, value, opt.FindOpt.Unmarshal)
	}

	if err != redis.Nil {
		if opt.FindOpt.FindOrSetIgnore != nil && *opt.FindOpt.FindOrSetIgnore {
			rc.logHelper.WithContext(ctx).Log(klog.LevelWarn, "msg", "FindOrSet get err", err.Error())
		} else {
			return rev, err
		}
	}

	revF, err := finder(ctx)
	if err != nil {
		return rev, err
	}

	exec := func(ctx context.Context) (retB []byte, err error) {
		retB, err = opt.SaveOption.Marshal(revF)
		if err != nil {
			return retB, err

		}
		err = rc.c.Set(ctx, rKey, retB, opt.SaveOption.RealTTL()).Err()

		return retB, err

	}
	revT, ok := revF.(T)
	if !ok {
		return rev, errors.New("RedisCache FindOrSet finder ret not T")
	}
	if opt.SaveOption.SyncSave != nil && *opt.SaveOption.SyncSave {
		_, err = exec(ctx)
		if err != nil {
			return rev, err
		}

		return revT, err
	}

	asyncCtx := rc.TraceContext(ctx)
	go func(ctx context.Context) {
		logger := rc.logHelper.WithContext(ctx)
		defer func() {
			if errR := recover(); errR != nil {
				err = fmt.Errorf("RedisCache FindOrSet recover err:%+v", errR)
				logger.Log(klog.LevelError, "msg", err.Error())
			}
		}()

		if _, err = exec(ctx); err != nil {
			logger.Log(klog.LevelWarn, "RedisCache FindOrSet exec", err.Error())
		}

	}(asyncCtx)

	return revT, nil
}

func (rc *RedisCache[T]) FindOrSetRaw(ctx context.Context, key string, finder ByteFinder, opts ...*FindOrSetOption) (rev []byte, err error) {
	opt := rc.findOrSetOption(opts...)
	rKey := opt.FindOpt.BuildKey(key)

	rev, err = rc.c.Get(ctx, rKey).Bytes()
	if err == nil {
		return rev, err
	}

	if err != redis.Nil {
		if opt.FindOpt.FindOrSetIgnore != nil && *opt.FindOpt.FindOrSetIgnore {
			rc.logHelper.WithContext(ctx).Log(klog.LevelWarn, "msg", "FindOrSet get err", err.Error())
		} else {
			return rev, err
		}
	}

	rev, err = finder(ctx)
	if err != nil {
		return rev, err
	}

	exec := func(ctx context.Context) (retB []byte, err error) {
		err = rc.c.Set(ctx, rKey, rev, opt.SaveOption.RealTTL()).Err()

		return retB, err

	}

	if opt.SaveOption.SyncSave != nil && *opt.SaveOption.SyncSave {
		_, err = exec(ctx)

		return rev, err
	}

	asyncCtx := context.Background()
	go func(ctx context.Context) {
		logger := rc.logHelper.WithContext(ctx)
		defer func() {
			if errR := recover(); errR != nil {
				err = fmt.Errorf("RedisCache FindOrSetRaw recover err:%+v", errR)
				logger.Log(klog.LevelError, "msg", err.Error())
			}
		}()

		if _, err = exec(ctx); err != nil {
			logger.Log(klog.LevelWarn, "RedisCache FindOrSetRaw exec", err.Error())
		}

	}(asyncCtx)

	return rev, nil
}

func (rc *RedisCache[T]) RPush(ctx context.Context, key string, v T, opts ...*SaveOption) (err error) {
	opt := rc.SaveMergeOption(opts...)
	if opt.RawSave != nil && *opt.RawSave {
		return rc.c.RPush(ctx, opt.BuildKey(key), v).Err()
	}

	buf, err := opt.Marshal(v)
	if err != nil {
		return err
	}

	return rc.c.RPush(ctx, opt.BuildKey(key), buf).Err()
}

func (rc *RedisCache[T]) LPush(ctx context.Context, key string, v T, opts ...*SaveOption) (err error) {
	opt := rc.SaveMergeOption(opts...)
	if opt.RawSave != nil && *opt.RawSave {
		return rc.c.LPush(ctx, opt.BuildKey(key), v).Err()
	}

	buf, err := opt.Marshal(v)
	if err != nil {
		return err
	}

	return rc.c.LPush(ctx, opt.BuildKey(key), buf).Err()
}

func (rc *RedisCache[T]) RPopRaw(ctx context.Context, key string, opts ...*FindOption) (ret []byte, err error) {
	opt := rc.findMergeOpt(opts...)
	retCmd := rc.c.RPop(ctx, opt.BuildKey(key))

	return retCmd.Bytes()
}

func (rc *RedisCache[T]) LPopRaw(ctx context.Context, key string, opts ...*FindOption) (ret []byte, err error) {
	opt := rc.findMergeOpt(opts...)
	retCmd := rc.c.LPop(ctx, opt.BuildKey(key))

	return retCmd.Bytes()
}

func (rc *RedisCache[T]) RPop(ctx context.Context, key string, opts ...*FindOption) (ret T, err error) {
	retS, err := rc.RPopRaw(ctx, key, opts...)
	if err != nil {
		return ret, err
	}

	opt := rc.findMergeOpt(opts...)
	ret, err = rc.unmarshalByInitResultVariable(ret, opt, retS, opt.Unmarshal)

	return ret, err
}

func (rc *RedisCache[T]) LPop(ctx context.Context, key string, opts ...*FindOption) (ret T, err error) {
	retS, err := rc.LPopRaw(ctx, key, opts...)
	if err != nil {
		return ret, err
	}

	opt := rc.findMergeOpt(opts...)
	ret, err = rc.unmarshalByInitResultVariable(ret, opt, retS, opt.Unmarshal)

	return ret, err
}

func (rc *RedisCache[T]) BRPopRaw(ctx context.Context, keys []string, timeout time.Duration, opts ...*FindOption) (rets map[string]string, err error) {
	opt := rc.findMergeOpt(opts...)
	fKeys := make([]string, 0, len(keys))
	for _, key := range keys {
		fKeys = append(fKeys, opt.BuildKey(key))
	}

	retCmd := rc.c.BRPop(ctx, timeout, fKeys...)
	ret, err := retCmd.Result()
	if err != nil {
		return nil, err
	}

	rets = make(map[string]string)

	for k, v := range ret {
		if k%2 == 1 {
			continue
		}
		rets[v] = ret[k+1]

	}
	return rets, nil

}

func (rc *RedisCache[T]) BLPopRaw(ctx context.Context, keys []string, timeout time.Duration, opts ...*FindOption) (rets map[string]string, err error) {
	opt := rc.findMergeOpt(opts...)
	fKeys := make([]string, 0, len(keys))
	for _, key := range keys {
		fKeys = append(fKeys, opt.BuildKey(key))
	}

	retCmd := rc.c.BLPop(ctx, timeout, fKeys...)
	ret, err := retCmd.Result()
	if err != nil {
		return nil, err
	}

	rets = make(map[string]string)

	for k, v := range ret {
		if k%2 == 1 {
			continue
		}
		rets[v] = ret[k+1]

	}
	return rets, nil

}

func (rc *RedisCache[T]) BRPop(ctx context.Context, keys []string, timeout time.Duration, opts ...*FindOption) (rets map[string]T, err error) {
	retS, err := rc.BRPopRaw(ctx, keys, timeout, opts...)
	if err != nil {
		return rets, err
	}

	opt := rc.findMergeOpt(opts...)
	rets = make(map[string]T)
	for k, v := range retS {
		var retV T
		if retV, err = rc.unmarshalByInitResultVariable(retV, opt, []byte(v), opt.Unmarshal); err != nil {
			return rets, err
		}
		rets[k] = retV
	}

	return rets, err
}

func (rc *RedisCache[T]) BLPop(ctx context.Context, keys []string, timeout time.Duration, opts ...*FindOption) (rets map[string]T, err error) {
	retS, err := rc.BLPopRaw(ctx, keys, timeout, opts...)
	if err != nil {
		return rets, err
	}

	opt := rc.findMergeOpt(opts...)
	rets = make(map[string]T)
	for k, v := range retS {
		var retV T
		if retV, err = rc.unmarshalByInitResultVariable(retV, opt, []byte(v), opt.Unmarshal); err != nil {
			return rets, err
		}
		rets[k] = retV
	}

	return rets, err
}
func (rc *RedisCache[T]) Publish(ctx context.Context, channel string, message T, opts ...*SaveOption) error {
	opt := rc.SaveMergeOption(opts...)
	data, err := opt.Marshal(message)
	if err != nil {
		return err
	}

	return rc.c.Publish(ctx, opt.BuildKey(channel), data).Err()
}

func (rc *RedisCache[T]) Subscribe(ctx context.Context, channel []string, opts ...*FindOption) (<-chan T, error) {
	opt := rc.findMergeOpt(opts...)
	channels := make([]string, 0, len(channel))
	for _, c := range channel {
		channels = append(channels, opt.BuildKey(c))
	}
	pubsub := rc.c.Subscribe(ctx, channels...)
	ch := make(chan T)

	go func() {
		defer pubsub.Close()
		defer close(ch)

		for {
			msg, err := pubsub.ReceiveMessage(ctx)
			if err != nil {
				rc.logHelper.WithContext(ctx).Log(klog.LevelError, "msg", "RedisCache Subscribe ReceiveMessage err", err.Error())
				return
			}

			var retV T
			retV, err = rc.unmarshalByInitResultVariable(retV, opt, []byte(msg.Payload), opt.Unmarshal)
			if err != nil {
				rc.logHelper.WithContext(ctx).Log(klog.LevelError, "msg", "RedisCache Subscribe unmarshal err", err.Error())
				continue
			}

			select {
			case <-ctx.Done():
				return
			case ch <- retV:
			}
		}
	}()

	return ch, nil
}

func (rc *RedisCache[T]) SubscribeRaw(ctx context.Context, channel []string, opts ...*FindOption) (<-chan []byte, error) {
	opt := rc.findMergeOpt(opts...)
	channels := make([]string, 0, len(channel))
	for _, c := range channel {
		channels = append(channels, opt.BuildKey(c))
	}
	pubsub := rc.c.Subscribe(ctx, channels...)
	ch := make(chan []byte)

	go func() {
		defer pubsub.Close()
		defer close(ch)

		for {
			msg, err := pubsub.ReceiveMessage(ctx)
			if err != nil {
				rc.logHelper.WithContext(ctx).Log(klog.LevelError, "msg", "RedisCache SubscribeRaw ReceiveMessage err", err.Error())
				return
			}

			select {
			case <-ctx.Done():
				return
			case ch <- []byte(msg.Payload):
			}
		}
	}()

	return ch, nil
}

func (rc *RedisCache[T]) Incr(ctx context.Context, key string, opts ...*SaveOption) (int64, error) {
	opt := rc.SaveMergeOption(opts...)
	return rc.c.Incr(ctx, opt.BuildKey(key)).Result()
}

func (rc *RedisCache[T]) IncrBy(ctx context.Context, key string, value int64, opts ...*SaveOption) (int64, error) {
	opt := rc.SaveMergeOption(opts...)
	return rc.c.IncrBy(ctx, opt.BuildKey(key), value).Result()
}

func (rc *RedisCache[T]) IncrByFloat(ctx context.Context, key string, value float64, opts ...*SaveOption) (float64, error) {
	opt := rc.SaveMergeOption(opts...)
	return rc.c.IncrByFloat(ctx, opt.BuildKey(key), value).Result()
}

func (rc *RedisCache[T]) Decr(ctx context.Context, key string, opts ...*SaveOption) (int64, error) {
	opt := rc.SaveMergeOption(opts...)
	return rc.c.Decr(ctx, opt.BuildKey(key)).Result()
}

func (rc *RedisCache[T]) SetExpire(ctx context.Context, key string, opts ...*SaveOption) error {
	opt := rc.SaveMergeOption(opts...)
	return rc.c.Expire(ctx, opt.BuildKey(key), opt.RealTTL()).Err()
}

func (rc *RedisCache[T]) TraceContext(ctx context.Context) context.Context {
	newCtx := context.Background()

	return trace.ContextWithSpan(newCtx, trace.SpanFromContext(ctx))
}

type redisClient interface {
	Get(context.Context, string) *redis.StringCmd
	MGet(context.Context, ...string) *redis.SliceCmd
	Set(context.Context, string, interface{}, time.Duration) *redis.StatusCmd
	MSet(context.Context, ...interface{}) *redis.StatusCmd
	Del(context.Context, ...string) *redis.IntCmd
	Pipeline() redis.Pipeliner
	RPush(ctx context.Context, key string, values ...interface{}) *redis.IntCmd
	LPush(ctx context.Context, key string, values ...interface{}) *redis.IntCmd
	RPop(ctx context.Context, key string) *redis.StringCmd
	LPop(ctx context.Context, key string) *redis.StringCmd
	BRPop(ctx context.Context, timeout time.Duration, keys ...string) *redis.StringSliceCmd
	BLPop(ctx context.Context, timeout time.Duration, keys ...string) *redis.StringSliceCmd
	Publish(ctx context.Context, channel string, message any) *redis.IntCmd
	Subscribe(ctx context.Context, channels ...string) *redis.PubSub
	Incr(ctx context.Context, key string) *redis.IntCmd
	IncrBy(ctx context.Context, key string, value int64) *redis.IntCmd
	IncrByFloat(ctx context.Context, key string, value float64) *redis.FloatCmd
	Decr(ctx context.Context, key string) *redis.IntCmd
	Expire(ctx context.Context, key string, expiration time.Duration) *redis.BoolCmd
}

// NewRedisClusterClient
// uri: redis://user:password@localhost:6789?dial_timeout=3&read_timeout=6s&addr=localhost:6790&addr=localhost:6791
func NewRedisClusterClient(uri string, opts ...RedisOption) (*redis.ClusterClient, error) {
	ro, err := redis.ParseClusterURL(uri)
	if err != nil {
		return nil, err
	}
	ro.DisableIndentity = true
	opt := &redisOptions{
		base: &options{
			ttl:       defaultTTL,
			ttlOffset: 0,
			encoder:   codec{},
			decoder:   codec{},
		},
		redisOpt:   &redis.Options{},
		clusterOpt: ro,
	}
	for _, fn := range opts {
		fn(opt)
	}

	for _, fn := range opt.o {
		fn(opt.base)
	}

	c := redis.NewClusterClient(opt.clusterOpt)
	if opt.base != nil && opt.base.traceProvider != nil {

		_ = redisotel.InstrumentTracing(
			c,
			redisotel.WithTracerProvider(opt.base.traceProvider),
		)

	}

	return c, nil
}

func NewRedisClient(uri string, opts ...RedisOption) (*redis.Client, error) {
	ro, err := redis.ParseURL(uri)
	if err != nil {
		return nil, err
	}

	opt := &redisOptions{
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
		fn(opt)
	}

	for _, fn := range opt.o {
		fn(opt.base)
	}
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

		_ = redisotel.InstrumentTracing(
			c,
			redisotel.WithAttributes(semconv.NetPeerNameKey.String(h), semconv.NetPeerPortKey.String(p)),
			redisotel.WithTracerProvider(opt.base.traceProvider),
		)

	}

	return c, nil
}

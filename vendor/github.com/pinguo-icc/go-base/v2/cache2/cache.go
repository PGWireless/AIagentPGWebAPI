package cache2

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"io"
	"time"

	"go.opentelemetry.io/otel/trace"
)

var DefaultCodec = &codec{}

type CacheBase[T any] interface {
	// FindOne 查找单条数据，将结果解码后返回
	FindOne(ctx context.Context, key string, opts ...*FindOption) (rev T, err error)
	// FindMany 查找多条数据，将结果解码后返回
	FindMany(ctx context.Context, keys []string, opts ...*FindOption) (rev []T, notFoundKeys []string, err error)
	// SaveOne 保存单条数据，数据写缓存
	// SaveOption.Sync 设置同步写或者异步写，默认异步写
	// SaveOption.RawSave 设置无编码写入，默认为编码写入
	SaveOne(ctx context.Context, key string, val T, opts ...*SaveOption) (err error)
	// SaveMany 保存多条数据，数据编码后再写缓存
	// SaveOption.Sync 设置同步写或者异步写，默认异步写
	// SaveOption.RawSave 设置无编码写入，默认为编码写入
	SaveMany(ctx context.Context, kvs map[string]T, opts ...*SaveOption) (err error)
	// DeleteOne 删除单条数据
	DeleteOne(ctx context.Context, key string, opts ...*DeleteOption) error
	// DeleteMany 删除多条数据
	DeleteMany(ctx context.Context, keys []string, opts ...*DeleteOption) (int64, error)
	// FindOrSet 查找数据，当数据不存在时写入数据
	// SaveOption.Sync 设置同步写或者异步写，默认异步写
	// SaveOption.RawSave 设置无编码写入，默认为编码写入
	FindOrSet(ctx context.Context, key string, finder Finder, opts ...*FindOrSetOption) (rev T, err error)
	// FindOneRaw 查找单条数据，将结果返回
	FindOneRaw(ctx context.Context, key string, opts ...*FindOption) (rev []byte, err error)
	// FindOrSetRaw 查找数据，当数据不存在时写入数据
	// SaveOption.Sync 设置同步写或者异步写，默认异步写
	// SaveOption.RawSave 设置无编码写入，默认为编码写入
	FindOrSetRaw(ctx context.Context, key string, finder ByteFinder, opts ...*FindOrSetOption) (rev []byte, err error)
}

// Cache cache interface
type Cache[T any] interface {
	CacheBase[T]
	// FindManyRaw 查找多条数据，将结果返回
	FindManyRaw(ctx context.Context, keys []string, opts ...*FindOption) (map[string]string, []string, error)
	// RPush 从尾部加入数据到队列
	RPush(ctx context.Context, key string, v T, opts ...*SaveOption) (err error)
	// LPush 从头部加入数据到队列
	LPush(ctx context.Context, key string, v T, opts ...*SaveOption) (err error)
	// RPop 从尾部获取数据，并反序列化数据类型
	RPop(ctx context.Context, key string, opts ...*FindOption) (ret T, err error)
	// LPop 从头部获取数据，并反序列化数据类型
	LPop(ctx context.Context, key string, opts ...*FindOption) (ret T, err error)
	// RPopRaw 从尾部获取原始数据
	RPopRaw(ctx context.Context, key string, opts ...*FindOption) (ret []byte, err error)
	// LPopRaw 从头部获取原始数据
	LPopRaw(ctx context.Context, key string, opts ...*FindOption) (ret []byte, err error)
	// BRPop 从尾部获取数据，并反序列化数据类型(阻塞 直到拿到数据获取timeout过期)
	BRPop(ctx context.Context, keys []string, timeout time.Duration, opts ...*FindOption) (rets map[string]T, err error)
	// BLPop 从头部获取数据，并反序列化数据类型(阻塞 直到拿到数据获取timeout过期)
	BLPop(ctx context.Context, keys []string, timeout time.Duration, opts ...*FindOption) (rets map[string]T, err error)
	// BLPopRaw 从头部获取数据，并反序列化数据类型(阻塞 直到拿到数据获取timeout过期)
	BLPopRaw(ctx context.Context, keys []string, timeout time.Duration, opts ...*FindOption) (rets map[string]string, err error)
	// BRPopRaw 从尾部获取原始数据(阻塞 直到拿到数据获取timeout过期)
	BRPopRaw(ctx context.Context, keys []string, timeout time.Duration, opts ...*FindOption) (rets map[string]string, err error)
	// Publish 发布消息
	Publish(ctx context.Context, channel string, message T, opts ...*SaveOption) error
	// Subscribe 订阅消息
	Subscribe(ctx context.Context, channel []string, opts ...*FindOption) (<-chan T, error)
	// SubscribeRaw 订阅原始消息
	SubscribeRaw(ctx context.Context, channel []string, opts ...*FindOption) (<-chan []byte, error)
	// Incr 自增
	Incr(ctx context.Context, key string, opts ...*SaveOption) (int64, error)
	// IncrBy 按指定值自增
	IncrBy(ctx context.Context, key string, value int64, opts ...*SaveOption) (int64, error)
	// IncrByFloat 按指定浮点值自增
	IncrByFloat(ctx context.Context, key string, value float64, opts ...*SaveOption) (float64, error)
	// Decr 自减
	Decr(ctx context.Context, key string, opts ...*SaveOption) (int64, error)
	// SetExpire 设置过期时间
	SetExpire(ctx context.Context, key string, opts ...*SaveOption) error
}

type (
	Finder     = func(context.Context) (interface{}, error)
	ByteFinder = func(context.Context) ([]byte, error)
)

type Option func(*options)

// 数据编码方式，默认使用 JSON
type Marshaler interface {
	Marshal(interface{}) ([]byte, error)
}
type UnmarshalFunc func([]byte, interface{}) error

// 数据解码方式，默认使用 JSON
type Unmarshaler interface {
	Unmarshal([]byte, interface{}) error
}

type codec struct{}

func (codec) Marshal(v interface{}) ([]byte, error) { return json.Marshal(v) }

func (codec) Unmarshal(d []byte, rev interface{}) error { return json.Unmarshal(d, rev) }

// WithKeyPrefix 缓存 key 前缀
func WithKeyPrefix(p string) Option {
	return func(o *options) {
		kp := KeyPrefix(p)
		o.keyPrefix = &kp
	}
}

// WithDefaultTTL 缓存生存时间，默认为 10 分钟
func WithDefaultTTL(ttl time.Duration) Option {
	return func(o *options) {
		o.ttl = ttl
	}
}

// WithTTLOffset 缓存生存时间偏移量，小于 5秒时不生效，且仅延长生存时间
func WithTTLOffset(sec int) Option {
	return func(o *options) {
		o.ttlOffset = sec
	}
}

// WithCodec 数据编、解码函数，默认使用 JSON
func WithCodec(marshaler Marshaler, unmarshaler Unmarshaler) Option {
	return func(o *options) {
		o.encoder = marshaler
		o.decoder = unmarshaler
	}
}

// WithTraceProvider 添加链路追踪provider
func WithTraceProvider(provider trace.TracerProvider) Option {
	return func(o *options) {
		o.traceProvider = provider
	}
}

const (
	defaultTTL   = 10 * time.Minute
	minTTLOffset = 5
)

type options struct {
	keyPrefix *KeyPrefix
	ttl       time.Duration
	ttlOffset int

	encoder       Marshaler
	decoder       Unmarshaler
	traceProvider trace.TracerProvider
}

func (o *options) saveOption() *SaveOption {
	return &SaveOption{
		KeyPrefix: o.keyPrefix,
		TTL:       &o.ttl,
		TTLOffset: &o.ttlOffset,
		Marshaler: o.encoder,
	}
}

func (o *options) findOtion() *FindOption {
	return &FindOption{
		KeyPrefix:   o.keyPrefix,
		Unmarshaler: o.decoder,
	}
}

type KeyPrefix string

func (k *KeyPrefix) BuildKey(key string) string {
	if k != nil && *k != "" {
		return string(*k) + key
	}

	return key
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

func NewGzipCodec(marshaler Marshaler, unmarshaler Unmarshaler) gzipCodec {
	return gzipCodec{
		Marshaler:   marshaler,
		Unmarshaler: unmarshaler,
	}
}

type gzipCodec struct {
	Marshaler
	Unmarshaler
}

func (g gzipCodec) Marshal(v interface{}) ([]byte, error) {
	d, err := g.Marshaler.Marshal(v)
	if err != nil {
		return nil, err
	}

	buf := bytes.NewBuffer(nil)
	gw := gzip.NewWriter(buf)

	_, err = gw.Write(d)
	if err != nil {
		return nil, err
	}

	if err := gw.Close(); err != nil {
		return nil, err
	}

	return buf.Bytes(), nil
}

func (g gzipCodec) Unmarshal(data []byte, rev interface{}) error {
	r := bytes.NewReader(data)
	gr, err := gzip.NewReader(r)
	if err != nil {
		return err
	}

	ud, err := io.ReadAll(gr)
	if err != nil {
		return err
	}
	if err := gr.Close(); err != nil {
		return err
	}

	return g.Unmarshaler.Unmarshal(ud, rev)
}

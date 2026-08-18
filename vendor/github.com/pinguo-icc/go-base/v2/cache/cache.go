package cache

import (
	"context"
	"encoding/json"
	"time"

	"go.opentelemetry.io/otel/trace"
)

// Cache cache interface
type Cache interface {
	// FindOne 查找单条数据，将结果解码后返回
	FindOne(ctx context.Context, key string, rev interface{}, opts ...*FindOption) (hit bool, err error)
	// FindOneRaw 查找单条数据，返回原始数据内容
	FindOneRaw(ctx context.Context, key string, opts ...*FindOption) (value string, hit bool, err error)
	// FindMany 查找多条数据，将结果解码后返回
	FindMany(ctx context.Context, keys []string, rev interface{}, opts ...*FindOption) error
	// FindManyRaw 查找多条数据，返回原始数据内容
	FindManyRaw(ctx context.Context, keys []string, opts ...*FindOption) (map[string]string, error)
	// SaveOne 保存单条数据，数据编码后再写缓存
	SaveOne(ctx context.Context, key string, val interface{}, opts ...*SaveOption) error
	// SaveOneRaw 保存单条数据，不对数据编码
	SaveOneRaw(ctx context.Context, key, value string, opts ...*SaveOption) error
	// SaveMany 保存多条数据，数据编码后再写缓存
	SaveMany(ctx context.Context, kvs map[string]interface{}, opts ...*SaveOption) error
	// SaveManyRaw 保存多条数据，不对写入数据编码
	SaveManyRaw(ctx context.Context, kvs map[string]string, opts ...*SaveOption) error
	// DeleteOne 删除单条数据
	DeleteOne(ctx context.Context, key string, opts ...*DeleteOption) error
	// DeleteMany 删除多条数据
	DeleteMany(ctx context.Context, keys []string, opts ...*DeleteOption) (removed int64, err error)
	// FindOrSet 查找数据，当数据不存在时写入数据
	FindOrSet(ctx context.Context, key string, rev interface{}, finder Finder, opt ...*FindOrSetOption) (err error)
	// FindOrSetRaw 查找数据，当数据不存在里写入数据（不对数据编、解码）
	FindOrSetRaw(ctx context.Context, key string, finder StringFinder, opt ...*FindOrSetOption) (value string, err error)
}

type (
	Finder       = func(context.Context) (interface{}, error)
	StringFinder = func(context.Context) (string, error)
)

type Option func(*options)

// 数据编码方式，默认使用 JSON
type Marshaler interface {
	Marshal(interface{}) ([]byte, error)
}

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

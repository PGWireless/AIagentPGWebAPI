package components

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"reflect"

	"github.com/bluele/gcache"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/golang/protobuf/proto"
	"github.com/golang/snappy"
	"github.com/pinguo-icc/go-base/v2/cache2"
	"go.opentelemetry.io/otel/trace"

	fdapi "github.com/pinguo-icc/field-definitions/api"
	fdsdk "github.com/pinguo-icc/field-definitions/sdk"
	"github.com/pinguo-icc/go-base/v2/cache"
	"github.com/redis/go-redis/v9"

	"github.com/pinguo-icc/operational-materials-v2-svc/internal/infrastructure/conf"
)

func NewRedisClusterClient(cfg *conf.CacheV2, provider trace.TracerProvider) (*redis.ClusterClient, error) {
	opts := CacheOpt2(cfg, provider)

	client, err := cache2.NewRedisClusterClient(cfg.Driver, opts...)
	if err != nil {
		return nil, err
	}
	cmd := client.Ping(context.Background())
	if err = cmd.Err(); err != nil {
		return nil, err
	}

	return client, nil
}

func NewFieldDefinitionsCacheClient(cfg *conf.Bootstrap, fdClient fdapi.FieldDefinitionsClient, logger log.Logger) (fdsdk.FieldDefinitionCacheClient, error) {
	return fdsdk.NewFieldDefinition(
		fdClient,
		logger,
		fdsdk.WithPageSize(cfg.FdCacheConfig.PageSize),
		fdsdk.WithLogLevel(cfg.FdCacheConfig.LogLevel),
		fdsdk.WithIntervalMillSecond(cfg.FdCacheConfig.IntervalMillSecond),
		fdsdk.WithTimerSecond(cfg.FdCacheConfig.TimerSecond),
	)
}

func NewMemoryCache(cfg *conf.CacheBuilderConfig) (cache.MemCache, error) {
	return cache.NewGMemoryCache(&cache.GCacheConfig{
		MaxNumber: 100000,
		Type:      gcache.TYPE_LRU,
	},
		cache.WithDefaultTTL(cfg.TTL),
	)
}

func CacheOpt2(cfg *conf.CacheV2, provider trace.TracerProvider) []cache2.RedisOption {
	codecOpt := cache2.WithCodec(jsonCodec{}, jsonCodec{})

	if cfg.Gzip {
		gzCodec := gzipCodec{
			Marshaler:   jsonCodec{},
			Unmarshaler: jsonCodec{},
		}
		codecOpt = cache2.WithCodec(gzCodec, gzCodec)
	}

	opt := cache2.RedisOptionWithBase(
		cache2.WithKeyPrefix(cfg.KeyPrefix),
		cache2.WithDefaultTTL(cfg.TTL),
		cache2.WithTTLOffset(cfg.TTLOffset),
		cache2.WithTraceProvider(provider),
		codecOpt,
	)

	return []cache2.RedisOption{opt}
}

type jsonCodec struct{}

func (jsonCodec) Marshal(v interface{}) ([]byte, error) { return json.Marshal(v) }

func (jsonCodec) Unmarshal(data []byte, rev interface{}) error { return json.Unmarshal(data, rev) }

var ProtoCodecWithGzip = gzipCodec{
	Marshaler:   protoCodec{},
	Unmarshaler: protoCodec{},
}

var ProtoPlaceCodecWithGzip = snappyCodec{
	Marshaler:   protoPlaceCodec{},
	Unmarshaler: protoPlaceCodec{},
}

var ProtoPlaceCodecWithSnappy = snappyCodec{
	Marshaler:   protoCodec{},
	Unmarshaler: protoCodec{},
}

type protoCodec struct{}

func (protoCodec) Marshal(v interface{}) ([]byte, error) {
	rv, ok := v.(proto.Message)
	if !ok {
		return nil, fmt.Errorf("is not proto message")
	}

	return proto.Marshal(rv)
}

func (protoCodec) Unmarshal(data []byte, rev interface{}) error {
	rv, ok := rev.(proto.Message)
	if !ok {
		fmt.Errorf("is not proto message")
	}

	return proto.Unmarshal(data, rv)
}

type protoPlaceCodec struct{}

func (protoPlaceCodec) Marshal(v interface{}) ([]byte, error) {
	rv, ok := v.([]byte)
	if !ok {
		return nil, fmt.Errorf("is not proto message")
	}

	return rv, nil
}

func (protoPlaceCodec) Unmarshal(data []byte, rev interface{}) error {
	reflect.Indirect(reflect.ValueOf(rev)).Set(reflect.Indirect(reflect.ValueOf(data)))

	return nil
}

type gzipCodec struct {
	cache.Marshaler
	cache.Unmarshaler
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

type snappyCodec struct {
	cache.Marshaler
	cache.Unmarshaler
}

func (g snappyCodec) Marshal(v interface{}) ([]byte, error) {
	d, err := g.Marshaler.Marshal(v)
	if err != nil {
		return nil, err
	}

	return snappy.Encode(nil, d), nil

}

func (g snappyCodec) Unmarshal(data []byte, rev interface{}) error {
	ud, err := snappy.Decode(nil, data)
	if err != nil {
		return err
	}

	return g.Unmarshaler.Unmarshal(ud, rev)
}

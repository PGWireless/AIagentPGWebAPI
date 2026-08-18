package components

import (
	"github.com/go-kratos/kratos/v2/log"
	fieldvalue "github.com/pinguo-icc/field-definitions/pkg/fieldvalue2"
	"github.com/pinguo-icc/go-base/v2/cache2"
	"github.com/pinguo-icc/operational-materials-v2-svc/internal/infrastructure/conf"
	"github.com/redis/go-redis/v9"
	"go.opentelemetry.io/otel/trace"
)

type PlacePlaceResponseV4Cache struct {
	cache2.Cache[*fieldvalue.PlaceResponse]
}

func NewPlacePlaceResponseV4Cache(cfg *conf.CacheV2, logger log.Logger, provider trace.TracerProvider, client *redis.ClusterClient) *PlacePlaceResponseV4Cache {
	opt := CacheOpt2(cfg, provider)
	cc, _ := cache2.NewClusterCache[*fieldvalue.PlaceResponse](client, logger, opt...)

	return &PlacePlaceResponseV4Cache{
		Cache: cc,
	}
}

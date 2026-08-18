package components

import (
	"fmt"
	"strings"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/pinguo-icc/go-base/v2/cache"
	bCache "github.com/pinguo-icc/operational-basic-svc/pkg/cache"
	"go.mongodb.org/mongo-driver/mongo"

	"github.com/pinguo-icc/operational-materials-v2-svc/internal/infrastructure/conf"
)

func NewCacheRemoveHandler(c *mongo.Client, ca cache.Cache, cfg *conf.Bootstrap, l log.Logger) (*bCache.CacheRemoveHandler, error) {
	// 同时监听多个库
	return bCache.NewCacheRemoveHandler(
		c,
		fmt.Sprintf("(%s|%s)", cfg.MongoDB.Database, cfg.MongoDB.Database),
		ca,
		bCache.WithLogger(l),
	)
}

type MemCacheRemoveHandler struct {
	*bCache.CacheRemoveHandler
}

func NewMemCacheRemoveHandler(c *mongo.Client, ca cache.MemCache, cacheBuilder *conf.CacheBuilderConfig, cfg *conf.Bootstrap, l log.Logger) (*MemCacheRemoveHandler, error) {
	r, err := bCache.NewCacheRemoveHandler(
		c,
		fmt.Sprintf("(%s)", strings.ToLower(cfg.MongoDB.Database)),
		ca,
		bCache.WithLogger(l),
	)
	if err != nil {
		return nil, err
	}
	return &MemCacheRemoveHandler{
		r,
	}, nil
}

package cache

import (
	"context"
	"strings"
	"time"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/pinguo-icc/go-base/v2/cache"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type ChangeStreamsOption func(*changeStreamsOptions)

func WithLogger(logger log.Logger) ChangeStreamsOption {
	return func(cso *changeStreamsOptions) {
		cso.logger = log.NewHelper(logger)
	}
}

type changeStreamsOptions struct {
	logger    *log.Helper
	dbPattern string
}

type CacheRemoveHandler struct {
	c      *mongo.Client
	cache  cache.Cache
	opt    *changeStreamsOptions
	dbName string
}

func NewCacheRemoveHandler(c *mongo.Client, dbName string, ca cache.Cache, opts ...ChangeStreamsOption) (*CacheRemoveHandler, error) {
	opt := &changeStreamsOptions{
		logger:    log.NewHelper(log.DefaultLogger),
		dbPattern: `^[a-zA-Z0-9]+_[a-zA-Z]+_` + dbName + "$",
	}
	for _, fn := range opts {
		fn(opt)
	}

	cw, err := CacheWrapper(ca, Background)
	if err != nil {
		return nil, err
	}

	return &CacheRemoveHandler{
		c:      c,
		cache:  cw,
		opt:    opt,
		dbName: dbName,
	}, nil
}

func (c *CacheRemoveHandler) Run(ctx context.Context) (stopListen chan struct{}, err error) {
	pipe := mongo.Pipeline{
		{{Key: "$match", Value: bson.M{
			"ns.db":         primitive.Regex{Pattern: c.opt.dbPattern},
			"operationType": bson.M{"$in": []string{"update", "replace", "delete"}},
		}}},
	}
	opt := options.ChangeStream().SetStartAtOperationTime(&primitive.Timestamp{
		T: uint32(time.Now().Add(-time.Minute).Unix()), // 从一分钟前的事件开始监听
	})
	cs, err := c.c.Watch(ctx, pipe, opt)
	if err != nil {
		return nil, err
	}
	stopListen = make(chan struct{})
	go func() {
		defer close(stopListen)
		c.listenStream(ctx, cs)
	}()

	return stopListen, nil
}

func (c *CacheRemoveHandler) listenStream(ctx context.Context, s *mongo.ChangeStream) {
	c.opt.logger.Infof("opBasic.pkg.cache: start listening streams for: *_*_%s", c.dbName)
	for s.Next(ctx) {
		event := new(changeEvent)
		if err := s.Decode(event); err != nil {
			c.opt.logger.Warnf("decode change streams event failed, err=%+v", err)
		} else {
			c.handleEvent(ctx, event)
		}
	}
}

func (c *CacheRemoveHandler) handleEvent(ctx context.Context, event *changeEvent) {
	c.opt.logger.Infow(
		"event", event.OperationType,
		"ns", event.NS.DB+"."+event.NS.Coll,
		"id", event.DocumentKey.ID,
		"msg", "streamEvent")

	dbNames := strings.SplitN(event.NS.DB, "_", 3)
	if len(dbNames) != 3 {
		c.opt.logger.Warnf("invalid database name, got: %q", event.NS.DB)
		return
	}

	var cacheKey string
	switch id := event.DocumentKey.ID.(type) {
	case string:
		cacheKey = id
	case primitive.ObjectID:
		cacheKey = id.Hex()
	default:
		c.opt.logger.Warnf("invalid document _id, got: %+v", id)
		return
	}

	err := c.cache.DeleteOne(WithCachePrefix(ctx, dbNames[0], dbNames[1], event.NS.Coll), cacheKey)
	if err != nil {
		c.opt.logger.Errorw("cacheKey", cacheKey, "err", err, "msg", "cache delete error")
	}
}

// https://www.mongodb.com/docs/v4.4/reference/change-events/
type changeEvent struct {
	OperationType string
	NS            struct {
		DB   string `bson:"db"`
		Coll string
	} `bson:"ns"`
	DocumentKey struct {
		ID interface{} `bson:"_id"`
	}
}

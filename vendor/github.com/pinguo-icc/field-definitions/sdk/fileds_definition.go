package sdk

import (
	"context"
	"sync"
	"time"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/pinguo-icc/go-base/v2/cachesimple"
	"github.com/pinguo-icc/operational-basic-svc/pkg/denv"

	"github.com/pinguo-icc/field-definitions/api"
)

type FieldDefinitionCacheClient interface {
	FindFieldsDefinition(ctx context.Context, in *api.FindFieldsDefinitionRequest, opts ...FindOption) (*api.FieldsDefinition, error)
}

type FieldDefinitionOption func(*fieldDefinitionOption)

type fieldDefinitionOption struct {
	timerSecond        int
	intervalMillSecond int
	logLevel           string // 日志级别:debug,info,warn,error
	pageSize           int
}

func WithTimerSecond(timerSecond int) FieldDefinitionOption {
	return func(fdo *fieldDefinitionOption) {
		fdo.timerSecond = timerSecond
	}
}

func WithIntervalMillSecond(intervalMillSecond int) FieldDefinitionOption {
	return func(fdo *fieldDefinitionOption) {
		fdo.intervalMillSecond = intervalMillSecond
	}
}

func WithLogLevel(logLevel string) FieldDefinitionOption {
	return func(fdo *fieldDefinitionOption) {
		fdo.logLevel = logLevel
	}
}

func WithPageSize(pageSize int) FieldDefinitionOption {
	return func(fdo *fieldDefinitionOption) {
		fdo.pageSize = pageSize
	}
}

type FindOption func(*findOption)
type findOption struct {
	useCache bool
}

func WithUseCacheOption(useCache bool) FindOption {
	return func(fdo *findOption) {
		fdo.useCache = useCache
	}
}

type fieldDefinition struct {
	client api.FieldDefinitionsClient
	logger log.Logger
	option *fieldDefinitionOption
	cache  cachesimple.AutoRefreshCache[cachesimple.EnvKey, *api.FieldsDefinition]
	fdLock sync.Mutex
}

func NewFieldDefinition(client api.FieldDefinitionsClient, logger log.Logger, opts ...FieldDefinitionOption) (FieldDefinitionCacheClient, error) {
	opt := &fieldDefinitionOption{}
	for _, f := range opts {
		f(opt)
	}

	s := &fieldDefinition{
		client: client,
		logger: logger,
		option: opt,
	}

	acOpts := cachesimple.WithCommonOption[cachesimple.EnvKey, *api.FieldsDefinition](
		cachesimple.WithRefresher[cachesimple.EnvKey, *api.FieldsDefinition](s.refresher),
		cachesimple.WithRefreshTimerDu[cachesimple.EnvKey, *api.FieldsDefinition](time.Second*time.Duration(s.option.timerSecond)),
		cachesimple.WithRefreshInterval[cachesimple.EnvKey, *api.FieldsDefinition](time.Millisecond*time.Duration(s.option.intervalMillSecond)),
		cachesimple.WithLogLevelStr[cachesimple.EnvKey, *api.FieldsDefinition](s.option.logLevel),
		cachesimple.WithIdentifier[cachesimple.EnvKey, *api.FieldsDefinition]("FieldDefinition"),
		cachesimple.WithPageSize[cachesimple.EnvKey, *api.FieldsDefinition](s.option.pageSize),
	)
	cache, err := cachesimple.NewSimpleAutoRefreshCache[cachesimple.EnvKey, *api.FieldsDefinition](logger, acOpts)
	if err != nil {
		return nil, err
	}
	s.cache = cache
	return s, nil
}

func (s *fieldDefinition) FindFieldsDefinition(ctx context.Context, in *api.FindFieldsDefinitionRequest, opts ...FindOption) (*api.FieldsDefinition, error) {
	opt := &findOption{
		useCache: true,
	}
	for _, f := range opts {
		f(opt)
	}
	if !opt.useCache {
		return s.client.FindFieldsDefinition(ctx, in)
	}

	appId, env := denv.EnvFromIncomingContext(ctx)
	key := cachesimple.NewEnvKey(appId, env, in.Id)
	cacheValue, err := s.cache.Get(key)
	if err == nil && cacheValue != nil {
		return cacheValue, nil
	}

	s.fdLock.Lock()
	defer s.fdLock.Unlock()
	cacheValue, err = s.cache.Get(key)
	if err == nil && cacheValue != nil {
		return cacheValue, nil
	}

	dbValue, err := s.client.FindFieldsDefinition(ctx, in)
	if err != nil {
		return nil, err
	}
	if dbValue == nil {
		// 不缓存数据库不存在的数据，如果有攻击再考虑缓存
		return nil, nil
	}
	err = s.cache.Set(key, dbValue)
	if err != nil {
		return nil, err
	}
	return dbValue, nil

}

func (s *fieldDefinition) refresher(ctx context.Context, keys []cachesimple.EnvKey, del func(k cachesimple.EnvKey) error, set func(cachesimple.EnvKey, *api.FieldsDefinition) error) error {
	getById := func(targetId string, entities []*api.FieldsDefinition) *api.FieldsDefinition {
		for _, en := range entities {
			if en.Id == targetId {
				return en
			}
		}
		return nil
	}
	groupedKeys := cachesimple.GroupEnvKeys(keys)
	for _, group := range groupedKeys {
		in := &api.FindFieldsDefinitionByIDsRequest{
			Id: group.Keys,
		}
		//每次使用新的 ctx，否则会 append，其他服务有判断大于1个返回空的 scope 和 env
		scopeCtx := denv.AppendEnvToOutgoing(context.Background(), group.Scope, group.Env)
		response, err := s.client.FindFieldsDefinitionByIDs(scopeCtx, in)
		if err != nil {
			return err
		}

		for _, key := range group.Keys {
			dbValue := getById(key, response.Entities)
			if dbValue == nil {
				del(cachesimple.NewEnvKey(group.Scope, group.Env, key))
			} else {
				set(cachesimple.NewEnvKey(group.Scope, group.Env, key), dbValue)
			}
		}

	}
	return nil
}

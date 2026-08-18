package denv

import (
	"context"
	"sync"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// DatabaseSelector mongo database selector
type DatabaseSelector interface {
	// get database depends on appID, env
	// if cache used, opts ignored
	Database(ctx context.Context, opts ...*options.DatabaseOptions) *mongo.Database

	// get realtime database name
	Name(ctx context.Context) string
}

type DatabaseSelectorOption func(*databaseSelectorOptions)

// WithEnvAcquirement set appID, env acquirement method
func WithEnvAcquirement(ec EnvAcquirement) DatabaseSelectorOption {
	return func(co *databaseSelectorOptions) {
		co.ec = ec
	}
}

// WithDBPrefix set collection prefix builder
// default format is: appId_env_xxxx
func WithDBPrefix(fn func(appID, env string) string) DatabaseSelectorOption {
	return func(co *databaseSelectorOptions) {
		co.dbPrefix = fn
	}
}

// WithCache wether enable collection instance cache
// if cache enabled, `*options.CollectionOptions` will be ignored
func WithCache(enable bool) DatabaseSelectorOption {
	return func(co *databaseSelectorOptions) {
		co.cache = enable
	}
}

type databaseSelectorOptions struct {
	ec       EnvAcquirement
	dbPrefix func(appID, env string) string
	cache    bool
}

func (cp databaseSelectorOptions) realDatabaseName(ctx context.Context, basicName string) string {
	appID, env := cp.ec(ctx)
	if appID == "" {
		return basicName
	}
	return cp.dbPrefix(appID, env) + basicName
}

func defaultDBPrefix(appID, env string) string {
	return appID + "_" + env + "_"
}

func NewDatabaseSelector(client *mongo.Client, basicDBName string, opts ...DatabaseSelectorOption) DatabaseSelector {
	opt := &databaseSelectorOptions{
		ec:       DefaultEnvAcquirement,
		dbPrefix: defaultDBPrefix,
	}
	for _, fn := range opts {
		fn(opt)
	}

	ds := &databaseSelector{
		c:         client,
		basicName: basicDBName,
		opt:       opt,
	}

	if opt.cache {
		return &databaseSelectorWithCache{
			DatabaseSelector: ds,
			d:                make(map[string]*mongo.Database),
		}
	}

	return ds
}

type databaseSelector struct {
	c         *mongo.Client
	basicName string
	opt       *databaseSelectorOptions
}

func (ds *databaseSelector) Database(ctx context.Context, opts ...*options.DatabaseOptions) *mongo.Database {
	return ds.c.Database(ds.opt.realDatabaseName(ctx, ds.basicName), opts...)
}

func (ds *databaseSelector) Name(ctx context.Context) string {
	return ds.opt.realDatabaseName(ctx, ds.basicName)
}

type databaseSelectorWithCache struct {
	DatabaseSelector
	d  map[string]*mongo.Database
	mu sync.RWMutex
}

func (csc *databaseSelectorWithCache) Database(ctx context.Context, _ ...*options.DatabaseOptions) *mongo.Database {
	name := csc.Name(ctx)
	csc.mu.RLock()
	if c, ok := csc.d[name]; ok {
		csc.mu.RUnlock()
		return c
	}
	csc.mu.RUnlock()

	c := csc.DatabaseSelector.Database(ctx)
	csc.mu.Lock()
	defer csc.mu.Unlock()

	csc.d[name] = c
	return c
}

// CollectionSelector mongodb collection selector
type CollectionSelector interface {
	Collection(ctx context.Context, opts ...*options.CollectionOptions) *mongo.Collection
}

type CollectionSelectorOption func(*collectionSelectorOptions)

// WithCollectionCache
func WithCollectionCache(enable bool) CollectionSelectorOption {
	return func(cso *collectionSelectorOptions) {
		cso.cache = enable
	}
}

func NewCollectionSelector(ds DatabaseSelector, collectionName string, opts ...CollectionSelectorOption) CollectionSelector {
	opt := &collectionSelectorOptions{}
	for _, fn := range opts {
		fn(opt)
	}

	if opt.cache {
		return &collectionSelectorWithCache{
			name:             collectionName,
			DatabaseSelector: ds,
			d:                make(map[string]*mongo.Collection),
		}
	}

	return &collectionSelector{
		name:             collectionName,
		DatabaseSelector: ds,
	}
}

type collectionSelectorOptions struct {
	cache bool
}

type collectionSelector struct {
	name string
	DatabaseSelector
}

func (cs *collectionSelector) Collection(ctx context.Context, opts ...*options.CollectionOptions) *mongo.Collection {
	return cs.Database(ctx).Collection(cs.name, opts...)
}

type collectionSelectorWithCache struct {
	DatabaseSelector
	name string
	d    map[string]*mongo.Collection
	mu   sync.RWMutex
}

func (csc *collectionSelectorWithCache) Collection(ctx context.Context, _ ...*options.CollectionOptions) *mongo.Collection {
	dbName := csc.Name(ctx)

	csc.mu.RLock()
	if c, ok := csc.d[dbName]; ok {
		csc.mu.RUnlock()
		return c
	}
	csc.mu.RUnlock()

	csc.mu.Lock()
	defer csc.mu.Unlock()

	c := csc.Database(ctx).Collection(csc.name)
	csc.d[dbName] = c
	return c
}

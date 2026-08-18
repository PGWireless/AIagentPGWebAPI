package mongo

import (
	"context"
	"fmt"
	"sync"
	"time"

	"go.opentelemetry.io/contrib/instrumentation/go.mongodb.org/mongo-driver/mongo/otelmongo"
	"google.golang.org/grpc/metadata"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.mongodb.org/mongo-driver/mongo/writeconcern"
	"go.mongodb.org/mongo-driver/x/mongo/driver/connstring"
)

type Config struct {
	// connection dsn, see: https://docs.mongodb.com/manual/reference/connection-string
	DSN string
	// default database name to be use, if not set, will acquire from DSN
	Database string
}

func newClient(c *Config, mopts ...otelmongo.Option) (*mongo.Client, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	opts := options.Client().ApplyURI(c.DSN)
	if len(mopts) > 0 {
		opts.Monitor = otelmongo.NewMonitor(mopts...)
	}
	return mongo.Connect(ctx, opts)
}

func NewClientWithMonitor(c *Config, mopts ...otelmongo.Option) (*mongo.Client, error) {
	mopts = append([]otelmongo.Option{
		otelmongo.WithCommandAttributeDisabled(false),
	}, mopts...)
	return newClient(c, mopts...)
}

func NewClient(c *Config) (*mongo.Client, error) {
	return newClient(c)
}

func NewDatabaseWithMonitor(c *Config, mopts ...otelmongo.Option) (*mongo.Database, error) {
	client, err := NewClientWithMonitor(c, mopts...)
	if err != nil {
		return nil, err
	}

	db, err := getDatabase(c)
	if err != nil {
		return nil, err
	}

	return client.Database(db), nil
}

func NewDatabase(c *Config) (*mongo.Database, error) {
	client, err := NewClient(c)
	if err != nil {
		return nil, err
	}

	db, err := getDatabase(c)
	if err != nil {
		return nil, err
	}

	return client.Database(db), nil
}

func getDatabase(c *Config) (string, error) {
	if c.Database == "" {
		cs, err := connstring.Parse(c.DSN)
		if err != nil {
			return "", err
		}
		return cs.Database, nil
	}
	return c.Database, nil
}

type CollectionSelector interface {
	Collection(ctx context.Context, opts ...*options.CollectionOptions) *mongo.Collection
}

type collectionSelectorOptions struct {
	// Deprecated: use collPrefix instead
	collectionNameComboScopeFromContext bool
	collPrefix                          func(context.Context) string
	cache                               bool
}

type CollectionSelectorOption func(*collectionSelectorOptions)

// Deprecated: use collPrefix instead
func WithCollectionNameComboScopeFromContext() CollectionSelectorOption {
	return func(o *collectionSelectorOptions) {
		o.collectionNameComboScopeFromContext = true
	}
}

func WithCollectionPrefix(fn func(context.Context) string) CollectionSelectorOption {
	return func(o *collectionSelectorOptions) {
		o.collPrefix = fn
	}
}

func WithCollectionCache(cache bool) CollectionSelectorOption {
	return func(o *collectionSelectorOptions) {
		o.cache = cache
	}
}

// defaultCollectionSelector 获取collection的默认实现，只是为了统一带环境和空间的base dao的实现
type defaultCollectionSelector struct {
	dbSelector     DatabaseSelector
	collectionName string
	opts           *collectionSelectorOptions
}

func (d *defaultCollectionSelector) Collection(ctx context.Context, opts ...*options.CollectionOptions) *mongo.Collection {
	nopts := []*options.CollectionOptions{}
	nopts = append(nopts, opts...)
	if len(nopts) == 0 {
		nopts = append(nopts, options.Collection().SetWriteConcern(writeconcern.New(writeconcern.W(1), writeconcern.J(true))))
	}

	if d.opts.collPrefix != nil {
		return d.dbSelector.Database(ctx).Collection(d.opts.collPrefix(ctx)+d.collectionName, nopts...)
	}

	if !d.opts.collectionNameComboScopeFromContext {
		return d.dbSelector.Database(ctx).Collection(d.collectionName, nopts...)
	}

	scope := scopeFormContext(ctx)
	if scope == "" {
		panic("get scope from context is empty")
	}

	return d.dbSelector.Database(ctx).Collection(fmt.Sprintf("%s_%s", scope, d.collectionName), nopts...)
}
func scopeFormContext(ctx context.Context) (scope string) {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return
	}

	scopeValues := md.Get("x-req-appid")
	if len(scopeValues) > 0 {
		scope = scopeValues[0]
	}
	if len(scopeValues) != 1 || scopeValues[0] == "" {
		return
	}

	return scopeValues[0]
}
func (d *defaultCollectionSelector) CollectionFullName(ctx context.Context) string {
	dbName := d.dbSelector.Name(ctx)
	collName := d.collectionName
	if d.opts.collPrefix != nil {
		collName = d.opts.collPrefix(ctx) + d.collectionName
	}
	return fmt.Sprintf("%s.%s", dbName, collName)
}

type collectionSelectorWithCache struct {
	collSelector CollectionSelector
	colls        map[string]*mongo.Collection
	mu           sync.RWMutex
}

func (csc *collectionSelectorWithCache) Collection(ctx context.Context, opts ...*options.CollectionOptions) *mongo.Collection {
	coll := csc.collSelector.Collection(ctx, opts...)
	fullName := fmt.Sprintf("%s.%s", coll.Database().Name(), coll.Name())
	csc.mu.RLock()
	if c, ok := csc.colls[fullName]; ok {
		csc.mu.RUnlock()
		return c
	}
	csc.mu.RUnlock()

	csc.mu.Lock()
	defer csc.mu.Unlock()

	c := csc.collSelector.Collection(ctx, opts...)
	csc.colls[fullName] = c
	return c
}

// NewCollectionSelector 仅支持分表
func NewCollectionSelector(db *mongo.Database, collName string, opts ...CollectionSelectorOption) CollectionSelector {
	csopt := &collectionSelectorOptions{
		collPrefix: func(context.Context) string {
			return ""
		},
	}
	for _, opt := range opts {
		opt(csopt)
	}
	cs := &defaultCollectionSelector{
		dbSelector:     &wrapperDatabaseSelector{db: db},
		collectionName: collName,
		opts:           csopt,
	}
	if csopt.cache {
		return &collectionSelectorWithCache{
			collSelector: cs,
			colls:        make(map[string]*mongo.Collection),
		}
	}

	return cs
}

// NewDataBaseCollectionSelector 支持分库分表
func NewDataBaseCollectionSelector(ds DatabaseSelector, collectionName string, opts ...CollectionSelectorOption) CollectionSelector {
	opt := &collectionSelectorOptions{
		collPrefix: func(context.Context) string {
			return ""
		},
	}
	for _, fn := range opts {
		fn(opt)
	}

	cs := &defaultCollectionSelector{
		dbSelector:     ds,
		collectionName: collectionName,
		opts:           opt,
	}
	if opt.cache {
		return &collectionSelectorWithCache{
			collSelector: cs,
			colls:        make(map[string]*mongo.Collection),
		}
	}

	return cs
}

// DatabaseSelector mongo database selector
type DatabaseSelector interface {
	// get database depends on appID, env
	// if cache used, opts ignored
	Database(ctx context.Context, opts ...*options.DatabaseOptions) *mongo.Database

	// get realtime database name
	Name(ctx context.Context) string
}

type DatabaseSelectorOption func(*databaseSelectorOptions)

// WithDBPrefix set collection prefix builder
// default format is: appId_env_xxxx
func WithDBPrefix(fn func(ctx context.Context) string) DatabaseSelectorOption {
	return func(co *databaseSelectorOptions) {
		co.dbPrefix = fn
	}
}

// WithCache wether enable collection instance cache
// if cache enabled, `*options.CollectionOptions` will be ignored
func WithDBCache(enable bool) DatabaseSelectorOption {
	return func(co *databaseSelectorOptions) {
		co.cache = enable
	}
}

type databaseSelectorOptions struct {
	dbPrefix func(context.Context) string
	cache    bool
}

func (cp databaseSelectorOptions) realDatabaseName(ctx context.Context, basicName string) string {
	return cp.dbPrefix(ctx) + basicName
}

func NewDatabaseSelector(client *mongo.Client, basicDBName string, opts ...DatabaseSelectorOption) DatabaseSelector {
	opt := &databaseSelectorOptions{
		dbPrefix: func(ctx context.Context) string { return "" },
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

type wrapperDatabaseSelector struct {
	db *mongo.Database
}

func (w *wrapperDatabaseSelector) Database(ctx context.Context, _ ...*options.DatabaseOptions) *mongo.Database {
	return w.db
}
func (w *wrapperDatabaseSelector) Name(ctx context.Context) string {
	return w.db.Name()
}

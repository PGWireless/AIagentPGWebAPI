package dao

import (
	"context"
	"fmt"
	"go.opentelemetry.io/contrib/instrumentation/go.mongodb.org/mongo-driver/mongo/otelmongo"

	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type MongodbConfig struct {
	DSN      string
	Database string
}

type MongodbFindOptions struct {
	tx  interface{}
	pag *Pagination
}

func (s *MongodbFindOptions) Filter() (interface{}, error) {
	panic("implement me")
}

func (s *MongodbFindOptions) Options() (interface{}, error) {
	return nil, nil
}

func (s *MongodbFindOptions) Pagination() *Pagination {
	if s.pag == nil {
		s.pag = NewPagination()
	}
	return s.pag
}

func (s *MongodbFindOptions) Sorts() SortFields {
	return nil
}

func (s *MongodbFindOptions) SetTx(tx interface{}) {
	s.tx = tx
}

func (s *MongodbFindOptions) Tx() interface{} {
	return s.tx
}

type MongodbData struct {
	ID primitive.ObjectID `bson:"_id" json:"id"`
}

func (s *MongodbData) IsNew() bool {
	return s.ID.IsZero() || s.ID.Hex() == ""
}

func (s *MongodbData) GetID() interface{} {
	return s.ID
}

func (s *MongodbData) SetID(v interface{}) {
	s.ID = v.(primitive.ObjectID)
}

func (s *MongodbData) String() string {
	return s.ID.Hex()
}

func NewMongodbDatabase(cfg *MongodbConfig) (*mongo.Database, error) {
	client, err := NewMongodbClient(cfg)
	if err != nil {
		return nil, err
	}
	return client.Database(cfg.Database), nil
}

func NewMongodbDatabaseWithMonitor(cfg *MongodbConfig, mopts ...otelmongo.Option) (*mongo.Database, error) {
	client, err := NewMongodbClientWithMonitor(cfg, mopts...)
	if err != nil {
		return nil, err
	}
	return client.Database(cfg.Database), nil
}

func NewMongodbClientWithMonitor(cfg *MongodbConfig, mopts ...otelmongo.Option) (*mongo.Client, error) {
	opts := options.Client().ApplyURI(cfg.DSN)
	opts.Monitor = otelmongo.NewMonitor(mopts...)
	c, err := mongo.Connect(context.Background(), opts)
	if err != nil {
		return nil, err
	}
	return c, nil
}

func NewMongodbClient(cfg *MongodbConfig) (*mongo.Client, error) {
	opts := options.Client().ApplyURI(cfg.DSN)
	c, err := mongo.Connect(context.Background(), opts)
	if err != nil {
		return nil, err
	}
	return c, err
}

type MongodbIndex struct {
	Name   string
	Unique bool
}

// mongodb collection options
type CollectionOptions interface {
	Options() (interface{}, error)
}

// mongodb DAO
type MongodbDAO interface {
	DAO
	Collection() *mongo.Collection
	CreateIndex(name string, keys interface{}, indexOptions *options.IndexOptions) error
	NewIndexOptions() *options.IndexOptions
	Indexes() []*MongodbIndex
	DropIndex(name string) error
	InsertMany(ctx context.Context, entities []interface{}, opts InsertOptions) (ids []interface{}, err error)
	UpdateMany(ctx context.Context, where interface{}, data interface{}, opts UpdateOptions) error
}

var _ MongodbDAO = &mongodb{}

func NewMongodbDAO(db *mongo.Database, tableName string, opts ...*options.CollectionOptions) MongodbDAO {
	v := &mongodb{
		coll: db.Collection(tableName, opts...),
	}
	v.init()
	return v
}

func (s *mongodb) BeginTransaction(ctx context.Context, tx TxOptions) (interface{}, error) {
	sessOpts := options.Session()
	session, err := s.coll.Database().Client().StartSession(sessOpts)
	if err != nil {
		return nil, err
	}
	return session, nil
}

type mongodb struct {
	coll    *mongo.Collection
	indexes []*MongodbIndex
}

func (s *mongodb) init() {
	ctx := context.Background()
	cursor, err := s.Collection().Indexes().List(ctx)
	if err != nil {
		panic(err)
	}
	indexes := make([]*MongodbIndex, 0)
	err = cursor.All(context.Background(), &indexes)
	if err != nil {
		panic(err)
	}
	s.indexes = indexes
}

func (s *mongodb) Indexes() []*MongodbIndex {
	return s.indexes
}

func (s *mongodb) newIndexOptions() *options.IndexOptions {
	opts := &options.IndexOptions{}
	return opts
}

func (s *mongodb) NewIndexOptions() *options.IndexOptions {
	opts := &options.IndexOptions{}
	return opts
}

func (s *mongodb) DropIndex(name string) error {
	_, err := s.coll.Indexes().DropOne(context.Background(), name)
	if err != nil {
		return err
	}
	s.init()
	return nil
}

func (s *mongodb) CreateIndex(name string, keys interface{}, indexOptions *options.IndexOptions) error {
	for _, idx := range s.indexes {
		if idx.Name == name {
			return nil
		}
	}
	indexOptions.SetName(name)
	ctx := context.Background()
	indexModel := mongo.IndexModel{
		Keys:    keys,
		Options: indexOptions,
	}
	_, err := s.Collection().Indexes().CreateOne(ctx, indexModel)
	if err != nil {
		panic(err)
	}
	s.init()
	return nil
}

func (s *mongodb) Collection() *mongo.Collection {
	return s.coll
}

func (s *mongodb) UpdateMany(ctx context.Context, where interface{}, data interface{}, opts UpdateOptions) error {
	if opts != nil && opts.Tx() != nil {
		ctx = opts.Tx().(context.Context)
	}
	_, err := s.coll.UpdateMany(ctx, where, primitive.M{"$set": data})
	if err != nil {
		return err
	}
	return nil
}

func (s *mongodb) Delete(ctx context.Context, id interface{}, opts DeleteOptions) error {
	if opts != nil && opts.Tx() != nil {
		ctx = opts.Tx().(context.Context)
	}
	_, err := s.coll.DeleteOne(ctx, primitive.M{"_id": id})
	if err != nil {
		return err
	}
	return nil
}

func (s *mongodb) Count(ctx context.Context, opts FindOptions) (int64, error) {
	if opts != nil && opts.Tx() != nil {
		ctx = opts.Tx().(context.Context)
	}
	filter, err := opts.Filter()
	if err != nil {
		return 0, err
	}
	return s.coll.CountDocuments(ctx, filter)
}

func (s *mongodb) FindOne(ctx context.Context, data Data, opts FindOptions) error {
	opts.Pagination().SetPageSize(1)
	err := s.Find(ctx, data, opts)
	if err != nil {
		return err
	}
	if data.IsNew() {
		return ErrorNotFound
	}
	return nil
}

func (s *mongodb) FindByID(ctx context.Context, id interface{}, data Data, opts FindOptions) error {
	if opts != nil && opts.Tx() != nil {
		ctx = opts.Tx().(context.Context)
	}
	rs := s.coll.FindOne(ctx, primitive.M{"_id": id})
	err := rs.Decode(data)
	if err == mongo.ErrNoDocuments {
		err = ErrorNotFound
	}
	return err
}

func (s *mongodb) Insert(ctx context.Context, entity Data, opts InsertOptions) (id interface{}, err error) {
	if opts != nil && opts.Tx() != nil {
		ctx = opts.Tx().(context.Context)
	}
	if !entity.IsNew() {
		return nil, fmt.Errorf("collection '%s' insert error, the data is not a new record", s.coll.Name())
	}
	entity.SetID(primitive.NewObjectID())
	rs, err := s.coll.InsertOne(ctx, entity)
	if err != nil {
		return nil, fmt.Errorf("collection '%s' insert error: '%s'", s.coll.Name(), err.Error())
	}
	entity.SetID(rs.InsertedID)
	return rs.InsertedID, err
}

func (s *mongodb) Update(ctx context.Context, id interface{}, data Data, opts UpdateOptions) error {
	if opts != nil && opts.Tx() != nil {
		ctx = opts.Tx().(context.Context)
	}
	_, err := s.coll.UpdateOne(ctx, primitive.M{
		"_id": id,
	}, primitive.M{"$set": data})
	if err != nil {
		return fmt.Errorf("collection '%s' update error: '%s'", s.coll.Name(), err.Error())
	}
	return nil
}

func (s *mongodb) Find(ctx context.Context, data interface{}, opts FindOptions) error {
	if opts != nil && opts.Tx() != nil {
		ctx = opts.Tx().(context.Context)
	}
	findOpts := &options.FindOptions{}
	if opts.Pagination() != nil {
		findOpts.SetLimit(int64(opts.Pagination().GetPageSize())).SetSkip(int64(opts.Pagination().Offset()))
	}

	filter, err := opts.Filter()
	if err != nil {
		return err
	}

	// if the total already set, nothing need to do
	if opts.Pagination() != nil && opts.Pagination().Total == 0 {
		total, err := s.coll.CountDocuments(ctx, filter)
		if err != nil {
			return err
		}
		opts.Pagination().SetTotal(int32(total))
	}

	if opts.Sorts() != nil {
		sortFields := primitive.D{}
		for _, f := range opts.Sorts() {
			t := primitive.E{Key: f.Name, Value: 1}
			if f.Direction == SortFieldDesc {
				t.Value = -1
			}
			sortFields = append(sortFields, t)
		}
		findOpts.SetSort(sortFields)
	}

	cursor, err := s.coll.Find(ctx, filter, findOpts)
	if err != nil {
		return fmt.Errorf("collection '%s' find operation error: '%s'", s.coll.Name(), err.Error())
	}
	_, ok := data.(Data)
	if ok {
		next := cursor.Next(ctx)
		if !next {
			return nil
		}
		err = cursor.Decode(data)
	} else {
		err = cursor.All(context.Background(), data)
	}

	if err != nil {
		return fmt.Errorf("collection '%s' cursor all operation error: '%s'", s.coll.Name(), err.Error())
	}
	return nil
}

func (s *mongodb) InsertMany(ctx context.Context, entities []interface{}, opts InsertOptions) (ids []interface{}, err error) {
	if opts != nil && opts.Tx() != nil {
		ctx = opts.Tx().(context.Context)
	}

	rs, err := s.coll.InsertMany(ctx, entities)
	if err != nil {
		return nil, fmt.Errorf("collection '%s' insert error: '%s'", s.coll.Name(), err.Error())
	}
	return rs.InsertedIDs, err
}

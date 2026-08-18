package idempotent

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	mOpts "go.mongodb.org/mongo-driver/mongo/options"
)

const storageNameMongo = "Mongo"

func init() {
	storages[storageNameMongo] = &Mongo{}
}

type Mongo struct {
	config *MongoConfig
	coll   *mongo.Collection
}

func (m *Mongo) Init(v any) error {
	m.config = v.(*MongoConfig)
	mongoOpts := []*mOpts.ClientOptions{
		mOpts.Client().ApplyURI(m.config.Dsn),
	}

	client, err := mongo.NewClient(mongoOpts...)
	if err != nil {
		return err
	}

	if err := client.Connect(context.Background()); err != nil {
		return err
	}

	m.coll = client.Database(m.config.DBName).Collection(m.config.CollName)

	if m.config.TTL > 0 {
		ctx := context.Background()
		type IndexResult struct {
			Name string `bson:"name"`
		}
		//检查是否存created字段的索引
		cursor, err := m.coll.Indexes().List(ctx)
		if err != nil {
			return err
		}
		indexs := []*IndexResult{}
		defer cursor.Close(ctx)
		if err := cursor.All(ctx, &indexs); err != nil {
			return err
		}

		hasindex := false
		for _, index := range indexs {
			if index.Name == "created" {
				hasindex = true
				break
			}
		}
		if !hasindex {
			//创建索引
			_, err = m.coll.Indexes().CreateOne(ctx, mongo.IndexModel{
				Keys:    primitive.M{"created": 1},
				Options: mOpts.Index().SetExpireAfterSeconds(int32(m.config.TTL.Seconds())).SetName("created"),
			})
			if err != nil {
				return err
			}
		}
	}

	return nil
}

func (m *Mongo) CheckAndMack(ctx context.Context, key string) error {
	ret := m.coll.FindOne(ctx, primitive.M{"_id": key})
	if ret.Err() != nil {
		if ret.Err() != mongo.ErrNoDocuments {
			return ret.Err()
		} else {
			_, err := m.coll.InsertOne(ctx, primitive.M{"_id": key, "created": time.Now()})
			if err != nil {
				return err
			}
		}

		return nil
	}

	return ProcessedErr
}

func (m *Mongo) Done(ctx context.Context, key string) error {
	_, err := m.coll.UpdateOne(ctx, primitive.M{"_id": key}, primitive.M{"$set": primitive.M{"created": time.Now()}})
	if err != nil {
		return err
	}

	return nil
}

func (m *Mongo) Del(ctx context.Context, key string) error {
	_, err := m.coll.DeleteOne(ctx, primitive.M{"_id": key})

	return err
}

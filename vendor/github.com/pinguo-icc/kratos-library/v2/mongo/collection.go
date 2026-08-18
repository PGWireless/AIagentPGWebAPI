package mongo

import (
	"context"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type Collection struct {
	*mongo.Collection
}

func NewCollection(db *mongo.Database, coll string) *Collection {
	return &Collection{
		Collection: db.Collection(coll),
	}
}

func (c *Collection) UpdateManySet(ctx context.Context, filter, update interface{},
	opts ...*options.UpdateOptions) (*mongo.UpdateResult, error) {
	return c.UpdateMany(ctx, filter, bson.D{{Key: "$set", Value: update}}, opts...)
}

func (c *Collection) UpdateOneSet(ctx context.Context, filter, update interface{},
	opts ...*options.UpdateOptions) (*mongo.UpdateResult, error) {
	return c.UpdateOne(ctx, filter, bson.D{{Key: "$set", Value: update}}, opts...)
}

// FindDecode 执行查询并返回一个 Decode 函数，若查询出错 Decode 函数直接返回查询的错误
//
//  var out map[string]interface{}
//  err := coll.FindDecode(nil, bson.D{{"_id", 1}})(&out)
func (c *Collection) FindDecode(ctx context.Context, filter interface{}, opts ...*options.FindOptions) func(interface{}) error {
	cur, err := c.Find(ctx, filter, opts...)
	if err != nil {
		return func(_ interface{}) error {
			return err
		}
	}

	return cur.Decode
}

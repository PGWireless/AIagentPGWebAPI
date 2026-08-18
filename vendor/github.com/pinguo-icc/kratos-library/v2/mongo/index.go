package mongo

import (
	"context"
	"errors"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type MongodbIndex struct {
	Name   string
	Unique bool
}

type PGIndexModels []PGIndexModel

func (p *PGIndexModels) GetIndexes(ctx context.Context, coll *mongo.Collection) (MongodbIndexes, error) {
	cursor, err := coll.Indexes().List(ctx)
	if err != nil {
		return nil, err
	}

	indexes := make([]*MongodbIndex, 0)
	err = cursor.All(ctx, &indexes)

	return indexes, err
}

func (p *PGIndexModels) CreateIndex(ctx context.Context, coll *mongo.Collection, opts ...*options.CreateIndexesOptions) error {
	indexes, err := p.GetIndexes(ctx, coll)
	if err != nil {
		return err
	}

	createIndexes := make([]mongo.IndexModel, 0)
	for _, v := range *p {
		if v.Name == "" {
			return errors.New("miss index name")
		}

		if indexes.HasName(v.Name) {
			continue
		}

		if v.Options == nil {
			v.Options = options.Index()
		}

		v.Options.SetName(v.Name)
		opt := options.MergeIndexOptions(v.Options)
		m := mongo.IndexModel{
			Keys:    v.Keys,
			Options: opt,
		}

		createIndexes = append(createIndexes, m)
	}

	if len(createIndexes) == 0 {
		return nil
	}

	_, err = coll.Indexes().CreateMany(ctx, createIndexes, opts...)

	return err
}

type PGIndexModel struct {
	mongo.IndexModel
	Name string
}

type MongodbIndexes []*MongodbIndex

func (m *MongodbIndexes) HasName(name string) bool {
	for _, v := range *m {
		if v.Name == name {
			return true
		}
	}

	return false
}

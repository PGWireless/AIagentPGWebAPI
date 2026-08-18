package dao

import (
	"context"
	"errors"
	"log"
	"strings"

	"github.com/pinguo-icc/go-base/v2/ierr"
	gdao "github.com/pinguo-icc/go-lib/v2/dao"
	pmongo "github.com/pinguo-icc/kratos-library/v2/mongo"
	"github.com/pinguo-icc/kratos-library/v2/mongo/op"
	"github.com/pinguo-icc/operational-basic-svc/pkg/denv"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type generic interface {
	MaterialPosition | Plan | Category | Material | PackRecord | MaterialProduct
}

type dao[T generic] struct {
	denv.CollectionSelector
}

func newDAO[T generic](cs denv.CollectionSelector) *dao[T] {
	return &dao[T]{CollectionSelector: cs}
}

func (d *dao[T]) Get(ctx context.Context, id ID) (*T, error) {
	var out T
	err := d.Collection(ctx).FindOne(ctx, D{ele("_id", id), ele("isDeleted", false)}).Decode(&out)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, ierr.InvalidArgument("数据不存在", "数据不存在")
	} else if err != nil {
		return nil, err
	}

	return &out, err
}

func (d *dao[T]) FindOne(ctx context.Context, cond any) (*T, error) {
	var out T
	err := d.Collection(ctx).FindOne(ctx, cond).Decode(&out)

	return &out, err
}

func (d *dao[T]) FindByIDs(ctx context.Context, ids []ID) ([]*T, error) {
	cur, err := d.Collection(ctx).Find(ctx, M{"_id": op.In(ids), "isDeleted": false})
	if err != nil {
		return nil, err
	}

	var out []*T
	err = cur.All(ctx, &out)

	return out, err
}

func (d *dao[T]) FindOneWithOptions(ctx context.Context, cond any, opts ...*options.FindOneOptions) (*T, error) {
	var out T
	err := d.Collection(ctx).FindOne(ctx, cond, opts...).Decode(&out)

	return &out, err
}

func (d *dao[T]) Search(ctx context.Context, form pmongo.SearchForm) ([]*T, *pmongo.PageCount, error) {
	var out []*T
	c, err := pmongo.Search(ctx, d.Collection(ctx), form, &out)
	if err != nil {
		return nil, nil, err
	}

	return out, c, nil
}

func (d *dao[T]) Delete(ctx context.Context, id ID) error {
	_, err := d.Collection(ctx).UpdateOne(ctx, D{ele("_id", id)}, op.Set(M{"isDeleted": true}))

	return err
}

func (d *dao[T]) DeleteMany(ctx context.Context, cond any) (n int64, err error) {
	r, err := d.Collection(ctx).UpdateMany(ctx, cond, op.Set(M{"isDeleted": true}))
	if err != nil {
		return 0, err
	}

	return r.ModifiedCount, err
}

func (d *dao[T]) createAllNsIndex(appId string, columns []string, unique bool) {
	appId = strings.ToLower(appId)
	envs := []string{
		"dev",
		"qa",
		"pre",
		"operation",
		"prod",
	}
	for _, env := range envs {
		ctx := context.Background()
		ctx = denv.NewEnvIncomingContext(ctx, appId, env)
		go d.createIndex(ctx, columns, unique)
	}
}

func (d *dao[T]) dropAllNsIndex(appId string, columns []string) {
	appId = strings.ToLower(appId)
	envs := []string{
		"dev",
		"qa",
		"pre",
		"operation",
		"prod",
	}
	for _, env := range envs {
		ctx := context.Background()
		ctx = denv.NewEnvIncomingContext(ctx, appId, env)
		go d.dropIndex(ctx, columns)
	}
}

// ctx 中如果没有 appId，env，则不会创建DB前缀
func (d *dao[T]) createIndex(ctx context.Context, columns []string, unique bool) error {
	name := strings.Join(columns, "_")
	keys := D{}
	for _, c := range columns {
		keys = append(keys, E{Key: c, Value: 1})
	}
	indexModel := mongo.IndexModel{
		Keys:    keys,
		Options: options.Index().SetName(name).SetUnique(unique),
	}
	cursor, err := d.Collection(ctx).Indexes().List(ctx)
	if err != nil {
		log.Println("createIndex.List err", err.Error())
		return err
	}
	indexes := make([]*gdao.MongodbIndex, 0)
	err = cursor.All(context.Background(), &indexes)
	if err != nil {
		log.Println("createIndex.All err", err.Error())
		return err
	}

	for _, idx := range indexes {
		if idx.Name == name {
			return nil
		}
	}

	_, err = d.Collection(ctx).Indexes().CreateOne(ctx, indexModel)
	if err != nil {
		log.Println("createIndex.CreateOne err", err.Error())
		return err
	}
	return nil
}

func (d *dao[T]) dropIndex(ctx context.Context, columns []string) error {
	name := strings.Join(columns, "_")

	cursor, err := d.Collection(ctx).Indexes().List(ctx)
	if err != nil {
		log.Println("dropIndex.List err", err.Error())
		return err
	}
	indexes := make([]*gdao.MongodbIndex, 0)
	err = cursor.All(context.Background(), &indexes)
	if err != nil {
		log.Println("dropIndex.All err", err.Error())
		return err
	}

	for _, idx := range indexes {
		if idx.Name == name {
			r, err := d.Collection(ctx).Indexes().DropOne(ctx, name)
			log.Println("drop.index ", name, r, err)
		}
	}

	return nil
}

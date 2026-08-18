package dao

import (
	"context"
	"time"

	gdao "github.com/pinguo-icc/go-lib/v2/dao"
	"github.com/pinguo-icc/operational-basic-svc/pkg/denv"
	"github.com/pinguo-icc/operational-materials-v2-svc/internal/infrastructure/conf"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type MaterialProduct struct {
	gdao.MongodbData `bson:",inline"`
	Platform         Platform  `bson:"platform"`
	MaterialId       string    `bson:"materialId"`
	FieldName        string    `bson:"fieldName"`
	RelatedId        string    `bson:"relatedId"`
	CreateTime       time.Time `bson:"createTime"`
	UpdateTime       time.Time `bson:"updateTime"`
}

type MaterialProductDAO struct {
	*dao[MaterialProduct]
}

func NewMaterialProductDAO(ds PosDatabaseSelector, conf *conf.Bootstrap) *MaterialProductDAO {
	cs := denv.NewCollectionSelector(ds, "material_product", denv.WithCollectionCache(true))
	d := &MaterialProductDAO{
		dao: newDAO[MaterialProduct](cs),
	}
	appIds := conf.GetMaterialProductApps()
	for _, appId := range appIds {
		go d.createAllNsIndex(appId, []string{"relatedId"}, false)
		go d.createAllNsIndex(appId, []string{"materialId", "platform", "fieldName"}, true)
		go d.dropAllNsIndex(appId, []string{"materialId", "platform"})
	}

	return d
}

func (s *MaterialProductDAO) Create(ctx context.Context, data *MaterialProduct) error {
	if data.ID.IsZero() || data.ID.Hex() == "" {
		data.ID = primitive.NewObjectID()
	}
	_, err := s.Collection(ctx).InsertOne(ctx, data)

	return err
}

func (s *MaterialProductDAO) Delete(ctx context.Context, matId string) error {
	filter := M{"materialId": matId}
	_, err := s.Collection(ctx).DeleteMany(ctx, filter)
	return err
}

func (s *MaterialProductDAO) DeleteWithPlatform(ctx context.Context, platform Platform, matId, fieldName string) error {
	filter := M{"materialId": matId, "platform": platform, "fieldName": fieldName}
	_, err := s.Collection(ctx).DeleteOne(ctx, filter)
	return err
}

func (s *MaterialProductDAO) Update(ctx context.Context, id string, data *MaterialProduct) error {
	oid, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return err
	}
	_, err = s.Collection(ctx).UpdateByID(ctx, oid, M{"$set": data})
	return err
}

func (s *MaterialProductDAO) FindByMaterialId(ctx context.Context, platform Platform, matId, fieldName string) (*MaterialProduct, error) {
	filter := M{"materialId": matId, "platform": platform, "fieldName": fieldName}
	res, err := s.FindOne(ctx, filter)
	if err == mongo.ErrNoDocuments {
		return nil, nil
	}

	return res, err
}

func (s *MaterialProductDAO) FindByRelatedId(ctx context.Context, relatedId string) ([]*MaterialProduct, error) {
	var res []*MaterialProduct
	filter := M{"relatedId": relatedId}
	cur, err := s.Collection(ctx).Find(ctx, filter)
	if err != nil {
		return nil, err
	}
	err = cur.All(ctx, &res)

	return res, err
}

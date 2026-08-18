package dao

import (
	"context"
	"time"

	"github.com/pinguo-icc/operational-basic-svc/pkg/denv"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type VersionRecord struct {
	OperatedAt time.Time `bson:"operatedAt"`
	Data       any       `bson:"data"`
	ID         string    `bson:"_id"`
}
type VersionRecordDAO struct {
	Material denv.CollectionSelector
	Category denv.CollectionSelector
}

const (
	MaterialDeletedVersionCollection = "material_deleted_version"
	CategoryDeletedVersionCollection = "category_deleted_version"
)

func NewVersionRecordDAO(ds denv.DatabaseSelector) *VersionRecordDAO {
	return &VersionRecordDAO{
		Material: denv.NewCollectionSelector(ds, MaterialDeletedVersionCollection, denv.WithCollectionCache(true)),
		Category: denv.NewCollectionSelector(ds, CategoryDeletedVersionCollection, denv.WithCollectionCache(true)),
	}
}

func (dao *VersionRecordDAO) GetMaterialDBCollName(ctx context.Context) string {
	return dao.Material.Collection(ctx).Database().Name() + "." + MaterialDeletedVersionCollection
}
func (dao *VersionRecordDAO) GetCategoryDBCollName(ctx context.Context) string {
	return dao.Category.Collection(ctx).Database().Name() + "." + CategoryDeletedVersionCollection
}

func (dao *VersionRecordDAO) InitMaterial(ctx context.Context) {
	dao.Material.Collection(ctx).Database().CreateCollection(ctx, MaterialDeletedVersionCollection)
}
func (dao *VersionRecordDAO) InitCategory(ctx context.Context) {
	dao.Category.Collection(ctx).Database().CreateCollection(ctx, CategoryDeletedVersionCollection)
}

func (dao *VersionRecordDAO) SaveMaterial(ctx context.Context, id string, operatedAt int64, data *Material) error {
	_, err := dao.Material.Collection(ctx).UpdateOne(ctx, M{"_id": id, "data._id": data.ID}, M{"$set": M{"operatedAt": time.Unix(operatedAt, 0), "data": data}}, options.Update().SetUpsert(true))

	return err
}
func (dao *VersionRecordDAO) SaveCategory(ctx context.Context, id string, operatedAt int64, data *Category) error {
	_, err := dao.Category.Collection(ctx).UpdateOne(ctx, M{"_id": id, "data._id": data.ID}, M{"$set": M{"operatedAt": time.Unix(operatedAt, 0), "data": data}}, options.Update().SetUpsert(true))

	return err
}

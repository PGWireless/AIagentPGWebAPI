package dao

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/pinguo-icc/go-base/v2/ierr"
	gdao "github.com/pinguo-icc/go-lib/v2/dao"
	"github.com/pinguo-icc/go-lib/v2/logger"
	pmongo "github.com/pinguo-icc/kratos-library/v2/mongo"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.mongodb.org/mongo-driver/mongo/readpref"
)

type PackRecordStatus string

var PackRecordStatusEnum = struct {
	PackRecordStatusInit     PackRecordStatus
	PackRecordStatusReady    PackRecordStatus
	PackRecordStatusStarting PackRecordStatus
	PackRecordStatusSuccess  PackRecordStatus
	PackRecordStatusFail     PackRecordStatus
}{
	PackRecordStatusInit:     "init",
	PackRecordStatusReady:    "ready",
	PackRecordStatusStarting: "start",
	PackRecordStatusSuccess:  "success",
	PackRecordStatusFail:     "fail",
}

type PackRecordType string

var PackRecordTypeEnum = struct {
	PackRecordTypeMaterial      PackRecordType
	PackRecordTypeBMallMaterial PackRecordType
}{
	PackRecordTypeMaterial:      "material",
	PackRecordTypeBMallMaterial: "bMallMaterial",
}

var ErrUpdateZero = ierr.InvalidArgument("update zero", "update zero")

func IsErrUpdateZero(err error) bool {
	return errors.Is(err, ErrUpdateZero)
}

type forcePack struct{}

func ContextWithForcePack(ctx context.Context) context.Context {
	return context.WithValue(ctx, forcePack{}, true)
}

func ForcePackFromContext(ctx context.Context) bool {
	v := ctx.Value(forcePack{})
	if v == nil {
		return false
	}
	switch tmp := v.(type) {
	case bool:
		return tmp
	default:
		return false
	}
}

// FormatPlatformField 兼容打包后由于使用了多字段作平台合并，所以在设置值的时候要根据平台格式化字段名
// 后期可能通过多版本来实现不同平台配置不同值的功能，所以保留iOS作为默认字段
func FormatPlatformField(platform string, code string) string {
	switch strings.ToLower(platform) {
	case "ios":
		// ios时字段不加后缀
		// code += "iOS"
	case "android", "andr":
		code += "Ard"
	}
	return code
}

type PackRecord struct {
	UpdatedAt        time.Time        `bson:"updatedAt"`
	Heartbeat        time.Time        `bson:"heartbeat"`
	CreatedAt        time.Time        `bson:"createdAt"`
	Space            string           `bson:"space"`
	Type             PackRecordType   `bson:"type"`
	Mender           string           `bson:"mender"`
	Scope            string           `bson:"scope"`
	Note             string           `bson:"note"`
	Creator          string           `bson:"creator"`
	Status           PackRecordStatus `bson:"status"`
	ChildSourceIDs   []string         `bson:"childSourceIds"`
	SourceIDs        []string         `bson:"sourceIds"`
	ExecNum          int32            `bson:"execNum"`
	gdao.MongodbData `bson:",inline"`
}

const PackRecordCollectionName = "pack_record"

type PackRecordDAO struct {
	database *mongo.Database
	coll     *mongo.Collection
}

func NewPackRecordDAO(db *mongo.Database) *PackRecordDAO {
	prd := &PackRecordDAO{
		database: db,
		coll:     db.Collection(PackRecordCollectionName),
	}

	go prd.createIndex("sourceIds")

	return prd
}

func (*PackRecordDAO) CollectionName() string {
	return "pack_record"
}

func (s *PackRecordDAO) createIndex(name string) error {
	indexModel := mongo.IndexModel{
		Keys:    M{name: 1},
		Options: options.Index().SetName(name),
	}
	ctx := context.Background()
	cursor, err := s.coll.Indexes().List(ctx)
	if err != nil {
		panic(err)
	}
	indexes := make([]*gdao.MongodbIndex, 0)
	err = cursor.All(context.Background(), &indexes)
	if err != nil {
		panic(err)
	}

	for _, idx := range indexes {
		if idx.Name == name {
			return nil
		}
	}

	_, err = s.coll.Indexes().CreateOne(ctx, indexModel)
	if err != nil {
		panic(err)
	}
	return nil
}

func (s *PackRecordDAO) FindByID(ctx context.Context, id string) (*PackRecord, error) {
	data := &PackRecord{}
	oid, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, err
	}

	err = s.coll.FindOne(ctx, M{"_id": oid}).Decode(data)
	return data, err
}

func (s *PackRecordDAO) Insert(ctx context.Context, mat *PackRecord) error {
	if mat.IsNew() {
		mat.ID = primitive.NewObjectID()
	}

	_, err := s.coll.InsertOne(ctx, mat)

	return err
}
func (s *PackRecordDAO) Update(ctx context.Context, id interface{}, doc *PackRecord) error {
	_, err := s.coll.UpdateByID(ctx, id, M{"$set": doc})

	return err
}

func (s *PackRecordDAO) Count(ctx context.Context, options *PackRecordFindOptions) (int64, error) {
	f, err := options.Cond()
	if err != nil {
		return 0, err
	}

	return s.coll.CountDocuments(ctx, f)
}

func (s *PackRecordDAO) Find(ctx context.Context, options *PackRecordFindOptions) ([]*PackRecord, *pmongo.PageCount, error) {
	prs := []*PackRecord{}
	c, err := pmongo.Search(ctx, s.coll, options, &prs)
	if err != nil {
		return nil, nil, err
	}

	return prs, c, nil
}

func (s *PackRecordDAO) BatchStarting(ctx context.Context, docs []*PackRecord) error {
	return s.database.Client().UseSession(ctx, func(sessionContext mongo.SessionContext) error {
		_, err := sessionContext.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
			for _, doc := range docs {
				filter := M{
					"_id":    doc.ID,
					"status": PackRecordStatusEnum.PackRecordStatusReady,
				}

				doc.UpdatedAt = time.Now()
				doc.Status = PackRecordStatusEnum.PackRecordStatusStarting
				if ret, err := s.coll.UpdateOne(sessCtx, filter, M{"$set": doc}); err != nil {
					return nil, err
				} else if ret.ModifiedCount == 0 && !ForcePackFromContext(ctx) {
					return nil, ErrUpdateZero
				}
			}

			return nil, nil
		}, options.Transaction().SetReadPreference(readpref.Primary()))

		return err
	})
}

func (s *PackRecordDAO) BatchSuccess(ctx context.Context, docs []*PackRecord, fn func(context.Context) error) error {
	return s.database.Client().UseSession(ctx, func(sessionContext mongo.SessionContext) error {
		_, err := sessionContext.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
			for _, doc := range docs {
				filter := M{
					"_id":    doc.ID,
					"status": PackRecordStatusEnum.PackRecordStatusStarting,
				}

				doc.UpdatedAt = time.Now()
				doc.Status = PackRecordStatusEnum.PackRecordStatusSuccess
				if ret, err := s.coll.UpdateOne(sessCtx, filter, M{"$set": doc}); err != nil {
					return nil, err
				} else if ret.ModifiedCount == 0 && !ForcePackFromContext(ctx) {
					return nil, ErrUpdateZero
				}
			}

			return nil, fn(sessCtx)
		}, options.Transaction().SetReadPreference(readpref.Primary()))

		return err
	})
}

func (s *PackRecordDAO) BatchRollback(ctx context.Context, docs []*PackRecord) error {
	ids := make([]primitive.ObjectID, 0, len(docs))
	note := ""
	for _, doc := range docs {
		ids = append(ids, doc.ID)
		if note == "" {
			note = doc.Note
		}
	}

	filter := M{
		"_id":    M{"$in": ids},
		"status": PackRecordStatusEnum.PackRecordStatusStarting,
	}

	update := M{
		"status":    PackRecordStatusEnum.PackRecordStatusReady,
		"note":      note,
		"updatedAt": time.Now(),
	}

	incUpdate := primitive.M{"execNum": 1}
	_, err := s.coll.UpdateMany(ctx, filter, M{"$set": update, "$inc": incUpdate})

	return err
}

func (s *PackRecordDAO) BatchHeartbeat(ctx context.Context, docs []*PackRecord) error {
	ids := make([]primitive.ObjectID, 0, len(docs))
	for _, doc := range docs {
		ids = append(ids, doc.ID)
	}

	filter := M{
		"_id": M{"$in": ids},
	}

	update := M{
		"heartbeat": time.Now(),
	}

	_, err := s.coll.UpdateMany(ctx, filter, M{"$set": update})

	return err
}

type PackRecordFindOptions struct {
	status      []PackRecordStatus
	scope       *string
	space       *string
	IDs         []string
	SourceIDs   []string // 需要查询空数组
	NeSourceIDs []string // 需要查询非空数组
	heartbeat   time.Time
	logger      logger.Logger
	pmongo.Sort
	pmongo.Page
}

func (s *PackRecordFindOptions) SetIDs(v []string) *PackRecordFindOptions {
	if v != nil {
		if strings.Join(v, "") == "" {
			v = nil
		}
	}
	s.IDs = v

	return s
}

func (s *PackRecordFindOptions) SetStatus(v []PackRecordStatus) *PackRecordFindOptions {
	s.status = v

	return s
}
func (s *PackRecordFindOptions) SetHeartbeat(v time.Time) *PackRecordFindOptions {
	s.heartbeat = v

	return s
}

func (s *PackRecordFindOptions) SetSourceIDs(v []string) *PackRecordFindOptions {
	s.SourceIDs = v

	return s
}

func (s *PackRecordFindOptions) SetNeSourceIDs(v []string) *PackRecordFindOptions {
	s.NeSourceIDs = v

	return s
}

func (s *PackRecordFindOptions) SetScope(v *string) *PackRecordFindOptions {
	s.scope = v

	return s
}

func (s *PackRecordFindOptions) SetSpace(v *string) *PackRecordFindOptions {
	s.space = v

	return s
}

func (s *PackRecordFindOptions) Cond() (interface{}, error) {
	where := primitive.M{}

	if s.scope != nil && *s.scope != "" {
		where["scope"] = *s.scope
	}

	if s.space != nil && *s.space != "" {
		where["space"] = *s.space
	}

	if len(s.status) > 0 {
		where["status"] = primitive.M{"$in": s.status}
	}

	if s.SourceIDs != nil {
		if len(s.SourceIDs) == 0 {
			where["sourceIds"] = primitive.M{"$size": 0}
		} else {
			where["sourceIds"] = primitive.M{"$in": s.SourceIDs}
		}

	}

	if s.NeSourceIDs != nil {
		if len(s.NeSourceIDs) == 0 {
			where["sourceIds"] = primitive.M{"$ne": []string{}}
		} else {
			where["sourceIds"] = primitive.M{"$nin": s.NeSourceIDs}
		}

	}

	if !s.heartbeat.IsZero() {
		where["heartbeat"] = primitive.M{"$lt": s.heartbeat}
	}

	idCount := len(s.IDs)
	if idCount > 0 {
		ids := make([]primitive.ObjectID, idCount)
		for idx, id := range s.IDs {
			oid, err := primitive.ObjectIDFromHex(id)
			if err != nil {
				return nil, err
			}
			ids[idx] = oid
		}
		where["_id"] = primitive.M{"$in": ids}
	}

	return where, nil
}

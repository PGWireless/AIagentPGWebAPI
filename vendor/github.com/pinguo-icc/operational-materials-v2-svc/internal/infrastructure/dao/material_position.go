package dao

import (
	"context"

	"github.com/pinguo-icc/go-base/v2/ierr"
	pver "github.com/pinguo-icc/go-base/v2/version"
	pmongo "github.com/pinguo-icc/kratos-library/v2/mongo"
	"github.com/pinguo-icc/kratos-library/v2/mongo/op"
	"github.com/pinguo-icc/operational-basic-svc/pkg/denv"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.mongodb.org/mongo-driver/mongo/readpref"
)

type (
	DeviceLimitedType string
)

const (
	DeviceLimitedModel         DeviceLimitedType = "model"
	DeviceLimitedSystemVersion DeviceLimitedType = "systemVersion"
)

type MaterialPosition struct {
	ClientVersion    map[string]*pver.ClientVersion `bson:"clientVersion"`
	DeviceLimited    map[DeviceLimitedType]string   `bson:"deviceLimited"`
	EditInfo         `bson:",inline"`
	Name             string   `bson:"name"`
	MaterialTypeID   string   `bson:"materialTypeId"`
	Code             string   `bson:"code"`
	Scope            string   `bson:"scope"`
	Summary          string   `bson:"summary"`
	GotoId           []string `bson:"gotoId"`
	Platform         []string `bson:"platform"`
	ID               ID       `bson:"_id,omitempty"`
	Active           bool     `bson:"active"`
	ContainsCategory bool     `bson:"containsCategory"`
	IsDeleted        bool     `bson:"isDeleted"`
}

func (p *MaterialPosition) Validate() error {
	if p == nil {
		return ierr.InvalidArgument("data is empty", "data is empty")
	}
	if p.MaterialTypeID == "" {
		return ierr.InvalidArgument("materialTypeId is empty", "materialTypeId is empty")
	}
	if p.Name == "" {
		return ierr.InvalidArgument("name is empty", "name is empty")
	}
	if len(p.Platform) == 0 {
		return ierr.InvalidArgument("platform is empty", "platform is empty")
	}
	if p.Code == "" {
		return ierr.InvalidArgument("code is empty", "code is empty")
	}

	return nil
}

type MaterialPositionDAO struct {
	PosDatabaseSelector
	denv.CollectionSelector
	collSelectorWithoutCache denv.CollectionSelector
	*dao[MaterialPosition]
}

func (d *MaterialPositionDAO) FindByClientData(ctx context.Context, c *ClientInfo) (*MaterialPosition, error) {
	opt := options.FindOne().SetProjection(M{"clientVersion": 1, "code": 1})

	return d.dao.FindOneWithOptions(ctx, c.Cond(), opt)
}

func (d *MaterialPositionDAO) Save(ctx context.Context, doc *MaterialPosition) error {
	if err := doc.Validate(); err != nil {
		return err
	}
	_, err := d.Collection(ctx).UpdateByID(ctx, doc.ID, op.Set(doc), options.Update().SetUpsert(true))

	return err
}

func (d *MaterialPositionDAO) UpdateStatus(ctx context.Context, id ID, active bool) error {
	r, err := d.Collection(ctx).UpdateByID(ctx, id, op.Set(D{ele("active", active)}))
	if err != nil {
		return err
	}
	if r.MatchedCount == 0 {
		return mongo.ErrNoDocuments
	}

	return nil
}

func (d *MaterialPositionDAO) Search(
	ctx context.Context,
	form *MaterialPositionSearchForm,
) ([]*MaterialPosition, *pmongo.PageCount, error) {
	return d.dao.Search(ctx, form)
}

func NewMaterialPositionDAO(ds PosDatabaseSelector) *MaterialPositionDAO {
	cs := denv.NewCollectionSelector(ds, "materialPosition", denv.WithCollectionCache(true))
	cswithoutcache := denv.NewCollectionSelector(ds, "materialPosition", denv.WithCollectionCache(false))

	return &MaterialPositionDAO{
		PosDatabaseSelector:      ds,
		CollectionSelector:       cs,
		collSelectorWithoutCache: cswithoutcache,
		dao:                      newDAO[MaterialPosition](cs),
	}
}

// GetByIDsFromPrimary 从主节点根据id获取素材
func (d *MaterialPositionDAO) GetByIDsFromPrimary(ctx context.Context, id ...string) ([]*MaterialPosition, error) {
	objIDs := []ObjectID{}
	for _, v := range id {
		objID, err := primitive.ObjectIDFromHex(v)
		if err != nil {
			return nil, err
		}
		objIDs = append(objIDs, objID)
	}
	datas := []*MaterialPosition{}
	cur, err := d.collSelectorWithoutCache.Collection(
		ctx,
		options.Collection().SetReadPreference(readpref.Primary()),
	).Find(ctx, M{"_id": M{"$in": objIDs}})
	if err != nil {
		return nil, err
	}
	if err := cur.All(ctx, &datas); err != nil {
		return nil, err
	}

	return datas, nil
}

type ClientInfo struct {
	Scope, Platform, Code string
}

func (c *ClientInfo) Cond() M {
	return M{
		"scope":     c.Scope,
		"platform":  c.Platform,
		"code":      c.Code,
		"active":    true,
		"isDeleted": false,
	}
}

type MaterialPositionSearchForm struct {
	Active                        *bool
	GoToIdContain                 *bool
	MaterialTypeCategoryIDContain *bool
	Name                          string
	ID                            []string
	MaterialTypeID                []string
	Code                          []string
	Platform                      []string
	Scope                         []string
	GotoID                        []string
	pmongo.Sort
	pmongo.Page
	IsDeleted bool
}

func (s *MaterialPositionSearchForm) Cond() (any, error) {
	cond := D{ele("isDeleted", s.IsDeleted)}

	appendIfSlice := func(field string, value []string) {
		if len(value) > 0 {
			cond = append(cond, ele(field, D{ele("$in", value)}))
		}
	}

	var err error
	ids := make([]ID, len(s.ID))
	for i := range s.ID {
		ids[i], err = primitive.ObjectIDFromHex(s.ID[i])
		if err != nil {
			return nil, err
		}
	}

	if len(ids) > 0 {
		cond = append(cond, ele("_id", op.In(ids)))
	}

	appendIfSlice("scope", s.Scope)
	appendIfSlice("code", s.Code)
	appendIfSlice("materialTypeId", s.MaterialTypeID)
	appendIfSlice("platform", s.Platform)
	appendIfSlice("gotoId", s.GotoID)

	// MaterialTypeCategoryID与MaterialTypeVategoryIDContain互斥，且前者优先级更高
	if s.MaterialTypeCategoryIDContain != nil {
		if *s.MaterialTypeCategoryIDContain {
			cond = append(cond, ele("materialTypeCategoryId", M{"$ne": ""}))
		} else {
			cond = append(cond, ele("materialTypeCategoryId", ""))
		}
	}
	if s.GoToIdContain != nil {
		if *s.GoToIdContain {
			cond = append(cond, ele("gotoId", M{"$ne": ""}))
		} else {
			cond = append(cond, ele("gotoId", ""))
		}
	}
	if s.Name != "" {
		cond = append(cond, regex("name", s.Name))
	}

	return cond, nil
}

func (s *MaterialPositionSearchForm) Options() *options.FindOptions {
	return options.MergeFindOptions(
		s.Sort.Options(),
		options.Find().SetSort(D{ele("$natural", -1)}),
	)
}

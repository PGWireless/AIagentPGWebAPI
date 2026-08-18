package dao

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"fmt"
	"net/http"
	"time"

	fapi "github.com/pinguo-icc/field-definitions/api"
	"github.com/pinguo-icc/field-definitions/pkg"
	fieldvalue "github.com/pinguo-icc/field-definitions/pkg/fieldvalue2"
	"github.com/pinguo-icc/go-base/v2/ierr"
	gdao "github.com/pinguo-icc/go-lib/v2/dao"
	"github.com/pinguo-icc/go-lib/v2/logger"
	pmongo "github.com/pinguo-icc/kratos-library/v2/mongo"
	"github.com/pinguo-icc/operational-basic-svc/pkg/denv"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.mongodb.org/mongo-driver/mongo/readpref"
)

const categoryCollectName = "material_category"

type Category struct {
	Scope            string             `bson:"scope"`
	Parent           string             `bson:"parent"`
	TypeID           string             `bson:"typeID"`
	Versions         []*CategoryVersion `bson:"versions"`
	SortOrder        int                `bson:"sortOrder"`
	gdao.MongodbData `bson:",inline" json:",inline"`
	IsDeleted        bool `bson:"isDeleted"`
}

func (c *Category) Resetlocalizedprioritys() {
	for i := range c.Versions {
		c.Versions[i].ResetLoacalizedPriorites()
	}
}

func (c *Category) ResetVersionlocalizedprioritys(versionID string) {
	v, err := c.GetVersionByID(versionID)
	if err != nil {
		return
	}

	v.ResetLoacalizedPriorites()
}

func (c *Category) GetVersion(versionID string) (*CategoryVersion, error) {
	if versionID == "" {
		return c.GetDefaultVersion()
	}

	return c.GetVersionByID(versionID)
}

func (c *Category) ParseValue(versionID, lan, country string, fd *fapi.FieldsDefinition, opts ...ParseCategoryOption) (*fieldvalue.MFieldValue, error) {
	mfv := map[string]*fieldvalue.FieldValue{
		"id":            fieldvalue.TextFieldValue(c.ID.Hex()),
		pkg.Code_Parent: fieldvalue.TextFieldValue(c.Parent),
	}
	popts := new(ParseCategoryOptions)
	for _, opt := range opts {
		opt(popts)
	}

	if popts.TrackID != nil {
		mfv["trackId"] = fieldvalue.TextFieldValue(*popts.TrackID)
	}

	if popts.RewritePID != nil {
		mfv["parentId"] = fieldvalue.TextFieldValue(*popts.RewritePID)
	}

	if popts.RewritePeriod != nil {
		mfv["period"] = popts.RewritePeriod
	}

	v, err := c.GetVersion(versionID)
	if err != nil {
		return nil, err
	}

	vmfv, err := v.ParseValue(lan, country, fd)
	if err != nil {
		return nil, err
	}

	for k, v := range vmfv {
		mfv[k] = v
	}

	return &fieldvalue.MFieldValue{V: mfv}, nil
}

// ParseSummaryValue 只返回摘要信息，供摘要信息列表接口使用
func (c *Category) ParseSummaryValue(versionID, lan, country string, fd *fapi.FieldsDefinition, opts ...ParseCategoryOption) (*fieldvalue.MFieldValue, error) {
	mfv := map[string]*fieldvalue.FieldValue{
		"id": fieldvalue.TextFieldValue(c.ID.Hex()),
	}

	popts := new(ParseCategoryOptions)
	for _, opt := range opts {
		opt(popts)
	}

	if popts.TrackID != nil {
		mfv["trackId"] = fieldvalue.TextFieldValue(*popts.TrackID)
	}

	if popts.RewritePID != nil {
		mfv["parentId"] = fieldvalue.TextFieldValue(*popts.RewritePID)
	} else {
		mfv["parentId"] = fieldvalue.TextFieldValue(c.Parent)
	}

	for _, opt := range opts {
		opt(popts)
	}

	v, err := c.GetVersion(versionID)
	if err != nil {
		return nil, err
	}

	mfv["version"] = fieldvalue.TextFieldValue(v.VersionID.Hex())
	mfv["hash"] = fieldvalue.TextFieldValue(v.CalculateHash(c.ID.Hex()))
	mfv["fieldCode"] = fieldvalue.TextFieldValue(c.TypeID)
	if popts.RewritePeriod != nil {
		mfv["period"] = popts.RewritePeriod
	}

	return &fieldvalue.MFieldValue{V: mfv}, nil
}

// ParseFullValue 返回所有字段信息
func (c *Category) ParseFullValue(versionID, lan, country string, fd *fapi.FieldsDefinition, opts ...ParseCategoryOption) (*fieldvalue.MFieldValue, error) {
	mfv, err := c.ParseSummaryValue(versionID, lan, country, fd, opts...)
	if err != nil {
		return nil, err
	}

	v, err := c.GetVersion(versionID)
	if err != nil {
		return nil, err
	}

	vmfv, err := v.ParseValue(lan, country, fd)
	if err != nil {
		return nil, err
	}

	for k, v := range vmfv {
		mfv.V[k] = v
	}

	return mfv, nil
}

func (c *Category) GetDefaultVersion() (*CategoryVersion, error) {
	if len(c.Versions) == 0 {
		return nil, ierr.NewWarn(http.StatusBadRequest, "can't get default version", "can't get default version")
	}

	return c.Versions[0], nil
}

func (c *Category) GetVersionByID(versionID string) (*CategoryVersion, error) {
	for i := range c.Versions {
		if c.Versions[i].VersionID.Hex() == versionID {
			return c.Versions[i], nil
		}
	}

	return nil, ierr.ErrNotfound
}

func (c *Category) UpdateVersions(versions []*CategoryVersion) {
	vm := make(map[primitive.ObjectID]*CategoryVersion, len(versions))
	for i := range versions {
		vm[versions[i].VersionID] = versions[i]
	}
	for i := range c.Versions {
		if cv, ok := vm[c.Versions[i].VersionID]; ok {
			c.Versions[i].Name = cv.Name
			c.Versions[i].Custom = cv.Custom
			c.Versions[i].Localize = cv.Localize
			c.Versions[i].UpdatedAt = time.Now()
		}
	}
}

func (c *Category) Clone(editor string) *Category {
	newAct := &Category{
		MongodbData: gdao.MongodbData{
			ID: primitive.NewObjectID(),
		},
		Scope:     c.Scope,
		Parent:    c.Parent,
		TypeID:    c.TypeID,
		SortOrder: c.SortOrder,
		IsDeleted: c.IsDeleted,
		Versions:  []*CategoryVersion{},
	}

	for _, v := range c.Versions {
		newAct.Versions = append(newAct.Versions, v.Clone(editor))
	}

	return newAct
}

type CategoryVersion struct {
	UpdatedAt   time.Time                         `bson:"updatedAt"`
	CreatedAt   time.Time                         `bson:"createdAt"`
	Custom      map[string]*fieldvalue.FieldValue `bson:"custom"`
	Name        string                            `bson:"name"`
	Creator     string                            `bson:"creator"`
	Mender      string                            `bson:"mender"`
	VersionName string                            `bson:"versionName"`
	Localize    []*fieldvalue.Localize            `bson:"localize"`
	VersionID   primitive.ObjectID                `bson:"versionId"`
}

func (mv *CategoryVersion) Clone(editor string) *CategoryVersion {
	m := *mv
	new := m
	new.VersionID = primitive.NewObjectID()
	new.Mender = editor
	new.UpdatedAt = time.Now()

	return &new
}

// resetLoacalizedPriorites 本地化优先级按照本地化顺序重置
func (mv *CategoryVersion) ResetLoacalizedPriorites() {
	def, other := mv.splitByLocalType()
	resetItems := make([]*fieldvalue.Localize, 0, len(mv.Localize))
	resetFunc := func(items []*fieldvalue.Localize, offset int) {
		for i := range items {
			lAttr := items[i]
			lAttr.Priority = int32(i + offset)
			resetItems = append(resetItems, lAttr)
		}
	}

	resetFunc(def, 1)
	resetFunc(other, len(def)+1)

	mv.Localize = resetItems
}

func (mv *CategoryVersion) splitByLocalType() (def, other []*fieldvalue.Localize) {
	for i := range mv.Localize {
		lac := mv.Localize[i]
		if lac.ClientLocale.GetTyp() == "default" {
			def = append(def, lac)

			continue
		}

		other = append(other, lac)
	}

	return def, other
}

func (cv *CategoryVersion) ParseValue(
	language, country string, fd *fapi.FieldsDefinition,
) (map[string]*fieldvalue.FieldValue, error) {
	mfv := cv.GetBase()

	loc, err := fieldvalue.ParseMatchLocale(cv.Localize, language, country, fd)
	if err != nil {
		return nil, err
	}
	for k, v := range loc.GetLocalize() {
		if k == pkg.Code_ClientLocale {
			continue
		}

		mfv[k] = v
	}

	return mfv, nil
}

func (cv *CategoryVersion) CalculateHash(id string) string {
	data := fmt.Sprintf("%s-%s-%d", id, cv.VersionID.Hex(), cv.UpdatedAt.Unix())
	hasher := md5.New()
	hasher.Write([]byte(data))
	bytes := hasher.Sum(nil)

	return hex.EncodeToString(bytes)
}

// GetBase 实现fieldsdk.FieldValueGetter 基础字段获取
// 返回系统字段和自定义字段
func (cv *CategoryVersion) GetBase() map[string]*fieldvalue.FieldValue {
	res := make(map[string]*fieldvalue.FieldValue, 0)

	// 追加系统字段
	res[pkg.Code_Name] = fieldvalue.TextFieldValue(cv.Name)

	for k, v := range cv.Custom {
		res[k] = v
	}

	return res
}

// GetBase 实现fieldsdk.GetLocalize 本地化字段获取
// 返回系统字段和自定义字段
func (cv *CategoryVersion) GetLocalize() []map[string]*fieldvalue.FieldValue {
	res := make([]map[string]*fieldvalue.FieldValue, 0)
	for i := range cv.Localize {
		loc := cv.Localize[i]
		res = append(res, loc.GetLocalize())
	}

	return res
}

func (cv *CategoryVersion) GetRawLocalize() []*fieldvalue.Localize {
	return cv.Localize
}

func (cv *CategoryVersion) Validate() error {
	if cv.Name == "" {
		msg := "category name can not be null"

		return ierr.InvalidArgument(msg, msg)
	}

	if l := len([]rune(cv.Name)); l > 30 {
		msg := fmt.Sprintf("category name should be less than 10 chars, current length=%d", l)

		return ierr.InvalidArgument(msg, msg)
	}

	return nil
}

func (cv *CategoryVersion) GetCustomAttributes() map[string]*fieldvalue.FieldValue {
	if cv == nil {
		return nil
	}

	return cv.Custom
}

func (cv *CategoryVersion) GetLocalizeAttributes() []*fieldvalue.Localize {
	if cv == nil {
		return nil
	}

	return cv.Localize
}

type CategoryDAO struct {
	PosDatabaseSelector
	denv.CollectionSelector
	collSelectorWithoutCache denv.CollectionSelector
	*dao[Category]
}

// CopyActivityByPID implements domain.CategoryDAO.
func (s *CategoryDAO) InsertMany(ctx context.Context, docs []*Category) error {
	iDocs := make([]interface{}, 0, len(docs))
	for _, v := range docs {
		iDocs = append(iDocs, v)
	}
	_, err := s.Collection(ctx).InsertMany(ctx, iDocs)

	return err
}

// CategoryTree implements domain.CategoryDAO
func (s *CategoryDAO) CategoryTree(ctx context.Context, id string) ([]*Category, error) {
	oid, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, err
	}

	cate, err := s.Get(ctx, oid)
	if err != nil {
		return nil, err
	}

	cur, err := s.Collection(ctx).Find(ctx, M{"parent": cate.ID.Hex()})
	if err != nil {
		return nil, err
	}

	datas := []*Category{}
	if err := cur.All(ctx, &datas); err != nil {
		return nil, err
	}

	datas = append(datas, cate)

	return datas, nil
}

// GetCategories implements domain.CategoryDAO
func (s *CategoryDAO) GetCategories(ctx context.Context, ids []string, showDeleted bool) ([]*Category, error) {
	oids, err := strIDs2ObjIDs(ids)
	if err != nil {
		return nil, err
	}

	filter := M{"_id": M{"$in": oids}}
	if !showDeleted {
		filter["isDeleted"] = false
	}

	cur, err := s.Collection(ctx).Find(ctx, filter)
	if err != nil {
		return nil, err
	}

	datas := []*Category{}
	if err := cur.All(ctx, &datas); err != nil {
		return nil, err
	}

	return datas, nil
}

func (s *CategoryDAO) CollectionName() string {
	return "material_category"
}

func NewCategoryDAO(ds PosDatabaseSelector) *CategoryDAO {
	cs := denv.NewCollectionSelector(ds, "material_category", denv.WithCollectionCache(true))
	cswithoutcache := denv.NewCollectionSelector(ds, "material_category", denv.WithCollectionCache(false))

	return &CategoryDAO{
		PosDatabaseSelector:      ds,
		CollectionSelector:       cs,
		collSelectorWithoutCache: cswithoutcache,
		dao:                      newDAO[Category](cs),
	}
}

// GetByIDsFromPrimary 从主节点根据id获取素材
func (s *CategoryDAO) GetByIDsFromPrimary(ctx context.Context, id ...string) ([]*Category, error) {
	objIDs := []ObjectID{}
	for _, v := range id {
		objID, err := primitive.ObjectIDFromHex(v)
		if err != nil {
			return nil, err
		}
		objIDs = append(objIDs, objID)
	}

	datas := []*Category{}
	cur, err := s.collSelectorWithoutCache.Collection(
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

func (s *CategoryDAO) UpdateSortOrder(ctx context.Context, data map[string]int64) error {
	for id, sort := range data {
		oid, err := primitive.ObjectIDFromHex(id)
		if err != nil {
			return err
		}
		_, err = s.Collection(ctx).UpdateByID(ctx, oid, M{"$set": M{"sortOrder": sort}})
		if err != nil {
			return err
		}
	}
	return nil
}

func (s *CategoryDAO) Find(ctx context.Context, opts *CategoryFindOptions) ([]*Category, *pmongo.PageCount, error) {
	return s.dao.Search(ctx, opts)
}

func (s *CategoryDAO) Search(ctx context.Context, opts *CategoryFindOptions) ([]*Category, *pmongo.PageCount, error) {
	items, page, err := s.Find(ctx, opts)
	if err != nil {
		return nil, nil, err
	}
	if len(opts.parentIDs) > 0 && len(items) > 0 {
		parentIDs := make([]string, len(items))
		for idx, item := range items {
			parentIDs[idx] = item.ID.Hex()
		}
		childOpts := NewCategoryFindOptions(opts.logger).SetParentIDs(parentIDs)
		children, _, err := s.Search(ctx, childOpts)
		if err != nil {
			return nil, nil, err
		}
		items = append(items, children...)
	}
	return items, page, nil
}

func (s *CategoryDAO) Update(ctx context.Context, id interface{}, d *Category) error {
	_, err := s.Collection(ctx).UpdateByID(ctx, id, M{"$set": d})
	return err
}

func (s *CategoryDAO) Count(ctx context.Context, opt *CategoryFindOptions) (int64, error) {
	f, err := opt.Cond()
	if err != nil {
		return 0, err
	}

	return s.Collection(ctx).CountDocuments(ctx, f)
}
func (s *CategoryDAO) Insert(ctx context.Context, d *Category) error {
	if d.ID.IsZero() || d.ID.Hex() == "" {
		d.SetID(primitive.NewObjectID())
	}
	_, err := s.Collection(ctx).InsertOne(ctx, d)

	return err
}

func (s *CategoryDAO) FindByID(ctx context.Context, id string) (*Category, error) {
	oid, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, err
	}
	d := &Category{}
	err = s.Collection(ctx).FindOne(ctx, M{"_id": oid}).Decode(d)
	if err != nil {
		return nil, err
	}
	return d, nil
}

// GetByIDs 根据id批量获取素材分类
func (s *CategoryDAO) GetByIDs(ctx context.Context, ids []primitive.ObjectID) (res []*Category, err error) {
	cur, err := s.Collection(ctx).Find(ctx, M{"_id": M{"$in": ids}, "isDeleted": false})
	if err != nil {
		return nil, err
	}
	err = cur.All(ctx, &res)
	return
}

// GetByTypeID 根据素材分类类型id获取素材
func (s *CategoryDAO) GetByTypeID(ctx context.Context, typeID string) (res []*Category, err error) {
	cur, err := s.Collection(ctx).Find(ctx, M{"typeID": typeID, "isDeleted": false})
	if err != nil {
		return nil, err
	}
	err = cur.All(ctx, &res)
	return
}

// GetByTypeID 根据素材分类类型id获取素材
func (s *CategoryDAO) CountByTypeID(ctx context.Context, typeID string) (int64, error) {
	return s.Collection(ctx).CountDocuments(ctx, M{"typeID": typeID, "isDeleted": false})
}

func NewCategoryFindOptions(logger logger.Logger) *CategoryFindOptions {
	return &CategoryFindOptions{
		logger: logger,
	}
}

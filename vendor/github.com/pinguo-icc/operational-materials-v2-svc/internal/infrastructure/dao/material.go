package dao

import (
	"context"
	"errors"
	"fmt"
	"math"
	"time"

	fapi "github.com/pinguo-icc/field-definitions/api"
	"github.com/pinguo-icc/field-definitions/pkg"
	fieldvalue "github.com/pinguo-icc/field-definitions/pkg/fieldvalue2"
	"github.com/pinguo-icc/go-base/v2/ierr"
	"github.com/pinguo-icc/go-base/v2/iuser"
	"github.com/pinguo-icc/go-base/v2/version"
	gdao "github.com/pinguo-icc/go-lib/v2/dao"
	pmongo "github.com/pinguo-icc/kratos-library/v2/mongo"
	"github.com/pinguo-icc/kratos-library/v2/mongo/op"
	"github.com/pinguo-icc/operational-basic-svc/pkg/denv"
	dpkg "github.com/pinguo-icc/operations-data-env-svc/pkg"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.mongodb.org/mongo-driver/mongo/readpref"

	"github.com/pinguo-icc/operational-materials-v2-svc/internal/infrastructure/components"
)

const delayTime = -12 * time.Hour
const materialCollectionName = "material"

const (
	MaterialLocaleTypeFieldName  = "_localeType"
	MaterialLocaleValueFieldName = "_localeSelected"
)

type MaterialStatus string

func (s MaterialStatus) String() string {
	return string(s)
}

var MaterialStatusEnum = struct {
	MaterialStatusOnline  MaterialStatus
	MaterialStatusOffline MaterialStatus
	MaterialStatusExpired MaterialStatus
}{
	"online",
	"offline",
	"expired",
}

// MaterialSearchIsVIPEnum 只用于查询, 避免默认参数为0, 兼容已经有的代码
var MaterialSearchIsVIPEnum = struct {
	All    string // 默认,查询时返回所有
	IsVIP  string // 只返回VIP
	NotVIP string // 返回非VIP
}{
	"",
	"yes",
	"no",
}

type ExactMatchFieldValueType string

func (s ExactMatchFieldValueType) String() string {
	return string(s)
}

type Version = VersionValue

var ExactMatchFieldValueTypeEnum = struct {
	String ExactMatchFieldValueType
	JSON   ExactMatchFieldValueType
}{
	"String",
	"JSON",
}

func ParseExactMatchFieldValueType(v string) (ExactMatchFieldValueType, error) {
	return ExactMatchFieldValueType(v), nil
}

type DatePeriod struct {
	StartDate int64 `bson:"startDate"`
	EndDate   int64 `bson:"endDate"`
}

func (s DatePeriod) Validate(t time.Time) bool {
	c := t.Unix()

	start := s.StartDate
	if start > 0 && start > c {
		return false
	}

	end := s.EndDate
	if end > 0 && end < c {
		return false
	}

	return start <= c && (end >= c || end == 0)
}

type Material struct {
	Scope            string             `bson:"scope"`
	TypeID           string             `bson:"typeID"`
	Versions         []*MaterialVersion `bson:"versions"`
	gdao.MongodbData `bson:",inline"`
	IsDeleted        bool      `bson:"isDeleted"`
	CreatedAt        time.Time `bson:"createdAt"`
	UpdatedAt        time.Time `bson:"updatedAt"`
	Creator          string    `bson:"creator"`
	Mender           string    `bson:"mender"`
}

func (s *Material) FormatUpdateInfo() {
	if s.Mender != "" && !s.UpdatedAt.IsZero() {
		return
	}

	if s.Creator == "" {
		s.Creator = s.Versions[0].Creator
	}

	if s.CreatedAt.IsZero() {
		s.CreatedAt = s.Versions[0].CreatedAt
	}

	if s.Mender == "" {
		s.Mender = s.Versions[0].Mender
	}

	if s.UpdatedAt.IsZero() {
		s.UpdatedAt = s.Versions[0].UpdatedAt
	}

	vL := len(s.Versions)

	if vL == 1 {
		return
	}

	for i := 1; i < vL; i++ {
		if s.Versions[i].UpdatedAt.UnixMicro() > s.UpdatedAt.UnixMicro() {
			s.UpdatedAt = s.Versions[i].UpdatedAt
			s.Mender = s.Versions[i].Mender
		}
	}

	return
}

func (s *Material) ParseValue(
	versionID, language, country string, fd *fapi.FieldsDefinition, opts ...ParseMaterialOption,
) (*fieldvalue.MFieldValue, error) {
	popts := new(ParseMaterialOptions)
	for _, opt := range opts {
		opt(popts)
	}

	v, err := s.GetParseVersion(versionID)
	if err != nil {
		return nil, err
	}

	vmfv, err := v.ParseValue(language, country, fd)
	if err != nil {
		return nil, err
	}

	vmfv["id"] = fieldvalue.GetTextValue(s.ID.Hex())
	if popts.CateID != nil {
		vmfv["categoryId"] = fieldvalue.GetTextValue(*popts.CateID)
	} else {
		vmfv["categoryId"] = fieldvalue.EmptyTextValue
	}

	if len(popts.TrackIDs) > 0 {
		vmfv["trackId"] = fieldvalue.TextFieldValue(components.GenerateTrackID(popts.TrackIDs))
	} else {
		vmfv["trackId"] = fieldvalue.EmptyTextValue
	}
	if popts.RewriteMaterialReferences != nil {
		if !popts.RewriteMaterialReferencesAsFieldValues {
			for k, v := range popts.RewriteMaterialReferences {
				vmfv[k] = &fieldvalue.FieldValue{Kind: &fieldvalue.FieldValue_PackInfo{PackInfo: v}}
			}
		} else {
			for k, v := range popts.RewriteMaterialReferences {
				vmfv[k] = &fieldvalue.FieldValue{Kind: &fieldvalue.FieldValue_FieldValues{FieldValues: &fieldvalue.FieldValuesArray{V: v.Items}}}
			}
		}
	}

	return &fieldvalue.MFieldValue{V: vmfv}, nil
}

func (s *Material) AllVersionIDs() []string {
	res := make([]string, 0, len(s.Versions))
	for _, v := range s.Versions {
		res = append(res, v.VersionID.Hex())
	}

	return res
}

type MaterialVersion struct {
	VersionID     primitive.ObjectID                  `bson:"versionID"`
	VersionName   string                              `bson:"versionName"`
	Name          string                              `bson:"name"`
	Summary       string                              `bson:"summary"`
	SourceID      string                              `bson:"sourceID"` // 来源ID（用于记录从哪里拷贝来的）
	Vip           int                                 `bson:"vip"`
	Tag           []string                            `bson:"tag"`      // 用户使用的标签id，只存标签组末级的id 可以使用多个
	Platform      []Platform                          `bson:"platform"` // 适用平台
	ClientVersion *fieldvalue.Version                 `bson:"clientVersion"`
	ValidDuration *fieldvalue.Period                  `bson:"validDuration"`
	CreatedAt     time.Time                           `bson:"createdAt"`
	UpdatedAt     time.Time                           `bson:"updatedAt"`
	Creator       string                              `bson:"creator,omitempty"`
	Mender        string                              `bson:"mender,omitempty"`
	Status        MaterialStatus                      `bson:"status"`
	Custom        map[string]*fieldvalue.FieldValue   `bson:"custom"`
	Localize      []*fieldvalue.Localize              `bson:"localize"`
	res           []map[string]*fieldvalue.FieldValue `bson:"-"`
}

func (mv *MaterialVersion) GetRawLocalize() []*fieldvalue.Localize {
	return mv.Localize
}

func (mv *MaterialVersion) GetLocalize() []map[string]*fieldvalue.FieldValue {
	if mv.res != nil {
		// 当素材缓存在内存中后，如果这时新加了字段，且字段存在默认值
		// 由于这么res是复用的，字段表sdk的parse方法中会填充默认值，这时可能就存在并发读写map的问题
		// 但由于触发条件苛刻，暂时不处理
		return mv.res
	}
	res := make([]map[string]*fieldvalue.FieldValue, 0, len(mv.Localize))
	for i := range mv.Localize {
		loc := mv.Localize[i]
		res = append(res, loc.GetLocalize())
	}
	mv.res = res
	return res
}

func (mv *MaterialVersion) GetLocalizesWithLocaleConfig() []map[string]*fieldvalue.FieldValue {
	res := make([]map[string]*fieldvalue.FieldValue, 0, len(mv.Localize))
	for i := range mv.Localize {
		loc := mv.Localize[i]
		fields := loc.GetLocalize()
		fields[MaterialLocaleTypeFieldName] = fieldvalue.GetTextValue(loc.ClientLocale.GetTyp())
		fields[MaterialLocaleValueFieldName] = &fieldvalue.FieldValue{
			Kind: &fieldvalue.FieldValue_TextArray{TextArray: &fieldvalue.TextArray{V: loc.ClientLocale.Selected}},
		}
		res = append(res, fields)
	}

	return res
}

func (mv *MaterialVersion) HasPlatform(v Platform) bool {
	for _, p := range mv.Platform {
		if p == v {
			return true
		}
	}
	return false
}

func (mv *MaterialVersion) GetBase() map[string]*fieldvalue.FieldValue {
	res := make(map[string]*fieldvalue.FieldValue, len(mv.Custom)+10)

	res[pkg.Code_Name] = fieldvalue.GetTextValue(mv.Name)
	res[pkg.Code_Summary] = fieldvalue.GetTextValue(mv.Summary)

	parr := []string{}
	for _, v := range mv.Platform {
		parr = append(parr, string(v))
	}
	res[pkg.Code_Platform] = &fieldvalue.FieldValue{
		Kind: &fieldvalue.FieldValue_TextArray{TextArray: &fieldvalue.TextArray{V: parr}},
	}

	res[pkg.Code_ValidDuration] = &fieldvalue.FieldValue{
		Kind: &fieldvalue.FieldValue_Period{Period: mv.ValidDuration},
	}

	res[pkg.Code_ClientVersion] = &fieldvalue.FieldValue{
		Kind: &fieldvalue.FieldValue_Version{Version: mv.ClientVersion},
	}

	res[pkg.Code_Tag] = &fieldvalue.FieldValue{
		Kind: &fieldvalue.FieldValue_TextArray{TextArray: &fieldvalue.TextArray{V: mv.Tag}},
	}

	vip := int64(mv.Vip)
	res[pkg.Code_VIP] = fieldvalue.GetNumberInt(vip)

	for k, v := range mv.Custom {
		res[k] = v
	}

	return res
}

func (mv *MaterialVersion) GetChildren(code string) *fieldvalue.Reference {
	if v, ok := mv.Custom[code]; ok {
		return v.GetReference()
	}

	return nil
}

func (mv *MaterialVersion) getBaseParse() map[string]*fieldvalue.FieldValue {
	res := make(map[string]*fieldvalue.FieldValue, len(mv.Custom)+5)
	res[pkg.Code_Name] = fieldvalue.GetTextValue(mv.Name)
	res[pkg.Code_Summary] = fieldvalue.TextFieldValue(mv.Summary)
	// 下发不需要paltform
	// parr := []string{}
	// for _, v := range mv.Platform {
	// 	parr = append(parr, v.String())
	// }
	// res[pkg.Code_Platform] = &fieldvalue.FieldValue{
	// 	TextArray: parr,
	// }
	res["period"] = &fieldvalue.FieldValue{
		Kind: &fieldvalue.FieldValue_Period{Period: mv.ValidDuration},
	}
	res[pkg.Code_ClientVersion] = &fieldvalue.FieldValue{
		Kind: &fieldvalue.FieldValue_Version{Version: mv.ClientVersion},
	}
	vip := false
	if mv.Vip == 1 {
		vip = true
	}
	res["isVip"] = fieldvalue.GetBoolValue(vip)
	for k, v := range mv.Custom {
		res[k] = v
	}
	return res
}

func (mv *MaterialVersion) ParseValue(language, country string, fd *fapi.FieldsDefinition) (map[string]*fieldvalue.FieldValue, error) {
	mfv := mv.getBaseParse()

	loc, err := mv.LocalizeMatch(language, country, fd)
	if err != nil {
		return nil, err
	}

	for k, v := range loc.GetLocalize() {
		if k == pkg.Code_ClientLocale {
			continue
		}

		if k == pkg.Code_Priority {
			continue
		}

		mfv[k] = v
	}

	return mfv, nil
}

func (mv *MaterialVersion) LocalizeMatch(
	language, country string, fd *fapi.FieldsDefinition,
) (*fieldvalue.Localize, error) {
	return fieldvalue.ParseMatchLocale(mv.Localize, language, country, fd)
}

func (mv *MaterialVersion) copy() (*MaterialVersion, error) {
	body, err := bson.Marshal(mv)
	if err != nil {
		return nil, err
	}

	newIns := &MaterialVersion{}
	err = bson.Unmarshal(body, newIns)
	if err != nil {
		return nil, err
	}

	return newIns, nil
}

func (mv *MaterialVersion) IsOnline() bool {
	return mv.Status == MaterialStatusEnum.MaterialStatusOnline
}

// IsDuringThePeriod 根据UTC偏移时间以及预取时间判断素材默认版本是否在有效期中
// 不存在默认版本时返回false
func (mv *MaterialVersion) IsDuringThePeriod(utcOffset, prefetch int) bool {
	not := time.Now().Add(time.Duration(utcOffset) * time.Second)
	npf := not.Add(time.Duration(prefetch) * time.Hour).Unix()

	if mv.ValidDuration.Begin > 0 && mv.ValidDuration.Begin > npf {
		return false
	}

	if mv.ValidDuration.End > 0 && mv.ValidDuration.End < not.Unix() {
		return false
	}

	return true
}

func (mv *MaterialVersion) ValidateVersion(platform string, ver version.SemVer) (bool, error) {
	if mv == nil || mv.ClientVersion == nil {
		return true, nil
	}

	v, ok := mv.ClientVersion.V[platform]
	if !ok || v == nil {
		return true, nil
	}

	cc, err := version.NewClientVersionFromString(v.Min, v.Max, v.Unsupported)
	if err != nil {
		return false, err
	}

	return cc.CanUse(ver), nil
}

// validate 版本属性校验
func (mv *MaterialVersion) Validate() error {
	if mv.Name == "" {
		return ierr.InvalidArgument("name can not been null")
	}

	if len(mv.Platform) == 0 {
		return ierr.InvalidArgument("platform can not been null")
	}

	return mv.validateLocalizedLanguage()
}

func (mv *MaterialVersion) validateLocalizedLanguage() error {
	empty := struct{}{}
	language := make(map[string]struct{}, 0)
	defCount := 0

	for i := range mv.Localize {
		loc := mv.Localize[i]
		if loc.ClientLocale.GetTyp() == "language" {
			for _, v := range loc.ClientLocale.Selected {
				if _, ok := language[v]; ok {
					msg := fmt.Sprintf("本地化语言 %s 存在重复设置", v)

					return ierr.InvalidArgument(msg, msg)
				}
				language[v] = empty
			}
		}
		if loc.ClientLocale.GetTyp() == "default" {
			defCount++
			if defCount > 1 {
				return ierr.InvalidArgument("默认类型本地化最多只能有一条", "默认类型本地化最多只能有一条")
			}
		}
	}

	return nil
}

// resetLoacalizedPriorites 本地化优先级按照本地化顺序重置
func (mv *MaterialVersion) ResetLoacalizedPriorites() {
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

func (mv *MaterialVersion) splitByLocalType() (def, other []*fieldvalue.Localize) {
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

// ResetVersion 设置指定版本的值
func (s *Material) ResetVersion(versions []*MaterialVersion) {
	ncs := make(map[primitive.ObjectID]*MaterialVersion, len(versions))
	for i := range versions {
		v := versions[i]
		ncs[v.VersionID] = v
	}

	for i := range s.Versions {
		k := s.Versions[i].VersionID
		if v, ok := ncs[k]; ok {
			s.Versions[i] = v
		}
	}
}

// VersionAsDefault 设置指定版本为默认版本
func (s *Material) VersionAsDefault(versionID string) error {
	wantDefVersionIDX, err := s.getVersionIndex(versionID)
	if err != nil {
		return err
	}

	rests := make([]*MaterialVersion, 0, len(s.Versions))
	rests = append(rests, s.Versions[wantDefVersionIDX])
	for i := range s.Versions {
		if i != wantDefVersionIDX {
			rests = append(rests, s.Versions[i])
		}
	}

	s.Versions = rests

	return nil
}

// AddVersionByCopyExist 从以存在的版本创建一个新版本
func (s *Material) AddVersionByCopyExist(versionID, versionName string) error {
	idx, err := s.getVersionIndex(versionID)
	if err != nil {
		return err
	}

	newVersion, err := s.Versions[idx].copy()
	if err != nil {
		return err
	}
	newVersion.SourceID = newVersion.VersionID.Hex()
	newVersion.VersionID = primitive.NewObjectID()
	newVersion.VersionName = versionName
	now := time.Now()
	newVersion.UpdatedAt = now
	newVersion.CreatedAt = now

	s.Versions = append(s.Versions, newVersion)

	return nil
}

func (s *Material) DeleteVersion(versionID string) error {
	if s.Versions[0].VersionID.Hex() == versionID {
		return ierr.InvalidArgument(versionID + " is default version can't be delete")
	}
	nvs := []*MaterialVersion{}
	for i := range s.Versions {
		if s.Versions[i].VersionID.Hex() != versionID {
			nvs = append(nvs, s.Versions[i])
		}
	}

	s.Versions = nvs

	return nil
}

// ReplaceVersion 替换版本
func (s *Material) ReplaceVersion(versionID string, mv *MaterialVersion) error {
	idx, err := s.getVersionIndex(versionID)
	if err != nil {
		return err
	}

	s.Versions[idx] = mv
	s.Versions[idx].UpdatedAt = time.Now()

	return nil
}

func (s *Material) UpdateVersion(versionID string, mv MaterialVersion) error {
	idx, err := s.getVersionIndex(versionID)
	if err != nil {
		return err
	}

	s.Versions[idx].Name = mv.Name
	s.Versions[idx].Summary = mv.Summary
	s.Versions[idx].VersionName = mv.VersionName
	s.Versions[idx].Vip = mv.Vip
	s.Versions[idx].Tag = mv.Tag
	s.Versions[idx].Platform = mv.Platform
	s.Versions[idx].ClientVersion = mv.ClientVersion
	s.Versions[idx].ValidDuration = mv.ValidDuration
	s.Versions[idx].UpdatedAt = mv.UpdatedAt
	s.Versions[idx].Mender = mv.Mender
	s.Versions[idx].Custom = mv.Custom
	s.Versions[idx].Localize = mv.Localize

	return nil
}

func (s *Material) getVersionIndex(versionID string) (int, error) {
	for i := range s.Versions {
		if s.Versions[i].VersionID.Hex() == versionID {
			return i, nil
		}
	}

	return 0, ierr.InvalidArgument("can't find version by versionID: " + versionID)
}

func (s *Material) DeepClone() (*Material, error) {
	body, err := bson.Marshal(s)
	if err != nil {
		return nil, err
	}

	newIns := &Material{}
	err = bson.Unmarshal(body, newIns)
	if err != nil {
		return nil, err
	}

	return newIns, nil
}

func (s *Material) GetDefaultVersion() (*MaterialVersion, error) {
	if len(s.Versions) == 0 {
		return nil, ierr.ErrInternalServer
	}

	return s.Versions[0], nil
}

// GetVersion 获取版本，如果versionID 为空则取默认版本
func (s *Material) GetVersion(versionID string) (*MaterialVersion, error) {
	if versionID == "" {
		return s.GetDefaultVersion()
	}

	return s.GetVerisonByVersionID(versionID)
}

// GetParseVersion 获取需要解析的版本
// 当版本ID不能匹配任何版本则返回默认版本，否则返回对应版本
func (s *Material) GetParseVersion(versionID string) (*MaterialVersion, error) {
	if len(s.Versions) == 0 {
		msg := fmt.Sprintf("materal %s have't any version", s.ID.Hex())
		return nil, ierr.InvalidArgument(msg, msg)
	}

	if versionID == "" {
		return s.Versions[0], nil
	}

	idx, err := s.getVersionIndex(versionID)
	if err != nil {
		idx = 0
	}

	if idx > len(s.Versions) {
		msg := fmt.Sprintf("cant get version by idx %d in %d len versions", idx, len(s.Versions))

		return nil, ierr.InvalidArgument(msg, msg)
	}

	return s.Versions[idx], nil
}

func (s *Material) GetVerisonByVersionID(versionID string) (*MaterialVersion, error) {
	idx, err := s.getVersionIndex(versionID)
	if err != nil {
		return nil, err
	}

	return s.Versions[idx], nil
}

type MaterialDAO struct {
	PosDatabaseSelector
	denv.CollectionSelector
	collSelectorWithoutCache denv.CollectionSelector
	*dao[Material]
}

func (s *MaterialDAO) CollectionName() string {
	return "material"
}

func NewMaterialDAO(ds PosDatabaseSelector) *MaterialDAO {
	cs := denv.NewCollectionSelector(ds, "material", denv.WithCollectionCache(true))
	cswithoutcache := denv.NewCollectionSelector(ds, "material", denv.WithCollectionCache(false))
	return &MaterialDAO{
		PosDatabaseSelector:      ds,
		CollectionSelector:       cs,
		collSelectorWithoutCache: cswithoutcache,
		dao:                      newDAO[Material](cs),
	}
}

func (s *MaterialDAO) FormatDataUpdateInfo(datas []*Material) []*Material {
	if datas == nil {
		return datas
	}

	for k := range datas {
		datas[k].FormatUpdateInfo()
	}

	return datas
}

// FindAutoExpiredIDs 获取有效期已过期的素材并下架
func (s *MaterialDAO) FindAutoExpiredIDs(ctx context.Context) (ids []string, err error) {
	filter := materialAutoExpiredFilter()
	cur, err := s.Collection(ctx).Find(ctx, filter)
	if err != nil {
		return nil, err
	}

	ms := []Material{}
	if err := cur.All(ctx, &ms); err != nil {
		return nil, err
	}

	res := make([]string, 0, len(ms))

	for _, v := range ms {
		v.FormatUpdateInfo()
		res = append(res, v.ID.Hex())
	}

	return res, nil
}

// AutoExpireMaterials 自动下架素材已过期的版本
func (s *MaterialDAO) AutoExpireMaterials(ctx context.Context) error {
	cur := time.Now().Add(delayTime)
	update := primitive.M{
		"versions.$[idx].status": MaterialStatusEnum.MaterialStatusExpired,
	}
	dpkg.IgnoreOplog("versions.$[idx]", update)
	optUpdateFilter := options.ArrayFilters{
		Filters: []interface{}{
			primitive.M{
				"$and": []interface{}{
					primitive.M{
						"idx.validDuration.end": primitive.M{"$lt": cur.Unix()},
					},
					primitive.M{
						"idx.validDuration.end": primitive.M{"$gt": 0},
					},
				},
				"idx.status": primitive.M{
					"$ne": MaterialStatusEnum.MaterialStatusExpired,
				},
			},
		},
	}
	_, err := s.Collection(ctx).UpdateMany(
		ctx, materialAutoExpiredFilter(),
		op.Set(update),
		options.Update().SetArrayFilters(optUpdateFilter),
	)

	return err
}

// GetByIDsFromPrimary 从主节点根据id获取素材
func (s *MaterialDAO) GetByIDsFromPrimary(ctx context.Context, id ...string) ([]*Material, error) {
	objIDs := []ObjectID{}
	for _, v := range id {
		objID, err := primitive.ObjectIDFromHex(v)
		if err != nil {
			return nil, err
		}
		objIDs = append(objIDs, objID)
	}

	cur, err := s.collSelectorWithoutCache.Collection(
		ctx,
		options.Collection().SetReadPreference(readpref.Primary()),
	).Find(ctx, M{materialFieldID: M{"$in": objIDs}})
	if err != nil {
		return nil, err
	}

	datas := []*Material{}
	if err := cur.All(ctx, &datas); err != nil {
		return nil, err
	}
	datas = s.FormatDataUpdateInfo(datas)

	return datas, nil
}

// FindByID 根据指定ID获取素材
func (s *MaterialDAO) FindByID(ctx context.Context, id string) (*Material, error) {
	oid, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, ierr.InvalidArgument("无效素材id", "无效素材id")
	}
	d := &Material{}
	err = s.Collection(ctx).FindOne(ctx, M{"_id": oid}).Decode(d)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, ierr.InvalidArgument("数据不存在", "数据不存在")
	} else if err != nil {
		return nil, err
	}

	if d.IsDeleted {
		return nil, ierr.ErrNotfound
	}

	d.FormatUpdateInfo()

	return d, nil
}

// Insert 新建一个素材,
func (s *MaterialDAO) Insert(ctx context.Context, mat *Material, fn func(context.Context) error) error {
	return s.Database(ctx).Client().UseSession(ctx, func(sessionContext mongo.SessionContext) error {
		_, err := sessionContext.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
			if mat.ID.Hex() == "" || mat.ID.IsZero() {
				mat.ID = primitive.NewObjectID()
			}
			now := time.Now()
			// 初始化版本相关的东西
			for i := range mat.Versions {
				v := mat.Versions[i]
				if v.VersionID.Hex() == "" || v.VersionID.IsZero() {
					v.VersionID = primitive.NewObjectID()
					v.VersionName = "初始版本"
				}
				v.CreatedAt = now
				v.UpdatedAt = now
				v.Status = MaterialStatusEnum.MaterialStatusOffline
			}

			if _, err := s.Collection(sessCtx).InsertOne(sessCtx, mat, nil); err != nil {
				return nil, err
			}

			if fn != nil {
				return nil, fn(sessCtx)
			}

			return nil, nil
		}, options.Transaction().SetReadPreference(readpref.Primary()))

		return err
	})
}

// Update 更新素材
func (s *MaterialDAO) Update(ctx context.Context, id interface{}, doc *Material, fn func(context.Context) error) error {
	return s.Database(ctx).Client().UseSession(ctx, func(sessionContext mongo.SessionContext) error {
		_, err := sessionContext.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
			if _, err := s.Collection(sessCtx).UpdateByID(sessCtx, id, M{"$set": doc}); err != nil {
				return nil, err
			}

			if fn != nil {
				return nil, fn(sessCtx)
			}

			return nil, nil
		}, options.Transaction().SetReadPreference(readpref.Primary()))

		return err
	})
}

// Count 根据查找条件计算数量
func (s *MaterialDAO) Count(ctx context.Context, opts *MaterialFindOptions) (int64, error) {
	f, err := opts.Cond()
	if err != nil {
		return 0, err
	}

	return s.Collection(ctx).CountDocuments(ctx, f)
}

// Find 根据指定条件查找素材
func (s *MaterialDAO) AggregateFind(
	ctx context.Context,
	opts *MaterialFindOptions,
) ([]*Material, *pmongo.PageCount, error) {
	filter, err := opts.Cond()
	if err != nil {
		return nil, nil, err
	}

	sortOperate := A{
		M{"$skip": (opts.Page.Page - 1) * opts.Page.PageSize},
		M{"$limit": opts.Page.PageSize},
	}

	basicOperation := A{
		M{"$sort": M{"_id": -1}},
		M{
			"$addFields": M{
				"iosMin": M{
					"$function": M{
						"body": jsVersionParseFunc,
						"args": A{fmt.Sprintf("$%s", materialDefVersionFieldPlatformVersion+"."+"iOS.min")},
						"lang": "js",
					},
				},
				"iosMax": M{
					"$function": M{
						"body": jsVersionParseFunc,
						"args": A{fmt.Sprintf("$%s", materialDefVersionFieldPlatformVersion+"."+"iOS.max")},
						"lang": "js",
					},
				},
				"androidMin": M{
					"$function": M{
						"body": jsVersionParseFunc,
						"args": A{fmt.Sprintf("$%s", materialDefVersionFieldPlatformVersion+"."+"Android.min")},
						"lang": "js",
					},
				},
				"androidMax": M{
					"$function": M{
						"body": jsVersionParseFunc,
						"args": A{fmt.Sprintf("$%s", materialDefVersionFieldPlatformVersion+"."+"Android.max")},
						"lang": "js",
					},
				},
			},
		},
		M{"$match": filter},
	}

	cur, err := s.dao.Collection(ctx).Aggregate(ctx, append(basicOperation, sortOperate...))
	if err != nil {
		return nil, nil, err
	}

	ms := []*Material{}
	err = cur.All(ctx, &ms)
	if err != nil {
		return nil, nil, err
	}

	ms = s.FormatDataUpdateInfo(ms)

	page, ok := opts.Pageable()
	if !ok {
		return ms, nil, nil
	}

	type count struct {
		ID    string `bson:"_id"`
		Count int64  `bson:"count"`
	}

	obtainCount := []*count{}
	cur, err = s.dao.Collection(ctx).Aggregate(
		ctx, append(
			basicOperation,
			M{"$group": M{
				"_id":   nil,
				"count": M{"$sum": 1},
			}},
			M{"$project": M{
				"_id":   0,
				"count": "$count"},
			}),
	)
	if err != nil {
		return nil, nil, err
	}

	err = cur.All(ctx, &obtainCount)
	if err != nil {
		return nil, nil, err
	}

	var totalCount int64
	if len(obtainCount) > 0 {
		totalCount = obtainCount[0].Count
	}

	pc := &pmongo.PageCount{
		Page:      *page,
		Count:     totalCount,
		TotalPage: int64(math.Ceil(float64(totalCount) / float64(page.PageSize))),
	}

	return ms, pc, nil
}

// Find 根据指定条件查找素材
func (s *MaterialDAO) Find(ctx context.Context, opts *MaterialFindOptions) ([]*Material, *pmongo.PageCount, error) {
	datas, pC, err := s.dao.Search(ctx, opts)
	datas = s.FormatDataUpdateInfo(datas)

	return datas, pC, err
}

// BatchUpdateStatus 批量改变素材状态
// 未指定版本只改变默认版本的状态
func (s *MaterialDAO) BatchUpdateStatus(
	ctx context.Context, ids, versionIDs []string,
	status MaterialStatus, fn func(context.Context) error,
) error {
	oids, err := strIDs2ObjIDs(ids)
	if err != nil {
		return err
	}

	where := primitive.M{materialFieldID: primitive.M{"$in": oids}}

	update := primitive.M{materialDefVersionFieldStatus: status}
	// 带版本则更新版本对应的状态，否则只修改默认版本
	if len(versionIDs) > 0 {
		voids, err := strIDs2ObjIDs(versionIDs)
		if err != nil {
			return err
		}

		where[materialFieldVersionID] = primitive.M{"$in": voids}
		update = primitive.M{updateMaterialVersionStatus: status}
	}

	tNow := time.Now()
	userName, _ := iuser.GetUserFromMata(ctx)
	update["updatedAt"] = tNow
	update["mender"] = userName

	return s.Database(ctx).Client().UseSession(
		ctx,
		func(sessionContext mongo.SessionContext) error {
			_, err := sessionContext.WithTransaction(
				ctx,
				func(sessCtx mongo.SessionContext) (interface{}, error) {
					if _, err := s.Collection(sessCtx).UpdateMany(sessCtx, where, op.Set(update), nil); err != nil {
						return nil, err
					}

					if fn != nil {
						return nil, fn(sessCtx)
					}

					return nil, nil
				},
				options.Transaction().SetReadPreference(readpref.Primary()),
			)

			return err
		},
	)
}

// GetByIDs 根据id批量获取素材
func (s *MaterialDAO) GetByIDs(ctx context.Context, ids []primitive.ObjectID) ([]*Material, error) {
	var res []*Material
	filter := M{materialFieldID: M{dbOPTIn: ids}, materialFieldIsDeleted: false}
	cur, err := s.Collection(ctx).Find(ctx, filter)
	if err != nil {
		return nil, err
	}

	err = cur.All(ctx, &res)
	res = s.FormatDataUpdateInfo(res)

	return res, err

}

// GetByIDs 根据id批量获取素材
func (s *MaterialDAO) GetByIDsWithDeleted(ctx context.Context, ids []primitive.ObjectID, includeDel bool) ([]*Material, error) {
	var res []*Material
	filter := M{materialFieldID: M{dbOPTIn: ids}}

	if !includeDel {
		filter[materialFieldIsDeleted] = includeDel
	}

	cur, err := s.Collection(ctx).Find(ctx, filter)
	if err != nil {
		return nil, err
	}

	return res, cur.All(ctx, &res)
}

// GetByIDsAll 根据id批量获取素材,不过滤状态
func (s *MaterialDAO) GetByIDsAll(ctx context.Context, ids []primitive.ObjectID) ([]*Material, error) {
	var res []*Material
	filter := M{materialFieldID: M{dbOPTIn: ids}, materialFieldIsDeleted: false}
	cur, err := s.Collection(ctx).Find(ctx, filter)
	if err != nil {
		return nil, err
	}

	err = cur.All(ctx, &res)
	res = s.FormatDataUpdateInfo(res)

	return res, err
}

// GetTagIDs 获取标签
func (s *MaterialDAO) GetTagIDs(ctx context.Context, _, typeID string) ([]string, error) {
	a := A{
		M{"$match": M{"typeID": typeID, "isDeleted": false, "versions.tag": M{"$ne": "null"}}},
		M{"$project": M{"_id": 0, "tag": M{"$arrayElemAt": A{"$versions.tag", 0}}}},
		M{"$unwind": "$tag"},
		M{"$group": M{"_id": "$tag"}},
	}

	cur, err := s.Collection(ctx).Aggregate(ctx, a)
	if err != nil {
		return nil, err
	}
	ts := []struct {
		TagID string `bson:"_id"`
	}{}
	if err := cur.All(ctx, &ts); err != nil {
		return nil, err
	}
	res := []string{}
	for _, v := range ts {
		res = append(res, v.TagID)
	}
	return res, nil
}

// GetByTypeID 根据素材类型id获取素材
func (s *MaterialDAO) GetByTypeID(ctx context.Context, typeID string) ([]*Material, error) {
	var res []*Material
	filter := M{materialFieldTypeID: typeID, materialFieldIsDeleted: false}

	cur, err := s.Collection(ctx).Find(ctx, filter)
	if err != nil {
		return nil, err
	}

	err = cur.All(ctx, &res)
	res = s.FormatDataUpdateInfo(res)

	return res, err
}

// GetByTypeID 根据素材类型id统计素材
func (s *MaterialDAO) CountByTypeID(ctx context.Context, typeID string) (int64, error) {
	return s.Collection(ctx).CountDocuments(ctx, M{"typeID": typeID, "isDeleted": false})
}

func materialAutoExpiredFilter() primitive.M {
	cur := time.Now().Add(delayTime)
	return primitive.M{
		"$and": []interface{}{
			primitive.M{
				materialFieldDatePeriodEnd: primitive.M{"$lt": cur.Unix()},
			},
			primitive.M{
				materialFieldDatePeriodEnd: primitive.M{"$gt": 0},
			},
		},
		materialFieldStatus: primitive.M{
			"$ne": MaterialStatusEnum.MaterialStatusExpired,
		},
	}
}

func strIDs2ObjIDs(ids []string) ([]primitive.ObjectID, error) {
	oids := make([]primitive.ObjectID, 0)
	for _, id := range ids {
		oid, err := primitive.ObjectIDFromHex(id)
		if err != nil {
			return nil, ierr.InvalidArgument(fmt.Sprintf("invalid  id '%s',error=%s", id, err.Error()))
		}

		oids = append(oids, oid)
	}

	return oids, nil
}

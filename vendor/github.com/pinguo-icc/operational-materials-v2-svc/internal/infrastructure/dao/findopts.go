package dao

import (
	"encoding/json"
	"fmt"
	"strings"

	fieldvalue "github.com/pinguo-icc/field-definitions/pkg/fieldvalue2"
	"github.com/pinguo-icc/go-base/v2/ierr"
	pver "github.com/pinguo-icc/go-base/v2/version"
	"github.com/pinguo-icc/go-lib/v2/logger"
	pmongo "github.com/pinguo-icc/kratos-library/v2/mongo"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

const (
	materialFiledDatePeriodStart           = "versions.validDuration.begin"
	materialFieldName                      = "versions.name"
	materialFieldDatePeriodEnd             = "versions.validDuration.end"
	materialFieldStatus                    = "versions.status"
	materialFieldID                        = "_id"
	materialFieldVersionID                 = "versions.versionID"
	materialFieldIsDeleted                 = "isDeleted"
	materialFieldTypeID                    = "typeID"
	materialFieldScope                     = "scope"
	materialDefVersionFieldName            = "versions.0.name"
	materialDefVersionFieldVIP             = "versions.0.vip"
	materialDefVersionFieldStatus          = "versions.0.status"
	materialDefVersionFieldTagIDs          = "versions.0.tag"
	materialDefVersionFieldPlatform        = "versions.0.platform"
	materialDefVersionFieldPlatformVersion = "versions.clientVersion.v"
	dbOPTIn                                = "$in"
	updateMaterialVersionStatus            = "versions.$.status"
	categoryFieldName                      = "versions.name"
	materialFieldSummary                   = "versions.summary"
)

type ClientVersion map[string]*pver.ClientVersion

func (c ClientVersion) IntersectionFilter() bson.A {
	singleFilter := func(platform string, val int) bson.A {

		platform = strings.ToLower(platform)
		min, max := platform+"Min", platform+"Max"
		return bson.A{
			bson.M{"$or": bson.A{
				bson.M{min: 0},
				bson.M{min: bson.M{"$lte": val}},
			}},
			bson.M{"$or": bson.A{
				bson.M{max: 0},
				bson.M{max: bson.M{"$gte": val}},
			}},
		}
	}

	finalA := bson.A{}
	for k, v := range c {
		a := bson.A{}
		if v.Min != 0 {
			a = append(a, bson.M{
				"$and": singleFilter(k, int(v.Min)),
			})
		}

		if v.Max != 0 {
			a = append(a, bson.M{
				"$and": singleFilter(k, int(v.Max)),
			})
		}

		if len(a) > 0 {
			finalA = append(finalA, M{"$or": a})
		}
	}

	return finalA
}

func (c ClientVersion) InclusionFilter() bson.A {
	bothLessFilter := func(platform string, val int) bson.A {
		platform = strings.ToLower(platform)
		min, max := platform+"Min", platform+"Max"

		return bson.A{
			bson.M{"$or": bson.A{
				bson.M{min: 0},
				bson.M{min: bson.M{"$lte": val}},
			}},
			bson.M{"$or": bson.A{
				bson.M{max: 0},
				bson.M{max: bson.M{"$lte": val}},
			}},
		}
	}

	bothGreaterFilter := func(platform string, val int) bson.A {
		platform = strings.ToLower(platform)
		min, max := platform+"Min", platform+"Max"

		return bson.A{
			bson.M{"$or": bson.A{
				bson.M{min: 0},
				bson.M{min: bson.M{"$gte": val}},
			}},
			bson.M{"$or": bson.A{
				bson.M{max: 0},
				bson.M{max: bson.M{"$gte": val}},
			}},
		}
	}

	finalA := bson.A{}
	// combine perspective query for ios and android.
	for k, v := range c {
		a := bson.A{}
		if v.Min != 0 {
			a = append(a, bson.M{
				"$and": bothGreaterFilter(k, int(v.Min)),
			})
		}

		if v.Max != 0 {
			a = append(a, bson.M{
				"$and": bothLessFilter(k, int(v.Max)),
			})
		}

		if len(a) > 0 {
			// make sure max and min both are greater or less than target platform boudary.
			finalA = append(finalA, M{"$and": a})
		}
	}

	return finalA
}

// MaterialFindOptions 与版本相关属性只查默认版本
type MaterialFindOptions struct {
	logger           logger.Logger
	scope            *string
	ClientVersion    ClientVersion
	UseTag           *bool
	isVIP            *int
	name             *string
	summary          *string
	typeID           string
	ExactMatchFields []ExactMatchField
	TagIDs           []string
	IDs              []string
	platform         []string
	status           []string
	excludeIDs       []primitive.ObjectID
	typeIDs          []string
	pmongo.Sort
	pmongo.Page
	NilIsDeleted bool
}

type ExactMatchField struct {
	Key   string
	Value string
	Type  ExactMatchFieldValueType
}

func (s *MaterialFindOptions) ExcludeID(id primitive.ObjectID) *MaterialFindOptions {
	if s.excludeIDs == nil {
		s.excludeIDs = []primitive.ObjectID{}
	}
	s.excludeIDs = append(s.excludeIDs, id)

	return s
}

func (s *MaterialFindOptions) SetExactMatchFields(v []ExactMatchField) *MaterialFindOptions {
	s.ExactMatchFields = v

	return s
}

func (s *MaterialFindOptions) SetPlatformVersion(v *fieldvalue.Version) *MaterialFindOptions {

	if v != nil && v.V != nil {
		clientVersion := make(ClientVersion)
		for k, v := range v.V {
			pcv := new(pver.ClientVersion)

			pcv.Max, _ = pver.Parse(v.Max)
			pcv.Min, _ = pver.Parse(v.Min)
			for _, v := range v.Unsupported {
				unsupported, _ := pver.Parse(v)
				pcv.Unsupported = append(pcv.Unsupported, unsupported)
			}

			clientVersion[k] = pcv
		}

		s.ClientVersion = clientVersion
	}

	return s
}

func (s *MaterialFindOptions) SetIsVIP(v string) *MaterialFindOptions {
	if v == "" {
		s.isVIP = nil

		return s
	}

	isVIP := 0
	// 当大于1时表示非VIP
	if v == MaterialSearchIsVIPEnum.IsVIP {
		isVIP = 1
	}
	s.isVIP = &isVIP

	return s
}

func (s *MaterialFindOptions) SetIDs(v []string) *MaterialFindOptions {
	if len(v) == 0 {
		return s
	}

	s.IDs = v

	return s
}

func (s *MaterialFindOptions) SetName(v string) *MaterialFindOptions {
	if v == "" {
		s.name = nil
	} else {
		s.name = &v
	}

	return s
}

func (s *MaterialFindOptions) SetSummary(v string) *MaterialFindOptions {
	if v == "" {
		s.summary = nil
	} else {
		s.summary = &v
	}

	return s
}

func (s *MaterialFindOptions) SetScope(v string) *MaterialFindOptions {
	if v == "" {
		s.scope = nil

		return s
	}
	s.scope = &v

	return s
}

func (s *MaterialFindOptions) SetPlatform(v string) *MaterialFindOptions {
	platforms := []string{}
	if v != "" {
		platforms = strings.Split(v, ",")
	}

	s.platform = platforms

	return s
}

func (s *MaterialFindOptions) SetStatus(v []string) *MaterialFindOptions {
	if v != nil {
		if strings.Join(v, "") == "" {
			v = nil
		}
	}

	s.status = v

	return s
}

func (s *MaterialFindOptions) SetUseTag(v *bool) *MaterialFindOptions {
	s.UseTag = v

	return s
}

func (s *MaterialFindOptions) SetTagIDs(v []string) *MaterialFindOptions {
	if v != nil {
		if strings.Join(v, "") == "" {
			v = nil
		}
	}
	s.TagIDs = v

	return s
}

func (s *MaterialFindOptions) SetTypeID(v string) *MaterialFindOptions {
	s.typeID = v

	return s
}

func (s *MaterialFindOptions) SetTypeIDs(v []string) *MaterialFindOptions {
	s.typeIDs = v

	return s
}

func (s *MaterialFindOptions) SetNilIsDeleted(v bool) *MaterialFindOptions {
	s.NilIsDeleted = v

	return s
}

func (s *MaterialFindOptions) typeIDFilter(where primitive.M) primitive.M {
	if s.typeID != "" {
		where[materialFieldTypeID] = s.typeID
	}

	return where
}

func (s *MaterialFindOptions) delFilter(where primitive.M) {
	where[materialFieldIsDeleted] = false
}

func (s *MaterialFindOptions) nilIsDeletedFilter(where primitive.M) {
	if s.NilIsDeleted {
		delete(where, materialFieldIsDeleted)
	}
}

func (s *MaterialFindOptions) typeIDsFilter(where primitive.M) {
	if len(s.typeIDs) != 0 {
		where[materialFieldTypeID] = primitive.M{dbOPTIn: s.typeIDs}
	}
}

func (s *MaterialFindOptions) versionFilter(where primitive.M) {
	if s.ClientVersion != nil {
		// 兼容无平台限制的素材
		// a := bson.A{bson.M{materialDefVersionFieldPlatformVersion: nil}}
		a := bson.A{}

		// 素材平台版本区间有交集
		intersectionSituation := s.ClientVersion.IntersectionFilter()
		if len(intersectionSituation) > 0 {
			a = append(a, bson.M{"$and": intersectionSituation})
		}

		// 包含素材平台版本区间
		inclusionSituation := s.ClientVersion.InclusionFilter()
		if len(inclusionSituation) > 0 {
			a = append(a, bson.M{"$and": inclusionSituation})
		}

		if len(a) > 0 {
			where["$or"] = a
		}
	}
}

func (s *MaterialFindOptions) nameFilter(where primitive.M) {
	if s.name != nil {
		where[materialDefVersionFieldName] = primitive.Regex{
			Pattern: *s.name,
		}
	}
}

func (s *MaterialFindOptions) summaryFilter(where primitive.M) {
	if s.summary != nil {
		where[materialFieldSummary] = s.summary
	}
}

func (s *MaterialFindOptions) isVipFilter(where primitive.M) {
	if s.isVIP != nil {
		where[materialDefVersionFieldVIP] = *s.isVIP
	}
}

func (s *MaterialFindOptions) scopeFilter(where primitive.M) {
	if s.scope != nil {
		where[materialFieldScope] = *s.scope
	}
}

func (s *MaterialFindOptions) statusFilter(where primitive.M) {
	if len(s.status) > 0 {
		where[materialDefVersionFieldStatus] = primitive.M{dbOPTIn: s.status}
	}
}

func (s *MaterialFindOptions) useTagFilter(where primitive.M) {
	if s.UseTag != nil {
		if *s.UseTag {
			// 已使用标签 数组指定位置的匹配这样写才起作用 string 表示是数组元素的类型
			where["$and"] = A{
				M{materialDefVersionFieldTagIDs: M{"$type": "string"}},
			}

			return
		}
		// 未使用标签
		where["$or"] = A{
			M{materialDefVersionFieldTagIDs: M{"$size": 0}},
			M{materialDefVersionFieldTagIDs: M{"$exists": false}},
			M{materialDefVersionFieldTagIDs: M{"$type": "null"}},
		}
	}
}
func (s *MaterialFindOptions) tagIDsFilter(where primitive.M) {
	if (s.UseTag == nil || *s.UseTag) && len(s.TagIDs) > 0 {
		where[materialDefVersionFieldTagIDs] = M{dbOPTIn: s.TagIDs}
	}
}

func (s *MaterialFindOptions) paltformFilter(where primitive.M) {
	if len(s.platform) != 0 {
		where[materialDefVersionFieldPlatform] = primitive.M{dbOPTIn: s.platform}
	}
}

func (s *MaterialFindOptions) idsFilter(where primitive.M) error {
	if len(s.IDs) == 0 {
		return nil
	}
	oids, err := strIDs2ObjIDs(s.IDs)
	if err != nil {
		return err
	}

	where[materialFieldID] = primitive.M{dbOPTIn: oids}

	return nil
}

func (s *MaterialFindOptions) excludeIDsFilter(where primitive.M) {
	if len(s.excludeIDs) > 0 {
		where["_id"] = primitive.M{"$nin": s.excludeIDs}
	}
}

// ExactMatchFieldFilter 准确的字段匹配
// TODO: 字段需重构此处需重新处理
func (s *MaterialFindOptions) ExactMatchFieldFilter(where primitive.M) error {
	if len(s.ExactMatchFields) == 0 {
		return nil
	}

	for _, exactMatchField := range s.ExactMatchFields {
		if exactMatchField.Key == "" {
			fmt.Printf("material search warning, the exact field key is nil")

			continue
		}
		if exactMatchField.Type == "" {
			exactMatchField.Type = ExactMatchFieldValueTypeEnum.String
		}
		switch exactMatchField.Type {
		case ExactMatchFieldValueTypeEnum.String:
			where[exactMatchField.Key] = exactMatchField.Value
		case ExactMatchFieldValueTypeEnum.JSON:
			var tmp interface{}
			err := json.Unmarshal([]byte(exactMatchField.Value), &tmp)
			if err != nil {
				msg := fmt.Sprintf(
					"build material search exact match field failed, fieldName=%s, message=%s",
					exactMatchField.Key,
					err.Error(),
				)

				return ierr.InvalidArgument(msg, msg)
			}

			var andWhere []interface{}
			if _, ok := where["$and"]; !ok {
				andWhere = make([]interface{}, 0)
			} else {
				andWhere = where["$and"].([]interface{})
			}

			andWhere = append(andWhere, tmp)
			where["$and"] = andWhere
		}
	}

	return nil
}

func (s *MaterialFindOptions) Cond() (interface{}, error) {
	if len(s.IDs) > 0 && len(s.excludeIDs) > 0 {
		return nil, ierr.InvalidArgument("both IDs and ExcludeIDs are filled")
	}

	where := primitive.M{}
	s.delFilter(where)
	s.typeIDFilter(where)
	s.typeIDsFilter(where)
	s.summaryFilter(where)
	s.statusFilter(where)
	s.useTagFilter(where)
	s.tagIDsFilter(where)
	s.paltformFilter(where)
	s.statusFilter(where)
	s.isVipFilter(where)
	s.scopeFilter(where)
	s.versionFilter(where)
	s.nameFilter(where)

	if err := s.idsFilter(where); err != nil {
		return nil, err
	}

	s.excludeIDsFilter(where)

	if err := s.ExactMatchFieldFilter(where); err != nil {
		return nil, err
	}

	return where, nil
}

func (s *MaterialFindOptions) SetPage(page int) *MaterialFindOptions {
	if page == 0 {
		page = 1
	}
	s.Page.Page = page
	return s
}

func (s *MaterialFindOptions) SetPageSize(pageSize int) *MaterialFindOptions {
	if pageSize == 0 {
		pageSize = 20
	}
	s.Page.PageSize = pageSize
	return s
}

func (s *MaterialFindOptions) SetSort(sort string) *MaterialFindOptions {
	s.Sort = []string{sort}
	return s
}

func NewMaterialFindOptions(loger logger.Logger) *MaterialFindOptions {
	return &MaterialFindOptions{
		logger: loger,
		Page:   pmongo.Page{},
	}
}

type CategoryFindOptions struct {
	parentIDs []string
	name      *string
	typeID    string
	IDs       []string
	scope     *string
	logger    logger.Logger
	exactName *string // 全匹配搜索
	pmongo.Sort
	pmongo.Page
}

func (s *CategoryFindOptions) SetExactName(v string) *CategoryFindOptions {
	if v == "" {
		s.exactName = nil
	} else {
		s.exactName = &v
	}
	return s
}

func (s *CategoryFindOptions) SetPage(page int) *CategoryFindOptions {
	s.Page.Page = page
	return s
}

func (s *CategoryFindOptions) SetPageSize(pageSize int) *CategoryFindOptions {
	s.Page.PageSize = pageSize
	return s
}

func (s *CategoryFindOptions) SetSort(sort string) *CategoryFindOptions {
	s.Sort = []string{sort}
	return s
}

func (s *CategoryFindOptions) SetIDs(v []string) *CategoryFindOptions {
	if strings.Join(v, "") == "" {
		v = nil
	}
	s.IDs = v
	return s
}

func (s *CategoryFindOptions) SetScope(v string) *CategoryFindOptions {
	if v == "" {
		s.scope = nil
		return s
	}
	s.scope = &v
	return s
}

func (s *CategoryFindOptions) SetName(v string) *CategoryFindOptions {
	if v == "" {
		s.name = nil
	} else {
		s.name = &v
	}
	return s
}

func (s *CategoryFindOptions) SetParentIDs(ids []string) *CategoryFindOptions {
	pids := make([]string, 0)
	for _, v := range ids {
		if v == "" {
			continue
		}
		pids = append(pids, v)
	}
	s.parentIDs = pids
	return s
}

func (s *CategoryFindOptions) SetTypeID(v string) *CategoryFindOptions {
	s.typeID = v
	return s
}

func (s *CategoryFindOptions) Cond() (interface{}, error) {
	where := primitive.M{}
	if s.name != nil {
		where[categoryFieldName] = primitive.Regex{
			Pattern: *s.name,
		}
	}
	if s.exactName != nil {
		where[categoryFieldName] = *s.exactName
	}

	if s.scope != nil && *s.scope != "" {
		where["scope"] = primitive.M{"$in": []string{*s.scope}}
	}

	if len(s.parentIDs) > 0 {
		where["parent"] = M{
			"$in": s.parentIDs,
		}
	}
	if len(s.IDs) > 0 {
		ids := make([]primitive.ObjectID, 0)
		for _, id := range s.IDs {
			oid, err := primitive.ObjectIDFromHex(id)
			if err != nil {
				return nil, err
			}
			ids = append(ids, oid)
		}
		where["_id"] = primitive.M{"$in": ids}
	}
	where["isDeleted"] = false
	if s.typeID != "" {
		where["typeID"] = s.typeID
	}
	if s.logger != nil {
		j, _ := json.Marshal(where)
		s.logger.Debugf("filter where: %s", j)
	}
	return where, nil
}

package dao

import (
	"context"
	"fmt"
	"sort"
	"time"

	"github.com/pinguo-icc/go-base/v2/ierr"
	pver "github.com/pinguo-icc/go-base/v2/version"
	pmongo "github.com/pinguo-icc/kratos-library/v2/mongo"
	"github.com/pinguo-icc/kratos-library/v2/mongo/op"
	"github.com/pinguo-icc/operational-basic-svc/pkg/denv"
	dpkg "github.com/pinguo-icc/operations-data-env-svc/pkg"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.mongodb.org/mongo-driver/mongo/readpref"
)

type PlanType string

const (
	Basically PlanType = "basically"
	Exactly   PlanType = "exactly"
)

type UserSelectionType uint8

const (
	DefaultUserSelection UserSelectionType = iota
	UserProperties
	UserGroups
)

type Plan struct {
	Period                Period    `bson:",inline"`
	DecisionDataChangedAt time.Time `bson:"decisionDataChangedAt"`
	*EditInfo             `bson:",inline"`
	Type                  PlanType          `bson:"type"`
	Name                  string            `bson:"name"`
	Scope                 string            `bson:"scope"`
	PlacingContent        []*PlacingContent `bson:"placingContents"`
	UserSelection         UserSelection     `bson:"userSelection"`
	DupUserSelection      UserSelection     `bson:"dupUserSelection"`
	Priority              uint              `bson:"priority"`
	PosID                 ID                `bson:"posID"`
	ID                    ID                `bson:"_id,omitempty"`
	Active                bool              `bson:"active"`
	IsDeleted             bool              `bson:"isDeleted"`
}

type UserSelection struct {
	UserProperties []*UserSelectionProperty `bson:"userProperties"`
	UserGroupsID   []string                 `bson:"userGroupsID"`
	Type           UserSelectionType        `bson:"type"`
}

type UserSelectionProperty struct {
	Code          string                         `bson:"code"`
	Op            string                         `bson:"op"`
	Value         []string                       `bson:"value"`
	ClientVersion map[string]*pver.ClientVersion `bson:"clientVersion"`
	Platform      []string                       `bson:"platform"`
}

type PlacingContent struct {
	CategoryTypeDefID string             `bson:"categoryTypeDefID,omitempty"`
	Categories        []*PlacingCategory `bson:"categories,omitempty"`
	Materials         []*PlacingMaterial `bson:"materials,omitempty"`
	ID                ID                 `bson:"id"`
	Ratio             uint8              `bson:"ratio"`
}

func (pc *PlacingContent) AddMaterial(materialId, versionId string, sortOrder int) error {
	if pc == nil {
		return ierr.InvalidArgument("内容分组不存在", "内容分组不存在")
	}

	if l := len(pc.Materials); sortOrder > l+1 || sortOrder < 1 {
		msg := fmt.Sprintf("素材添加的序号不合法：序号 %d, 允许的最大序号：%d", sortOrder, l+1)

		return ierr.InvalidArgument(msg, msg)
	}

	exists := false
	for _, m := range pc.Materials {
		if m.ID == materialId {
			exists = true
			break
		}
	}

	if exists {
		return ierr.InvalidArgument("要添加的素材："+materialId+"已存在", "素材已被投放")
	}

	// 执行添加逻辑
	addM := &PlacingMaterial{
		VIP:       new(bool),
		Period:    &Period{},
		ID:        materialId,
		VersionID: versionId,
	}
	addPos := sortOrder - 1
	newMs := make([]*PlacingMaterial, len(pc.Materials)+1)
	copy(newMs[:addPos], pc.Materials[:addPos])
	newMs[addPos] = addM
	copy(newMs[addPos+1:], pc.Materials[addPos:])
	pc.Materials = newMs

	return nil
}

func (pc *PlacingContent) GetCategory(categoryId string) (*PlacingCategory, error) {
	if pc == nil {
		return nil, ierr.InvalidArgument("内容组不存在", "内容组不存在")
	}

	for _, c := range pc.Categories {
		if c.ID == categoryId {
			return c, nil
		}
	}

	return nil, ierr.InvalidArgument("分类:"+categoryId+"不存在", "分类不存在")
}

func (pc *PlacingContent) DeleteMaterial(materialId string) error {
	if pc == nil {
		return ierr.InvalidArgument("内容组不存在", "内容组不存在")
	}

	mIndex := -1
	for i, m := range pc.Materials {
		if m.ID == materialId {
			mIndex = i
		}
	}

	if mIndex != -1 {
		pc.Materials = append(pc.Materials[:mIndex], pc.Materials[mIndex+1:]...)
	}

	return nil
}

func (pc *PlacingContent) moveMaterialPosition(materialId, versionId string, sortOrder int) error {
	if pc == nil {
		return ierr.InvalidArgument("内容分类不存在", "内容分类不存在")
	}

	if l := len(pc.Materials); sortOrder < 1 || sortOrder > l {
		msg := fmt.Sprintf("素材移动的序号不合法：序号 %d, 允许的最大序号：%d", sortOrder, l)

		return ierr.InvalidArgument(msg, msg)
	}

	oldIdx := -1
	for i, m := range pc.Materials {
		if m.ID == materialId {
			oldIdx = i

			break
		}
	}

	if oldIdx == -1 {
		return ierr.InvalidArgument("素材："+materialId+"不存在", "素材不存")
	}

	nPos := sortOrder - 1
	if nPos == oldIdx {
		pc.Materials[nPos].VersionID = versionId

		return nil
	}

	ns, err := moveMaterials(pc.Materials, oldIdx, nPos)
	if err != nil {
		return err
	}

	ns[nPos].VersionID = versionId
	pc.Materials = ns

	return nil
}

type PlacingCategory struct {
	ID        string             `bson:"id"`
	PID       string             `bson:"pid,omitempty"`
	Active    *bool              `bson:"active,omitempty"`
	Period    *Period            `bson:"period,omitempty"`
	Materials []*PlacingMaterial `bson:"materials"`
}

func (pc *PlacingCategory) DeleteMaterial(materialId string) error {
	if pc == nil {
		return ierr.InvalidArgument("内容分类不存在", "内容分类不存在")
	}

	mIndex := -1
	for i, m := range pc.Materials {
		if m.ID == materialId {
			mIndex = i
		}
	}

	if mIndex != -1 {
		pc.Materials = append(pc.Materials[:mIndex], pc.Materials[mIndex+1:]...)
	}

	return nil
}

func (pc *PlacingCategory) AddMaterial(materialId, versionId string, sortOrder int) error {
	if pc == nil {
		return ierr.InvalidArgument("内容分类不存在", "内容分类不存在")
	}

	if l := len(pc.Materials); sortOrder > l+1 || sortOrder < 1 {
		msg := fmt.Sprintf("素材添加的序号不合法：序号 %d, 允许的最大序号：%d", sortOrder, l+1)

		return ierr.InvalidArgument(msg, msg)
	}

	exists := false
	for _, m := range pc.Materials {
		if m.ID == materialId {
			exists = true

			break
		}
	}

	if exists {
		return ierr.InvalidArgument("要添加的素材："+materialId+"已存在", "素材已被投放")
	}

	// 执行添加逻辑
	addM := &PlacingMaterial{
		VIP:       new(bool),
		Period:    &Period{},
		ID:        materialId,
		VersionID: versionId,
	}
	addPos := sortOrder - 1
	newMs := make([]*PlacingMaterial, len(pc.Materials)+1)
	copy(newMs[:addPos], pc.Materials[:addPos])
	newMs[addPos] = addM
	copy(newMs[addPos+1:], pc.Materials[addPos:])
	pc.Materials = newMs

	return nil
}

func (pc *PlacingCategory) moveMaterialPosition(materialId, versionId string, sortOrder int) error {
	if pc == nil {
		return ierr.InvalidArgument("内容分类不存在", "内容分类不存在")
	}

	if l := len(pc.Materials); sortOrder < 1 || sortOrder > l {
		msg := fmt.Sprintf("素材移动的序号不合法：序号 %d, 允许的最大序号：%d", sortOrder, l)

		return ierr.InvalidArgument(msg, msg)
	}

	oldIdx := -1
	for i, m := range pc.Materials {
		if m.ID == materialId {
			oldIdx = i

			break
		}
	}

	if oldIdx == -1 {
		return ierr.InvalidArgument("素材："+materialId+"不存在", "素材不存")
	}

	nPos := sortOrder - 1
	if nPos == oldIdx {
		pc.Materials[nPos].VersionID = versionId

		return nil
	}

	ns, err := moveMaterials(pc.Materials, oldIdx, nPos)
	if err != nil {
		return err
	}

	ns[nPos].VersionID = versionId
	pc.Materials = ns

	return nil
}

func (p *Plan) Validate() error {
	if p == nil {
		return ierr.InvalidArgument("data is empty", "data is empty")
	}
	if p.Name == "" {
		return ierr.InvalidArgument("name is empty", "name is empty")
	}
	if p.Priority == 0 {
		return ierr.InvalidArgument("priority invalid", "priority invalid")
	}
	if p.Period.Begin.IsZero() {
		return ierr.InvalidArgument("上架时间无效", "上架时间无效")
	}
	if p.UserSelection.Type < 0 || p.UserSelection.Type >= 3 {
		return ierr.InvalidArgument("受众用户类型无效", "受众用户类型无效")
	}
	if p.UserSelection.Type == UserProperties && len(p.UserSelection.UserProperties) == 0 {
		return ierr.InvalidArgument("未选择用户属性", "未选择用户属性")
	}
	if p.UserSelection.Type == UserGroups && len(p.UserSelection.UserGroupsID) == 0 {
		return ierr.InvalidArgument("未选择用户组", "未选择用户组")
	}
	sumRatio := uint8(0)
	for _, v := range p.PlacingContent {
		sumRatio += v.Ratio
	}
	if sumRatio != 100 {
		return ierr.InvalidArgument("内容组流量之和不等于100", "内容组流量之和不等于100")
	}

	return nil
}

// 删除投放计划中的某个素材
func (p *Plan) DeletedMaterial(groupId, categoryId, materialId string) error {
	group, err := p.GetGroup(groupId)
	if err != nil {
		return err
	}

	if categoryId != "" {
		cate, err := group.GetCategory(categoryId)
		if err != nil {
			return err
		}

		return cate.DeleteMaterial(materialId)
	}

	return group.DeleteMaterial(materialId)
}

func (p *Plan) AddMaterial(groupId, categoryId, materialId, versionId string, sortOrder int) error {
	if materialId == "" {
		return ierr.InvalidArgument("素材id不能为空", "素材id不能为空")
	}
	group, err := p.GetGroup(groupId)
	if err != nil {
		return err
	}
	if categoryId != "" {
		cate, err := group.GetCategory(categoryId)
		if err != nil {
			return err
		}

		return cate.AddMaterial(materialId, versionId, sortOrder)
	}

	return group.AddMaterial(materialId, versionId, sortOrder)
}

func (p *Plan) MoveMaterial(groupId, categoryId, materialId, versionId string, sortOrder int) error {
	if materialId == "" {
		return ierr.InvalidArgument("素材id不能为空", "素材id不能为空")
	}
	group, err := p.GetGroup(groupId)
	if err != nil {
		return err
	}
	if categoryId != "" {
		cate, err := group.GetCategory(categoryId)
		if err != nil {
			return err
		}

		return cate.moveMaterialPosition(materialId, versionId, sortOrder)
	}

	return group.moveMaterialPosition(materialId, versionId, sortOrder)
}

func (p *Plan) GetGroup(groupId string) (*PlacingContent, error) {
	if p == nil {
		return nil, ierr.InvalidArgument("计划不存在", "计划不存在")
	}

	for _, g := range p.PlacingContent {
		if g.ID.Hex() == groupId {
			return g, nil
		}
	}

	return nil, ierr.InvalidArgument("内容组:"+groupId+"不存在", "内容组不存在")
}

// IsDuringThePeriod 根据UTC偏移时间以及预取时间判断投放分类是否在有效期中
func (pc *PlacingCategory) IsDuringThePeriod(utcOffset, prefetch int) bool {
	if pc.Period == nil {
		return true
	}

	not := time.Now().Add(time.Duration(utcOffset) * time.Second)
	npf := not.Add(time.Duration(prefetch) * time.Hour).Unix()

	start, end := pc.Period.Unix()
	if start > 0 && start > npf {
		return false
	}

	if end > 0 && end < not.Unix() {
		return false
	}

	return true
}

// CanAssigneData 根据UTC偏移量以及预取时间判断投放分类是否可以下发
func (pc *PlacingCategory) CanAssigneData(utcOffset, prefetch int) bool {
	isActive := func() bool {
		// 依照原逻辑 当pc.Active 为空时默认为上架状态
		if pc.Active == nil {
			return true
		}

		return *pc.Active
	}()

	if pc.Period == nil {
		return isActive
	}

	if !pc.IsDuringThePeriod(utcOffset, prefetch) {
		return false
	}

	return isActive
}

type PlacingMaterial struct {
	VIP       *bool   `bson:"vip"`
	Period    *Period `bson:"period,omitempty"`
	ID        string  `bson:"id"`
	VersionID string  `bson:"versionID"`
}

// IsDuringThePeriod 根据UTC偏移时间以及预取时间判断投放分类是否在有效期中
func (pc *PlacingMaterial) IsDuringThePeriod(utcOffset, prefetch int) bool {
	if pc.Period == nil {
		return true
	}

	not := time.Now().Add(time.Duration(utcOffset) * time.Second)
	npf := not.Add(time.Duration(prefetch) * time.Hour).Unix()

	start, end := pc.Period.Unix()
	if start > 0 && start > npf {
		return false
	}

	if end > 0 && end < not.Unix() {
		return false
	}

	return true
}

// DecisionDataChanged 影响投放结果的决策数据是否发生变更
func (ap Plan) DecisionDataChanged(pc []*PlacingContent, us *UserSelection) bool {
	if len(ap.PlacingContent) != len(pc) {
		return true
	}
	for i := 0; i < len(ap.PlacingContent); i++ {
		if ap.PlacingContent[i].Ratio != pc[i].Ratio {
			return true
		}
	}

	return !ap.UserSelection.Equal(us)
}

func (us UserSelection) Equal(d *UserSelection) bool {
	if us.Type != d.Type {
		return false
	}

	switch us.Type {
	case UserProperties:
		if len(us.UserProperties) != len(d.UserProperties) {
			return false
		}
		a := us.NormalizeUserProperties()
		b := d.NormalizeUserProperties()
		for i := 0; i < len(a); i++ {
			if a[i].Code != b[i].Code || a[i].Op != b[i].Op || !containsSameItems(a[i].Value, b[i].Value) {
				return false
			}
		}

		return true
	case UserGroups:
		if len(us.UserGroupsID) != len(d.UserGroupsID) {
			return false
		}

		return containsSameItems(us.UserGroupsID, d.UserGroupsID)
	}

	return true
}

func (us UserSelection) NormalizeUserProperties() []*UserSelectionProperty {
	r := make([]*UserSelectionProperty, len(us.UserProperties))
	copy(r, us.UserProperties)

	sort.Slice(r, func(i, j int) bool {
		if r[i].Code < r[j].Code {
			return true
		} else if r[i].Code == r[j].Code {
			if r[i].Op < r[j].Op {
				return true
			} else if r[i].Op == r[j].Op {
				return len(r[i].Value) < len(r[j].Value)
			}
		}

		return false
	})

	for i := range r {
		sort.Strings(r[i].Value)
	}

	return r
}

func (up UserSelectionProperty) Equal(d *UserSelectionProperty) bool {
	if up.Code != d.Code || up.Op != d.Op || len(up.Value) != len(d.Value) {
		return false
	}

	return containsSameItems(up.Value, d.Value)
}

func moveMaterials(slice []*PlacingMaterial, fromIndex int, toIndex int) ([]*PlacingMaterial, error) {
	if (fromIndex < 0 || fromIndex >= len(slice)) || (toIndex < 0 || toIndex >= len(slice)) {
		// 检查索引是否在有效范围内
		return nil, ierr.InvalidArgument("素材移动位置不合法", "素材移动位置不合法")
	}

	// 将待移动的元素提取出来
	element := slice[fromIndex]

	if fromIndex < toIndex {
		for i := fromIndex; i < toIndex; i++ {
			slice[i] = slice[i+1]
		}
		slice[toIndex] = element
	} else if fromIndex > toIndex {
		for i := fromIndex; i > toIndex; i-- {
			slice[i] = slice[i-1]
		}
		slice[toIndex] = element
	}

	return slice, nil
}

type PlanDAO struct {
	PosDatabaseSelector
	denv.CollectionSelector
	collSelectorWithoutCache denv.CollectionSelector
	*dao[Plan]
}

func NewPlanDAO(ds PosDatabaseSelector) *PlanDAO {
	cs := denv.NewCollectionSelector(ds, "plan", denv.WithCollectionCache(true))
	cswithoutcache := denv.NewCollectionSelector(ds, "plan", denv.WithCollectionCache(false))
	return &PlanDAO{
		PosDatabaseSelector:      ds,
		CollectionSelector:       cs,
		collSelectorWithoutCache: cswithoutcache,
		dao:                      newDAO[Plan](cs),
	}
}

func (*PlanDAO) CollectionName() string {
	return "plan"
}

// GetByIDsFromPrimary 从主节点根据id获取素材
func (dao *PlanDAO) GetByIDsFromPrimary(ctx context.Context, id ...string) ([]*Plan, error) {
	objIDs := []ObjectID{}
	for _, v := range id {
		objID, err := primitive.ObjectIDFromHex(v)
		if err != nil {
			return nil, err
		}
		objIDs = append(objIDs, objID)
	}
	datas := []*Plan{}
	cur, err := dao.collSelectorWithoutCache.Collection(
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

func (dao *PlanDAO) Save(ctx context.Context, doc *Plan) error {
	if err := doc.Validate(); err != nil {
		return err
	}
	if doc.ID.IsZero() {
		re, err := dao.Collection(ctx).InsertOne(ctx, doc)
		if err != nil {
			return err
		}
		doc.ID = re.InsertedID.(ID)

		return nil
	}

	_, err := dao.Collection(ctx).UpdateByID(ctx, doc.ID, op.Set(doc))

	return err
}

// IsPriorityDuplicate 优先级在“已上架”的投放中是否重复
func (dao *PlanDAO) IsPriorityDuplicate(ctx context.Context, pos ID, p uint) (*Plan, error) {
	w := M{
		"posID":     pos,
		"priority":  p,
		"active":    true,
		"isDeleted": false,
	}
	r := &Plan{}
	err := dao.Collection(ctx).FindOne(ctx, w, options.FindOne().SetProjection(M{"name": 1})).Decode(r)
	if err == mongo.ErrNoDocuments {
		return nil, nil
	} else if err != nil {
		return nil, err
	}

	return r, nil
}

func (dao *PlanDAO) updateStatus(ctx context.Context, id ID, active bool, ignoreOplog bool) error {
	u := M{"active": active}
	if ignoreOplog {
		dpkg.IgnoreOplog("", u)
	}

	res, err := dao.Collection(ctx).UpdateByID(ctx, id, op.Set(u))
	if err != nil {
		return err
	} else if res.MatchedCount == 0 {
		return mongo.ErrNoDocuments
	}

	return nil
}

func (dao *PlanDAO) UpdateStatus(ctx context.Context, id ID, active bool) error {
	return dao.updateStatus(ctx, id, active, false)
}

func (dao *PlanDAO) UpdateStatusWithIgnoreOplog(ctx context.Context, id ID, active bool) error {
	return dao.updateStatus(ctx, id, active, true)
}

func (dao *PlanDAO) CountActivePlanByPosID(ctx context.Context, posID ID) (int64, error) {
	return dao.Collection(ctx).CountDocuments(ctx, M{"posID": posID, "active": true, "isDeleted": false})
}

func (dao *PlanDAO) FindExpiredPlans(ctx context.Context) ([]*Plan, error) {
	end := time.Now().Add(-12 * time.Hour)
	cond := M{
		"active":    true,
		"end":       M{"$exists": true, "$ne": time.Unix(0, 0), "$lt": end},
		"isDeleted": false,
	}

	cur, err := dao.Collection(ctx).Find(ctx, cond)
	if err != nil {
		return nil, err
	}

	var res []*Plan
	err = cur.All(ctx, &res)

	return res, err
}

type SearchPlan struct {
	Type   *PlanType
	Active *bool
	Period *Period
	*UserSelectionType
	Scope       string
	Name        string
	CategoryIDs []string
	MaterialIDs []string
	pmongo.Sort
	pmongo.Page
	PosID          ID
	ReturnContents bool
	IsDeleted      bool
	PosIds         []ID
}

func (s SearchPlan) Cond() (any, error) {
	cond := D{ele("isDeleted", s.IsDeleted)}
	if !s.PosID.IsZero() {
		cond = append(cond, ele("posID", s.PosID))
	} else if len(s.PosIds) > 0 {
		cond = append(cond, ele("posID", op.In(s.PosIds)))
	}
	if s.Type != nil {
		cond = append(cond, ele("type", *s.Type))
	}
	if s.UserSelectionType != nil {
		cond = append(cond, ele("userSelection.type", *s.UserSelectionType))
	}
	if s.Active != nil {
		cond = append(cond, ele("active", *s.Active))
	}
	if s.Scope != "" {
		cond = append(cond, ele("scope", s.Scope))
	}
	if s.Name != "" {
		if objectID, err := primitive.ObjectIDFromHex(s.Name); err == nil {
			cond = append(cond, ele("$or", A{M{"name": M{"regex": s.Name}}, M{"_id": objectID}}))
		} else {
			cond = append(cond, regex("name", s.Name))
		}
	}

	if p := s.Period.cond(); p != nil {
		cond = append(cond, ele("$and", p))
	}

	if len(s.MaterialIDs) > 0 {
		cond = append(cond, ele("$or", A{
			M{"placingContents.categories.materials.id": op.In(s.MaterialIDs)},
			M{"placingContents.materials.id": op.In(s.MaterialIDs)},
		}))
	}

	if len(s.CategoryIDs) > 0 {
		cond = append(cond, ele("placingContents.categories.id", op.In(s.CategoryIDs)))
	}

	return cond, nil
}

func (s SearchPlan) Options() *options.FindOptions {
	if len(s.Sort) == 0 {
		s.Sort = append(s.Sort, "-$natural")
	}

	opt := s.Sort.Options()

	if !s.ReturnContents {
		opt.SetProjection(M{"contents": 0})
	}

	return opt
}

func containsSameItems(a, b []string) bool {
	inA := func(v string) bool {
		for _, s := range a {
			if s == v {
				return true
			}
		}

		return false
	}

	for _, s := range b {
		if !inA(s) {
			return false
		}
	}

	return true
}

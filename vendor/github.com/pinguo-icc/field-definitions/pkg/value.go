package pkg

import (
	"encoding/json"
	"fmt"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/pinguo-icc/go-base/v2/ierr"
	"github.com/pinguo-icc/go-base/v2/uploader"
	pversion "github.com/pinguo-icc/go-base/v2/version"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/bsontype"
	"golang.org/x/text/language"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"

	"github.com/pinguo-icc/field-definitions/api"
)

type E struct {
	Value interface{}
	Key   string
}

type Loader func(interface{}) error

const (
	IOS     = "iOS"
	Android = "Android"
)

// 各字段类型的值定义
// 数据结构可用于后台请求、API下发、数据库存储

var Null *NullValue

type NullValue struct{}

func (n *NullValue) Validate(fd *api.Field) *ValidateError {
	if fd.Required && n == nil {
		return &ValidateError{fd, "不能为空"}
	}
	return nil
}

type String string

func (s String) Validate(fd *api.Field) *ValidateError {
	if fd.Required && strings.TrimSpace(string(s)) == "" {
		return &ValidateError{fd, "不能为空"}
	}
	return nil
}

type VIP bool

func (v VIP) Validate(fd *api.Field) *ValidateError {
	return nil
}

type ValidDuration struct {
	Begin int64 `json:"begin" bson:"begin"`
	End   int64 `json:"end" bson:"end"` // 0 - 表示永久有效
}

func (vd ValidDuration) Validate(fd *api.Field) *ValidateError {
	if fd.Required && vd.Begin == 0 {
		return &ValidateError{fd, "至少包含开始时间"}
	}
	return nil
}

type Platform []string

func (p Platform) Validate(fd *api.Field) *ValidateError {
	if fd.Required && len(p) == 0 {
		return &ValidateError{fd, "不能为空"}
	}
	return nil
}

type Tag []string

func (t Tag) Validate(fd *api.Field) *ValidateError {
	if fd.Required && len(t) == 0 {
		return &ValidateError{fd, "不能为空"}
	}
	return nil
}

type MaterialReference []string

func (r MaterialReference) Validate(fd *api.Field) *ValidateError {
	if fd.Required && len(r) == 0 {
		return &ValidateError{fd, "不能为空"}
	}
	return nil
}

// platform => ClientVersionPayload
type ClientVersion map[string]*ClientVersionPayload

type ClientVersionPayload struct { // 用于接口，mongo中存储使用 github.com/pinguo-icc/go-base/v2/version.ClientVersion
	Min         string   `json:"min"`
	Max         string   `json:"max"`
	Unsupported []string `json:"unsupported"`
}

func (c *ClientVersionPayload) AsSemVersion() (*pversion.ClientVersion, error) {
	return pversion.NewClientVersionFromString(c.Min, c.Max, c.Unsupported)
}

func (c ClientVersionPayload) MashalBSONValue() (bsontype.Type, []byte, error) {
	semVer, err := c.AsSemVersion()
	if err != nil {
		return bsontype.Null, nil, err
	}

	return bson.MarshalValue(semVer)
}

func (c ClientVersion) Validate(fd *api.Field) *ValidateError {
	if fd.Required && len(c) == 0 {
		return &ValidateError{fd, "值不能为空"}
	}
	for p := range c {
		if !IsSupportedPlatform(p) {
			return &ValidateError{fd, "不支持的平台"}
		}
	}

	return nil
}

type ClientLocaleType string

const (
	ClientLocaleCountry  ClientLocaleType = "country"
	ClientLocaleLanguage ClientLocaleType = "language"
	ClientLocaleDefault  ClientLocaleType = "default"
)

type ClientLocale struct {
	Typ      ClientLocaleType `json:"type" bson:"type"`
	Selected []string         `json:"selected" bson:"selected"`
}

func (c ClientLocale) Validate(fd *api.Field) *ValidateError {
	if c.Typ != ClientLocaleCountry && c.Typ != ClientLocaleLanguage && c.Typ != ClientLocaleDefault {
		return &ValidateError{fd, "客户端本地化的类型值不被支持"}
	}
	return nil
}

type Priority uint64

func (p Priority) Validate(_ *api.Field) *ValidateError { return nil }

type NumberRange [2]float64

func (nr NumberRange) Validate(_ *api.Field) *ValidateError { return nil }

type NumberInt int64

func (n NumberInt) Validate(_ *api.Field) *ValidateError {
	return nil
}

type NumberFloat float64

func (n NumberFloat) Validate(_ *api.Field) *ValidateError {
	return nil
}

type Datetime struct {
	Point *int64
	Range *DatetimeRange
}

func (d *Datetime) IsZero() bool {
	if d.Point != nil && *d.Point != 0 {
		return false
	}
	if d.Range != nil && d.Range.Begin != 0 {
		return false
	}
	return true
}

func (d *Datetime) Validate(fd *api.Field) *ValidateError {
	if fd.Required {
		typ := fd.GetDatetime().GetType()

		switch typ {
		case api.CustomizedDatetimeConfig_Point:
			if d.Point == nil || *d.Point == 0 {
				return &ValidateError{fd, "不能为空"}
			}
		case api.CustomizedDatetimeConfig_Range:
			if d.Range == nil || d.Range.Begin == 0 {
				return &ValidateError{fd, "不能为空"}
			}
		}
	}
	return nil
}

func (d *Datetime) Load(val interface{}) error {
	switch v := val.(type) {
	case float64:
		i := int64(v)
		d.Point = &i
		return nil
	case int64:
		d.Point = &v
		return nil
	case map[string]interface{}:
		dr := new(DatetimeRange)
		err := valueConvert(val, dr)
		if err == nil {
			d.Range = dr
		}
		return err
	default:
		rv := reflect.ValueOf(val)
		switch rv.Kind() {
		case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
			v := rv.Int()
			d.Point = &v
			return nil
		}

		return ierr.InvalidArgument("invalid", "invalid")
	}
}

func (d Datetime) MarshalJSON() ([]byte, error) {
	if d.Point != nil {
		return json.Marshal(*d.Point)
	}

	return json.Marshal(d.Range)
}

func (d Datetime) MarshalBSONValue() (bsontype.Type, []byte, error) {
	if d.Point != nil {
		return bson.MarshalValue(d.Point)
	}

	return bson.MarshalValue(d.Range)
}

type DatetimeRange struct {
	Begin int64 `json:"begin" bson:"begin,omitempty"`
	End   int64 `json:"end" bson:"end,omitempty"`
}

func (d DatetimeRange) ToTime() (begin, end time.Time) {
	if d.Begin > 0 {
		begin = time.Unix(d.Begin, 0)
	}
	if d.End > 0 {
		end = time.Unix(d.End, 0)
	}
	return
}

type Enumeration struct {
	Single *string
	Multi  []string
}

func (e *Enumeration) Load(val interface{}) error {
	switch v := val.(type) {
	case string:
		e.Single = &v
	case []string:
		e.Multi = v
	case []interface{}:
		e.Multi = make([]string, 0, len(v))
		for _, mv := range v {
			str, ok := mv.(string)
			if !ok {
				return ierr.InvalidArgument("invalid", "invalid")
			}
			e.Multi = append(e.Multi, str)
		}
	}
	return nil
}

func (e Enumeration) MarshalBSONValue() (bsontype.Type, []byte, error) {
	if e.Single != nil {
		return bson.MarshalValue(*e.Single)
	}

	return bson.MarshalValue(e.Multi)
}

func (e Enumeration) MarshalJSON() ([]byte, error) {
	if e.Single != nil {
		return json.Marshal(*e.Single)
	}

	if len(e.Multi) == 0 {
		return json.Marshal([]string{})
	}
	return json.Marshal(e.Multi)
}

func (e Enumeration) Validate(fd *api.Field) *ValidateError {
	cfg := fd.GetEnumeration()

	allow := func(v string) bool {
		for _, s := range cfg.Items {
			if v == s.Value {
				return true
			}
		}
		return false
	}

	if fd.Required && ((cfg.IsMultiple && len(e.Multi) == 0) || (e.Single != nil && *e.Single == "")) {
		return &ValidateError{fd, "值不能为空"}
	}

	if cfg.IsMultiple {
		for _, v := range e.Multi {
			if !allow(v) {
				return &ValidateError{fd, "非法的选项"}
			}
		}
	} else {
		if e.Single != nil && *e.Single != "" && !allow(*e.Single) {
			return &ValidateError{fd, "非法的选项"}
		}
	}

	return nil
}

// Concise app下发枚举值转换，存储都为string 但下发app端 需转换成对应类型的值。
// 枚举值具体类型是由CustomizedEnumerationConfig.ValueType控制，
// 0 为 string类型，1 为int类型 2 为bool值 3 为浮点值。
func (e Enumeration) Concise(cfg *api.CustomizedEnumerationConfig) interface{} {
	switch cfg.ValueType {
	case 1:
		return e.ConciseInt(cfg)
	case 2:
		return e.ConciseBool(cfg)
	case 3:
		return e.ConciseFloat(cfg)
	default:
		return e.ConciseString(cfg)
	}
}

func (e Enumeration) ConciseString(cfg *api.CustomizedEnumerationConfig) interface{} {
	if !cfg.IsMultiple {
		if e.Single != nil {
			return ConciseEnumeration[string]{Data: *e.Single}
		}

		return ConciseEnumeration[string]{Data: ""}
	}

	if e.Multi == nil {
		e.Multi = []string{}
	}

	return ConciseEnumeration[[]string]{Data: e.Multi}
}

func (e Enumeration) ConciseInt(cfg *api.CustomizedEnumerationConfig) interface{} {
	if !cfg.IsMultiple {
		if e.Single != nil {
			v, _ := strconv.Atoi(*e.Single)

			return ConciseEnumeration[int]{Data: v}
		}

		return nil
	}

	vs := make([]int, 0, len(e.Multi))
	for _, m := range e.Multi {
		im, _ := strconv.Atoi(m)
		vs = append(vs, im)
	}

	return ConciseEnumeration[[]int]{Data: vs}
}

func (e Enumeration) ConciseBool(cfg *api.CustomizedEnumerationConfig) interface{} {
	if !cfg.IsMultiple {
		if e.Single != nil {
			v, _ := strconv.ParseBool(*e.Single)

			return ConciseEnumeration[bool]{Data: v}
		}

		return nil
	}

	vs := make([]bool, 0, len(e.Multi))
	for _, m := range e.Multi {
		im, _ := strconv.ParseBool(m)
		vs = append(vs, im)
	}

	return ConciseEnumeration[[]bool]{Data: vs}
}

func (e Enumeration) ConciseFloat(cfg *api.CustomizedEnumerationConfig) interface{} {
	if !cfg.IsMultiple {
		if e.Single != nil {
			v, _ := strconv.ParseFloat(*e.Single, 64)

			return ConciseEnumeration[float64]{Data: v}
		}

		return nil
	}

	vs := make([]float64, 0, len(e.Multi))
	for _, m := range e.Multi {
		im, _ := strconv.ParseFloat(m, 64)
		vs = append(vs, im)
	}

	return ConciseEnumeration[[]float64]{Data: vs}
}

type EnumerationTypeGeneric interface {
	string | int | bool | float32 | float64 | []string | []int |
		[]bool | []float32 | []float64
}

type ConciseEnumeration[T EnumerationTypeGeneric] struct {
	Data T
}

func (c ConciseEnumeration[T]) MarshalJSON() ([]byte, error) {
	return json.Marshal(c.Data)
}

type ConciseUploadedItem struct {
	URL    string `json:"url"`
	Size   int64  `json:"size"`
	Expire int64  `json:"expire"`
}
type UploadedItem struct {
	URI       string `json:"uri" bson:"uri"`
	URL       string `json:"url" bson:"-"`
	Ext       string `json:"ext" bson:"ext"`
	Size      int64  `json:"size" bson:"size"`
	Expire    int64  `json:"expire" bson:"-"` // 单位：秒
	IsPrivate bool   `json:"isPrivate" bson:"isPrivate"`
}

func (u UploadedItem) Validate(fd *api.Field) *ValidateError {
	if fd.Required && u.URI == "" {
		return &ValidateError{fd, "未上传"}
	}
	return nil
}

func (upItem *UploadedItem) SetURL(url string, expire int64) {
	upItem.URL = url
	upItem.Expire = expire
}

func (upItem *UploadedItem) Concise() *ConciseUploadedItem {
	return &ConciseUploadedItem{
		URL:    upItem.URL,
		Size:   upItem.Size,
		Expire: upItem.Expire,
	}
}

func (upItem *UploadedItem) ConciseGray() *ConciseUploadedItem {
	url := upItem.URL
	ext := strings.ToLower(upItem.Ext)
	if url != "" && (ext == ".jpg" || ext == ".png" || ext == ".jpeg" || ext == ".gif") {
		if strings.Contains(url, "?") {
			url = fmt.Sprintf(`%s%s`, url, "&imageMogr2/colorspace/gray")
		} else {
			url = fmt.Sprintf(`%s%s`, url, "?imageMogr2/colorspace/gray")
		}
	}

	return &ConciseUploadedItem{
		URL:    url,
		Size:   upItem.Size,
		Expire: upItem.Expire,
	}
}

func (upItem *UploadedItem) tryFillURL() error {
	if _uploader == nil {
		return nil
	}

	opt := &uploader.ParseOptions{
		IsPrivate:     upItem.IsPrivate,
		PrivateExpire: time.Hour,
	}

	ret, err := _uploader.ParseURIWithOptions(upItem.URI, opt)
	if err != nil {
		return err
	}

	upItem.URL = ret.Url
	if upItem.IsPrivate {
		upItem.Expire = int64(opt.PrivateExpire / time.Second)
	}

	return nil
}

type ConciseFile struct {
	ConciseUploadedItem
}
type File struct { // 用于后台接口、存储
	UploadedItem `bson:",inline"`
}

type ConciseImage struct {
	ConciseUploadedItem
	Width  int32 `json:"width"`
	Height int32 `json:"height"`
}

type Image struct { // 用于后台接口、存储
	UploadedItem `bson:",inline"`
	Width        int32 `json:"width" bson:"width"`
	Height       int32 `json:"height" bson:"height"`
}

type ContentSource struct {
	Type       string                   `json:"type,omitempty"`
	Properties []*ContentSourceProperty `json:"Properties,omitempty"`
}

func (cs *ContentSource) Validate(fd *api.Field) *ValidateError {

	return nil
}

type ContentSourceProperty struct {
	Code  string   `json:"code,omitempty"`
	Op    string   `json:"op,omitempty"`
	Type  string   `json:"type,omitempty"`
	Value []string `json:"value,omitempty"`
}

type RecommendSystem struct {
	IsEnable bool   `json:"isEnable,omitempty"`
	ModelId  string `json:"modelId,omitempty"`
}

func (r RecommendSystem) Validate(fd *api.Field) *ValidateError {
	return nil
}

type SortRule struct {
	StatictisID string `json:"statictisID,omitempty"`
	Mode        int32  `json:"mode,omitempty"`
}

type SortRules []SortRule

func (srs SortRules) Validate(fd *api.Field) *ValidateError {
	return nil
}

func (img Image) Validate(fd *api.Field) *ValidateError {
	if err := img.UploadedItem.Validate(fd); err != nil {
		return err
	}

	if img.Width == 0 || img.Height == 0 {
		return &ValidateError{fd, "未获取到图像的宽高"}
	}

	sizes := fd.GetImage().GetSupportedSize()
	if len(sizes) > 0 {
		ok := false
		swh := make([]string, 0, len(sizes))

		for _, scfg := range sizes {
			if scfg.Width == img.Width && scfg.Height == img.Height {
				ok = true
				break
			}
			swh = append(swh, fmt.Sprintf("%d×%d", scfg.Width, scfg.Height))
		}
		if !ok {
			return &ValidateError{fd, fmt.Sprintf("图片宽高不符合要求，支持（%s）", strings.Join(swh, ","))}
		}
	}

	return nil
}

func (img *Image) Concise() *ConciseImage {
	if img == nil {
		return nil
	}
	return &ConciseImage{
		ConciseUploadedItem: *img.UploadedItem.Concise(),
		Width:               img.Width,
		Height:              img.Height,
	}
}

func (img *Image) ConciseGray(gray bool) *ConciseImage {
	if !gray {
		return img.Concise()
	}

	if img == nil {
		return nil
	}

	return &ConciseImage{
		ConciseUploadedItem: *img.UploadedItem.ConciseGray(),
		Width:               img.Width,
		Height:              img.Height,
	}
}

type ConciseVideo struct {
	Screenshot *ConciseImage `json:"screenshot"`
	ConciseUploadedItem
	Width  int64 `json:"width"`
	Height int64 `json:"height"`
}

type Video struct {
	Screenshot   *Image `json:"screenshot" bson:"screenshot"`
	UploadedItem `bson:",inline"`
	Width        int64 `json:"width" bson:"width"`
	Height       int64 `json:"height" bson:"height"`
}

func (v *Video) Concise(gray bool) *ConciseVideo {
	if v == nil {
		return nil
	}

	return &ConciseVideo{
		ConciseUploadedItem: *v.UploadedItem.Concise(),
		Width:               v.Width,
		Height:              v.Height,
		Screenshot:          v.Screenshot.ConciseGray(gray),
	}
}

// =========================================================
// =====================      Goto    ======================
// =========================================================

type GotoType string

const (
	GotoLink     GotoType = "link"
	GotoMaterial GotoType = "material"
	GotoHTML5    GotoType = "html5"
)

var (
	emptyStruct      = struct{}{}
	enableGoToClient = map[string]struct{}{
		"ios":     emptyStruct,
		"android": emptyStruct,
	}
)

// goto参数类型
type GotoParamType string

const (
	GotoParamType_MaterialType     GotoParamType = "material_type"     // 素材类型
	GotoParamType_MaterialPosition GotoParamType = "material_position" // 素材位
	GotoParamType_GotoParameter    GotoParamType = "goto_parameter"    // goto参数
	GotoParamType_MaterialCategory GotoParamType = "material_category" // 素材分类
	GotoParamType_Material         GotoParamType = "material"          // 素材
	GotoParamType_MaterialChild    GotoParamType = "material_child"    // 素材子级
)

func getAllMaterialGotoParamTypes() []GotoParamType {
	return []GotoParamType{
		GotoParamType_MaterialType,
		GotoParamType_MaterialPosition,
		GotoParamType_GotoParameter,
		GotoParamType_MaterialCategory,
		GotoParamType_Material,
		GotoParamType_MaterialChild,
	}
}

type PlatformType string

const (
	All         PlatformType = ""
	AndroidType PlatformType = "android"
	IOSType     PlatformType = "ios"
)

type GoToParameterValue struct {
	Label    string        `json:"label" bson:"label"`
	Value    string        `json:"value" bson:"value"`
	Type     GotoParamType `json:"type" bson:"type"`
	FieldDef string        `json:"fieldDef" bson:"fieldDef"`
	Platform PlatformType  `json:"platform" bson:"platform"`
}

type GoToUrl struct {
	Client string `json:"client" bson:"client"`
	Url    string `json:"url" bson:"url"`
}

type GoToHTML5Value struct {
	ID   String `json:"id" bson:"id"`
	Name string `json:"name" bson:"name"`
}

type Goto struct {
	Type                GotoType               `json:"type" bson:"type"`
	Parameters          []*GoToParameterValue  `json:"parameters" bson:"parameters"`
	Value               map[string]interface{} `json:"value" bson:"value"` // 兼容前端简化传参
	Urls                []*GoToUrl             `json:"urls" bson:"urls"`
	HTML5               *GoToHTML5Value        `json:"html5" bson:"html5"`
	PlatformSensitivity bool                   `json:"platformSensitivity" bson:"platformSensitivity"`
}

type PlatformGoto struct {
	Platform PlatformType
	Goto     ConciseGoto
}

func (pg PlatformGoto) MarshalJSON() ([]byte, error) {
	ret := fmt.Sprintf(`"%s"`, pg.Goto.IOS)
	if pg.Platform == AndroidType {
		ret = fmt.Sprintf(`"%s"`, pg.Goto.Android)
	}

	return []byte(ret), nil
}

type ConciseGoto struct {
	IOS     string `json:"ios"`
	Android string `json:"android"`
}

func (g *Goto) Concise() *ConciseGoto {
	res := new(ConciseGoto)
	for _, item := range g.Urls {
		switch strings.ToLower(item.Client) {
		case "ios":
			res.IOS = item.Url
		case "android":
			res.Android = item.Url
		}
	}
	return res
}
func (g *Goto) GetMaterialCategoryIDs() map[string][]string {
	res := map[string][]string{}
	for _, v := range g.Parameters {
		if v.Type != GotoParamType_MaterialCategory {
			continue
		}
		if _, ok := res[v.FieldDef]; !ok {
			res[v.FieldDef] = []string{}
		}
		res[v.FieldDef] = append(res[v.FieldDef], v.Value)
	}
	return res
}

func (g *Goto) GetMaterialIDs() map[string][]string {
	res := map[string][]string{}
	for _, v := range g.Parameters {
		if v.Type != GotoParamType_Material && v.Type != GotoParamType_MaterialChild {
			continue
		}
		if _, ok := res[v.FieldDef]; !ok {
			res[v.FieldDef] = []string{}
		}
		res[v.FieldDef] = append(res[v.FieldDef], v.Value)
	}
	return res
}
func (g *Goto) GetGotoIDs() []string {
	res := []string{}
	for _, v := range g.Parameters {
		if v.Type != GotoParamType_GotoParameter {
			continue
		}
		res = append(res, v.Value)

	}

	return res
}

// ConiseCompatibleH5 简化下发的GOTO数据并兼容goto html5.
func (g *Goto) ConiseCompatibleH5(
	opt *parseOptions,
) (*ConciseGoto, error) {
	res := new(ConciseGoto)
	if g.Type == GotoHTML5 {
		splicer := opt.splicer.Splice
		if splicer != nil && g.HTML5 != nil {
			res.Android, res.IOS = splicer(string(g.HTML5.ID))
		}

		return res, nil
	}

	linkSplicer := func(platformSensitivity bool, gotoParam *GoToParameterValue, tmpLink *TempParamLink) {
		if platformSensitivity {
			if strings.ToLower(string(gotoParam.Platform)) == string(AndroidType) && tmpLink.Android != "" {
				res.Android += tmpLink.Android
			}
			if strings.ToLower(string(gotoParam.Platform)) == string(IOSType) && tmpLink.IOS != "" {
				res.IOS += tmpLink.IOS
			}
		} else {
			if tmpLink.Android != "" {
				res.Android += tmpLink.Android
			}
			if tmpLink.IOS != "" {
				res.IOS += tmpLink.IOS
			}
		}
	}

	if g.Type == GotoMaterial {
		if opt.ctx == nil {
			return nil, ierr.InvalidArgument("无环境信息", "无环境信息")
		}
		if opt.getGoto != nil {
			for _, v := range g.Parameters {
				switch v.Type {
				case GotoParamType_GotoParameter:
					if v.Value == "" {
						return res, nil
					}

					gp, err := opt.getGoto(opt.ctx, v.Value)
					if err != nil {
						return nil, err
					}

					if gp.AndroidPrefix != "" && !strings.Contains(gp.AndroidPrefix, "?") {
						gp.AndroidPrefix = gp.AndroidPrefix + "?"
					} else if gp.AndroidPrefix != "" && !strings.HasSuffix(gp.AndroidPrefix, "&") && !strings.HasSuffix(gp.AndroidPrefix, "?") {
						gp.AndroidPrefix = gp.AndroidPrefix + "&"
					}

					if gp.IOSPrefix != "" && !strings.Contains(gp.IOSPrefix, "?") {
						gp.IOSPrefix = gp.IOSPrefix + "?"
					} else if gp.IOSPrefix != "" && !strings.HasSuffix(gp.IOSPrefix, "&") && !strings.HasSuffix(gp.IOSPrefix, "?") {
						gp.IOSPrefix = gp.IOSPrefix + "&"
					}

					if !g.PlatformSensitivity {
						res.Android = gp.AndroidPrefix
						res.IOS = gp.IOSPrefix
					} else {
						if strings.ToLower(string(v.Platform)) == string(AndroidType) {
							res.Android = gp.AndroidPrefix
						}

						if strings.ToLower(string(v.Platform)) == string(IOSType) {
							res.IOS = gp.IOSPrefix
						}
					}
				case GotoParamType_MaterialCategory:
					if opt.getGotoMaterialCategoryLink == nil {
						return nil, ierr.InvalidArgument("跳转goto获取失败", "跳转goto获取失败")
					}

					if v.FieldDef == "" || v.Value == "" {
						continue
					}

					tmpLink, err := opt.getGotoMaterialCategoryLink(opt.ctx, v.Value, v.FieldDef)
					if err != nil {
						return nil, err
					}

					linkSplicer(g.PlatformSensitivity, v, tmpLink)
				case GotoParamType_Material,
					GotoParamType_MaterialChild:
					if opt.getMaterialLink == nil {
						return nil, ierr.InvalidArgument("缺少素材goto参数获取函数", "缺少素材goto参数获取函数")
					}

					if v.FieldDef == "" || v.Value == "" {
						continue
					}

					tmpLink, err := opt.getMaterialLink(opt.ctx, v.Value, v.FieldDef)
					if err != nil {
						return nil, err
					}

					linkSplicer(g.PlatformSensitivity, v, tmpLink)
				}
			}
			res.Android = strings.TrimSuffix(res.Android, "&")
			res.IOS = strings.TrimSuffix(res.IOS, "&")
		} else {
			return nil, ierr.InvalidArgument("跳转goto获取失败", "跳转goto获取失败")
		}
	}

	if g.Type == GotoLink || g.Type == "" {
		for _, item := range g.Urls {
			switch strings.ToLower(item.Client) {
			case "ios":
				res.IOS = item.Url
			case "android":
				res.Android = item.Url
			}
		}
	}

	return res, nil
}

func (g *Goto) Load(val interface{}) error {
	switch v := val.(type) {
	case *Goto:
		*g = *v
		return nil
	case map[string]interface{}:
		return g.loadFromMap(v)
	default:
		return ErrLoadValue
	}
}

func (g *Goto) loadFromMap(v map[string]interface{}) error {
	typ, ok := v["type"]
	if !ok {
		return ErrLoadValue
	}

	typStr, ok := typ.(string)
	if !ok {
		return ErrLoadValue
	}

	g.Type = GotoType(typStr)

	if urls, ok := v["urls"]; ok {
		urlArray := []*GoToUrl{}
		if err := valueConvert(urls, &urlArray); err != nil {
			return ErrLoadValue
		}
		g.Urls = urlArray
	}

	switch g.Type {
	case GotoLink:
		return nil
	case GotoHTML5:
		value, ok := v["html5"]
		if !ok {
			return ErrLoadValue
		}
		h5 := &GoToHTML5Value{}
		if err := valueConvert(value, h5); err != nil {
			return ErrLoadValue
		}
		g.HTML5 = h5

		return nil
	case GotoMaterial:
		if platformSensitivity, ok := v["platformSensitivity"]; ok {
			platformSensitivityBool, ok := platformSensitivity.(bool)
			if !ok {
				return ErrLoadValue
			}

			g.PlatformSensitivity = platformSensitivityBool
		} else {
			g.PlatformSensitivity = false
		}

		parameters, ok := v["parameters"]
		if !ok {
			return nil // 前端传了value，就可以忽略parameters
		}
		mv := []*GoToParameterValue{}
		if err := valueConvert(parameters, &mv); err != nil {
			return ErrLoadValue
		}
		g.Parameters = mv
		return nil
	default:
		// 存在goto未初始化任何值的情况，默认放过不返回错误
		return nil
	}
}

func (g *Goto) ValidateV2(cfg *api.FieldsDefinition_Configs, fd *api.Field) *ValidateError {
	if g.Type != GotoMaterial {
		return g.Validate(fd)
	}

	err := g.Validate(fd)
	if err != nil {
		return err
	}

	// 非必填，并且没有任何选择，直接跳过
	if !fd.Required {
		if len(g.Parameters) == 0 {
			return nil
		}
	}
	fulfilled := make(map[GotoParamType]struct{})
	for _, p := range g.Parameters {
		if p.Value == "" {
			continue
		}
		fulfilled[p.Type] = struct{}{}
	}
	if fd.Required && len(g.Parameters) == 0 {
		return &ValidateError{fd, "Goto为必填项，参数不能为空"}
	}

	for _, tp := range getAllMaterialGotoParamTypes() {
		if _, ok := fulfilled[tp]; ok {
			continue
		}
		switch tp {
		case GotoParamType_MaterialCategory:
			// 目前判断不了这个字段的值，先不管，直接用下一级的值 GotoParamType_Material
			// 如果 GotoParamType_Material有值则表示上一级肯定选择过了
		case GotoParamType_MaterialChild:
			if cfg.ChildRefCode != "" && len(fulfilled) > 0 {
				return &ValidateError{fd, "Goto参数配置不全，请重新选择"}
			}
		}
	}

	_, isMaterialSelected := fulfilled[GotoParamType_Material]
	_, isMaterialCategorySelected := fulfilled[GotoParamType_MaterialCategory]
	ok := isMaterialSelected || isMaterialCategorySelected
	if !ok && len(fulfilled) > 0 {
		return &ValidateError{fd, "Goto参数配置不全，请重新选择"}
	}
	return nil
}

func (g *Goto) Validate(fd *api.Field) *ValidateError {
	if !fd.Required {
		return nil
	}

	if g.Type != GotoLink && g.Type != GotoMaterial && g.Type != GotoHTML5 {
		return &ValidateError{fd, "Goto类型有误"}
	}

	if g.Type == GotoLink {
		if len(g.Urls) == 0 {
			return &ValidateError{fd, "Goto链接不能为空"}
		}

		for _, item := range g.Urls {
			client := strings.ToLower(item.Client)
			if _, ok := enableGoToClient[client]; !ok {
				return &ValidateError{fd, "Goto链接的Client不在指定范围内"}
			}
		}
	}

	if g.Type == GotoMaterial && len(g.Parameters) == 0 && len(g.Value) == 0 {
		return &ValidateError{fd, "Goto类型为素材时，Goto参数不能为空"}
	}

	if g.Type == GotoHTML5 && (g.HTML5 == nil || g.HTML5.ID == "") {
		return &ValidateError{fd, "Goto类型为html5时，html5 id 不能为空"}
	}

	return nil
}

// FieldsDefault load fields default value
type FieldsDefault map[string]any

func (fc *FieldsDefault) Unmarshal(d []byte) error {
	return json.Unmarshal(d, fc)
}

func (fc FieldsDefault) Marshal() ([]byte, error) {
	return json.Marshal(fc)
}

// FieldsCollection trans data structure
type FieldsCollection struct {
	Base      map[string]interface{}   `json:"base" bson:"base"`
	Localized []map[string]interface{} `json:"localized" bson:"localized"`
}

func (fc *FieldsCollection) GetTag() ([]string, error) {
	if t, ok := fc.Base["tag"]; ok {
		return asserToStringList(t)
	}
	return nil, ErrLoadValue
}

func (fc *FieldsCollection) Unmarshal(d []byte) error {
	return json.Unmarshal(d, fc)
}

func (fc FieldsCollection) Marshal() ([]byte, error) {
	return json.Marshal(fc)
}

func (fc FieldsCollection) CheckKeys(fd *api.FieldsDefinition) (missed, needless []string) {
	baseFields := make([]*api.Field, 0, len(fd.Fields))
	localizedFields := make([]*api.Field, 0, len(fd.Fields))
	for _, f := range fd.Fields {
		if f.IsLocalized {
			localizedFields = append(localizedFields, f)
		} else {
			baseFields = append(baseFields, f)
		}
	}

	missedMap, needlessMap := make(map[string]struct{}), make(map[string]struct{})

	check := func(fields []*api.Field, data map[string]interface{}) {
		const (
			base = 1 << iota
			input
		)
		keyCount := make(map[string]int, len(fields))
		for _, f := range fields {
			keyCount[f.Code] |= base
		}
		for key := range data {
			keyCount[key] |= input
		}

		for k, c := range keyCount {
			if c&base == 0 {
				needlessMap[k] = struct{}{}
			}
			if c&input == 0 {
				missedMap[k] = struct{}{}
			}
		}
	}

	check(baseFields, fc.Base)
	for _, lc := range fc.Localized {
		check(localizedFields, lc)
	}

	missed = make([]string, 0, len(missedMap))
	needless = make([]string, 0, len(needlessMap))

	for k := range missedMap {
		missed = append(missed, k)
	}
	for k := range needlessMap {
		needless = append(needless, k)
	}
	return
}

// MatchLanguageLocallized will perform localization filtering according to the language Matcher,
// and will remove unmatched items in the FieldsCollection.Localized field.
// if can't exec match process or match failed the will do noting.
func (fc *FieldsCollection) MatchLanguageLocallized(m language.Matcher) {
	if len(fc.Localized) == 0 {
		return
	}

	clientLocaleLoader := SystemFieldLoader[api.SystemFieldType_ClientLocale]
	items := make(localeItems, 0, len(fc.Localized))
	for idx, v := range fc.Localized {
		clientLocal, ok := v[codeClientLocale]
		if !ok {
			continue
		}

		loader, err := clientLocaleLoader(clientLocal)
		if err != nil {
			continue
		}

		clientValue, ok := loader.(*ClientLocale)
		if !ok {
			continue
		}

		var priority uint64
		if vp, ok := v[codePriority]; ok {
			rv, err := SystemFieldLoader[api.SystemFieldType_Priority](vp)
			if err == nil {
				if v, ok := rv.(Priority); ok {
					priority = uint64(v)
				}
			}
		}

		items = append(items, &localeItem{idx: idx, priority: priority, cl: clientValue})
	}

	if len(items) == 0 {
		return
	}

	if matched := items.match(m); matched != nil {
		fc.Localized = []map[string]interface{}{fc.Localized[matched.idx]}
	}
}

// ValidateLocalizedLanguage 校验本地化字段语言是否设置重复语言
func (fc *FieldsCollection) ValidateLocalizedLanguage() error {
	empty := struct{}{}
	countDefault := 0
	languages := make(map[string]struct{}, 0)
	for i := range fc.Localized {
		tmp := fc.Localized[i]
		v, ok := tmp[codeClientLocale]
		if !ok {
			continue
		}
		if cl, ok := v.(*ClientLocale); ok {
			if cl.Typ == ClientLocaleDefault {
				countDefault++
				if countDefault > 1 {
					return ierr.InvalidArgument("默认类型本地化最多只能有一条", "默认类型本地化最多只能有一条")
				}

				continue
			}

			if cl.Typ == ClientLocaleLanguage {
				for _, v := range cl.Selected {
					if _, ok := languages[v]; ok {
						msg := fmt.Sprintf("本地化语言 %s 存在重复设置", v)
						return ierr.InvalidArgument(msg, msg)
					}

					languages[v] = empty
				}
			}
		}
	}

	return nil
}

// splitLocalItemByType 将默认本地化类型和其他类型进行分开
func (fc *FieldsCollection) splitLocalItemByType() (def, other []map[string]interface{}) {
	if len(fc.Localized) == 0 {
		return
	}

	for i := range fc.Localized {
		tmp := fc.Localized[i]
		v, ok := tmp[codeClientLocale]
		if !ok {
			continue
		}

		if cl, ok := v.(*ClientLocale); ok {
			if cl.Typ == ClientLocaleDefault {
				def = append(def, tmp)
			} else {
				other = append(other, tmp)
			}
		}
	}

	return
}

// ResetLocalizedPrioritySort 根据本地化字段的顺序重置优先级
func (fc *FieldsCollection) ResetLocalizedPrioritySort() {
	def, other := fc.splitLocalItemByType()
	lDef, lOther := len(def), len(other)
	reseted := make([]map[string]interface{}, 0, lDef+lOther)
	resetFunc := func(item []map[string]interface{}, offsit int) {
		for i := range item {
			v, ok := item[i][codePriority]
			if !ok {
				continue
			}

			if _, ok := v.(Priority); ok {
				item[i][codePriority] = Priority(i + offsit)
			}

			reseted = append(reseted, item[i])
		}
	}

	resetFunc(def, 1)
	resetFunc(other, 1+lDef)

	fc.Localized = reseted
}

// splitLocalItemByType 将默认本地化类型和其他类型进行分开
// 数据库获取值为map[string]interface{}
func (fc *FieldsCollection) splitLocalDBItemByType() (def, other []map[string]interface{}) {
	if len(fc.Localized) == 0 {
		return
	}

	for i := range fc.Localized {
		tmp := fc.Localized[i]
		v, ok := tmp[codeClientLocale]
		if !ok {
			continue
		}

		b, err := json.Marshal(v)
		if err != nil {
			other = append(other, tmp)

			continue
		}

		cl := new(ClientLocale)
		if err := json.Unmarshal(b, cl); err != nil {
			other = append(other, tmp)

			continue
		}

		if cl.Typ == ClientLocaleDefault {
			def = append(def, tmp)
		} else {
			other = append(other, tmp)
		}
	}

	return
}

// SortLocalizedItemByPriority 根据优先级顺序对本地化字段排序并返回
func (fc *FieldsCollection) SortLocalizedItemByPriority() {
	if len(fc.Localized) <= 1 {
		return
	}

	def, other := fc.splitLocalDBItemByType()
	sorted := make([]map[string]interface{}, 0, len(def)+len(other))

	getPriority := func(local map[string]interface{}) int64 {
		v, ok := local[codePriority]
		if !ok {
			return 65536
		}

		if p, ok := v.(int64); ok {
			return p
		}

		return 65536
	}

	sortFunc := func(localized []map[string]interface{}) func(i, j int) bool {
		return func(i, j int) bool {
			// 此处按理必须要有priority字段 否则排序不正确
			la := getPriority(localized[i])
			lb := getPriority(localized[j])

			return la < lb
		}
	}

	sort.Slice(def, sortFunc(def))
	sorted = append(sorted, def...)

	sort.Slice(other, sortFunc(other))
	sorted = append(sorted, other...)

	fc.Localized = sorted
}

// FieldWithValueCollection 响应给后台接口的数据结构
type FieldWithValueCollection struct {
	Base      []*FieldWithValue   `json:"base"`
	Localized [][]*FieldWithValue `json:"localized"`
}

func (f *FieldWithValueCollection) GetTagAttr() *FieldWithValue {
	var tagField *FieldWithValue
	for _, v := range f.Base {
		if strings.ToLower(v.Code) == "tag" {
			tagField = v
		}
	}
	return tagField
}

func asserToStringList(v any) ([]string, error) {
	switch t := v.(type) {
	case []string:
		return t, nil
	case []interface{}:
		tag := make([]string, 0, len(t))
		for _, vv := range t {
			if str, ok := vv.(string); ok {
				tag = append(tag, str)
			} else {
				return nil, ErrLoadValue
			}
		}
		return tag, nil
	case Tag:
		tag := make([]string, 0, len(t))
		for _, v := range t {
			tag = append(tag, v)
		}
		return tag, nil
	default:
		return nil, ErrLoadValue
	}
}

func (f *FieldWithValueCollection) GetTagWithValue() ([]string, error) {
	ta := f.GetTagAttr()
	if ta != nil {
		return asserToStringList(ta.Value)
	}
	return nil, ErrLoadValue
}

func (f *FieldWithValueCollection) SetTag(ts []string) {
	if ta := f.GetTagAttr(); ta != nil {
		ta.Value = ts
	}
}

type fieldBuildOptions struct {
	platform string
}

type buildOptions func(*fieldBuildOptions)

func WithFieldBuildPlatform(platform string) buildOptions {
	return func(bo *fieldBuildOptions) {
		bo.platform = platform
	}
}

func BuildFieldWithValueCollectionByPayload(fd *api.FieldsDefinition, p []byte, opts ...buildOptions) (*FieldWithValueCollection, error) {
	fc := new(FieldsCollection)
	if err := fc.Unmarshal(p); err != nil {
		return nil, err
	}

	return BuildFieldWithValueCollection(fd, fc, opts...), nil
}

func BuildFieldWithValueCollection(fd *api.FieldsDefinition, fc *FieldsCollection, opts ...buildOptions) *FieldWithValueCollection {
	opt := new(fieldBuildOptions)
	for _, v := range opts {
		v(opt)
	}

	r := &FieldWithValueCollection{Localized: make([][]*FieldWithValue, len(fc.Localized))}
	for _, f := range fd.Fields {

		if opt.platform != "" &&
			f.Platform != api.PlatformType_AllPlatform &&
			!strings.EqualFold(api.PlatformType_name[int32(f.Platform)], opt.platform) {
			continue
		}

		if f.IsLocalized {
			for i, lc := range fc.Localized {
				r.Localized[i] = append(r.Localized[i], NewFieldWithValue(f, lc[f.Code]))
			}
		} else {
			r.Base = append(r.Base, NewFieldWithValue(f, fc.Base[f.Code]))
		}
	}

	return r
}

func BuildMatchLanguageFieldWithValueCollectionByPayload(
	fd *api.FieldsDefinition, p []byte, m language.Matcher,
	opts ...buildOptions,
) (*FieldWithValueCollection, error) {
	fc := new(FieldsCollection)
	if err := fc.Unmarshal(p); err != nil {
		return nil, err
	}

	fc.MatchLanguageLocallized(m)

	return BuildFieldWithValueCollection(fd, fc, opts...), nil
}

type FieldWithValue struct {
	Value               interface{}             `json:"value"`
	Config              fieldConfig             `json:"config"`
	Code                string                  `json:"code"`
	Name                string                  `json:"name"`
	SystemFieldType     api.SystemFieldType     `json:"systemFieldType"`
	CustomizedFieldType api.CustomizedFieldType `json:"customizedFieldType"`
	Required            bool                    `json:"required"`
	IsSystematized      bool                    `json:"isSystematized"`
	IsLocalized         bool                    `json:"isLocalized"`
}

func (fv *FieldWithValue) SetHTML5URL(host, scope, env string) {
	if fv.CustomizedFieldType != api.CustomizedFieldType_Goto {
		return
	}

	b, err := json.Marshal(fv.Value)
	if err != nil {
		return
	}

	tmp := make(map[string]interface{}, 0)
	if err := json.Unmarshal(b, &tmp); err != nil {
		return
	}

	v, ok := tmp["type"]
	if !ok {
		return
	}

	t, ok := v.(string)
	if !ok {
		return
	}

	if t != string(GotoHTML5) {
		return
	}

	v, ok = tmp["html5"]
	if !ok {
		return
	}

	h5 := &GoToHTML5Value{}
	if err := valueConvert(v, h5); err != nil {
		return
	}

	repH5 := &struct {
		*GoToHTML5Value
		URL string `json:"url"`
	}{
		GoToHTML5Value: h5,
	}

	tpl := `%s?id=%s&scope=%s&env=%s&nav_bar=2`
	repH5.URL = fmt.Sprintf(tpl, host, h5.ID, strings.ToLower(scope), strings.ToLower(env))
	tmp["html5"] = repH5

	fv.Value = tmp
}

func NewFieldWithValue(f *api.Field, value ...interface{}) *FieldWithValue {
	if len(value) > 1 {
		panic("pkg.NewFieldWithValue: only one value item supported")
	}

	res := &FieldWithValue{
		Code:                f.Code,
		Name:                f.Name,
		Required:            f.Required,
		IsSystematized:      f.IsSystematized,
		IsLocalized:         f.IsLocalized,
		SystemFieldType:     f.SysFieldType,
		CustomizedFieldType: f.CustomizedFieldType,
	}

	if f.Data != nil {
		var cfg proto.Message
		switch val := f.Data.(type) {
		case *api.Field_Text:
			cfg = val.Text
		case *api.Field_NumberRange:
			cfg = val.NumberRange
		case *api.Field_Datetime:
			cfg = val.Datetime
		case *api.Field_Enumeration:
			cfg = val.Enumeration
		case *api.Field_File:
			cfg = val.File
		case *api.Field_Image:
			cfg = val.Image
		case *api.Field_MaterialReference:
			cfg = val.MaterialReference
		case *api.Field_Video:
			cfg = val.Video
		case *api.Field_Goto:
			cfg = val.Goto
		case *api.Field_Number:
			cfg = val.Number
		case *api.Field_Color:
			cfg = val.Color
		}
		res.Config.Data = cfg
	}

	if len(value) == 1 {
		var vLoader ValueLoader
		if f.IsSystematized {
			vLoader = GetValueLoader(f.SysFieldType)
		} else {
			vLoader = GetValueLoader(f.CustomizedFieldType)
		}

		var err error
		res.Value, err = vLoader(value[0])
		if err != nil {
			panic(fmt.Sprintf("pkg.NewFieldWithValue: load value error, code=%s, err=%v, value=%+v", f.Code, err, res.Value))
		}
	}

	return res
}

func DefaultValueCheck(f *api.Field, value interface{}) any {
	var vLoader ValueLoader
	if f.IsSystematized {
		vLoader = GetValueLoader(f.SysFieldType)
	} else {
		vLoader = GetValueLoader(f.CustomizedFieldType)
	}
	if vLoader == nil {
		return value
	}

	var err error
	value, err = vLoader(value)
	if err != nil {
		panic(fmt.Sprintf("pkg.DefaultValueCheck: load value error, err=%v, value=%+v", err, value))
	}
	return value
}

type fieldConfig struct {
	Data proto.Message
}

var fieldConfigMarshalOpt = protojson.MarshalOptions{
	UseEnumNumbers:  true,
	EmitUnpopulated: true,
}

func (f fieldConfig) MarshalJSON() ([]byte, error) {
	return fieldConfigMarshalOpt.Marshal(f.Data)
}

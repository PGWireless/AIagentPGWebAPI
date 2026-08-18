package fieldvalue2

import (
	"encoding/json"
	"fmt"
	"net/url"
	"path/filepath"
	"sort"
	"strings"

	"github.com/pinguo-icc/go-base/v2/ierr"
	"golang.org/x/text/language"

	"github.com/pinguo-icc/field-definitions/api"
	"github.com/pinguo-icc/field-definitions/pkg"
	"github.com/pinguo-icc/field-definitions/pkg/fdcache"
)

const (
	IAPCustom = "custom"
	IAPGoogle = "google"
	IAPApple  = "apple"
	IAPHuawei = "huawei"
	IAPMI     = "xiaomi"
)

var ValidateIAPType = map[string]struct{}{
	IAPCustom: struct{}{},
	IAPGoogle: struct{}{},
	IAPApple:  struct{}{},
	IAPHuawei: struct{}{},
	IAPMI:     struct{}{},
}

// FieldValueGetter 字段值获取器
type FieldValueGetter interface {
	GetBase() map[string]*FieldValue
	GetLocalize() []map[string]*FieldValue
	GetRawLocalize() []*Localize
}
type defaultFieldValueGetter struct {
	base        map[string]*FieldValue
	localize    []map[string]*FieldValue
	rawLocalize []*Localize
}

func (f *defaultFieldValueGetter) GetBase() map[string]*FieldValue {
	return f.base
}
func (f *defaultFieldValueGetter) GetLocalize() []map[string]*FieldValue {
	return f.localize
}

func (f *defaultFieldValueGetter) GetRawLocalize() []*Localize {
	return f.rawLocalize
}

func BoolFieldValue(v bool) *FieldValue {
	return &FieldValue{Kind: &FieldValue_Bool{Bool: v}}
}
func TextFieldValue(v string) *FieldValue {
	return &FieldValue{Kind: &FieldValue_Text{Text: v}}
}
func NumIntFieldValue(v int64) *FieldValue {
	return &FieldValue{Kind: &FieldValue_NumberInt{NumberInt: v}}
}
func NumFloatFieldValue(v float64) *FieldValue {
	return &FieldValue{Kind: &FieldValue_NumberFloat{NumberFloat: v}}
}

func NewMFieldValue(v map[string]*FieldValue) *FieldValue {
	return &FieldValue{Kind: &FieldValue_MFieldValue{MFieldValue: &MFieldValue{V: v}}}
}

// GetLocalize 获取本地化字段值
func (l *Localize) GetLocalize() map[string]*FieldValue {
	res := make(map[string]*FieldValue, len(l.Custom)+2)
	if l.Custom != nil {
		for k, v := range l.Custom {
			res[k] = v
		}
	}
	priority := int64(l.Priority)
	res[pkg.Code_Priority] = GetNumberInt(priority)
	res[pkg.Code_ClientLocale] = &FieldValue{Kind: &FieldValue_ClientLocale{ClientLocale: l.ClientLocale}}

	return res
}

type LocalizeConfidence struct {
	c language.Confidence
	*Localize
}

type LocalizeConfidences []*LocalizeConfidence

func (a LocalizeConfidences) Len() int      { return len(a) }
func (a LocalizeConfidences) Swap(i, j int) { a[i], a[j] = a[j], a[i] }
func (a LocalizeConfidences) Less(i, j int) bool {
	if a[i].c < a[j].c {
		return true
	}

	return a[i].Priority < a[j].Priority
}

const (
	ClientLocaleCountry  = "country"
	ClientLocaleLanguage = "language"
	ClientLocaleDefault  = "default"
)

func (a LocalizeConfidences) match(m language.Matcher, country string, rMin bool) *Localize {
	matched := make(LocalizeConfidences, 0, 4)
	var defaultLocaleItem *LocalizeConfidence
	var minPriorityItem *LocalizeConfidence
	for _, v := range a {
		switch v.ClientLocale.Typ {
		case ClientLocaleDefault:
			if defaultLocaleItem == nil || defaultLocaleItem.Priority < v.Priority {
				defaultLocaleItem = v
			}
		case ClientLocaleLanguage:
			if minPriorityItem == nil || minPriorityItem.Priority > v.Priority {
				minPriorityItem = v
			}
			// 	tags := make([]language.Tag, 0, len(v.ClientLocale.Selected))
			for _, l := range v.ClientLocale.Selected {
				tag, _ := fdcache.FindOrSet[language.Tag]("lang_tag_"+l, 0, func() (language.Tag, error) {
					return language.Make(l), nil
				})
				_, _, c := m.Match(tag)
				if c >= language.High {
					v.c = c
					matched = append(matched, v)
					break
				}
			}

		case ClientLocaleCountry:
			if minPriorityItem == nil || minPriorityItem.Priority > v.Priority {
				minPriorityItem = v
			}
			for _, c := range v.ClientLocale.Selected {
				if strings.EqualFold(c, country) {
					matched = append(matched, v)
				}
			}
		}
	}

	switch {
	case len(matched) == 1:
		return matched[0].Localize
	case len(matched) > 1:
		sort.Sort(matched)
		return matched[len(matched)-1].Localize
	case defaultLocaleItem != nil:
		return defaultLocaleItem.Localize
	default:
		if rMin {
			return minPriorityItem.Localize
		}

		return nil
	}
}

func (a LocalizeConfidences) matchEq(m language.Matcher) *Localize {
	matched := make(LocalizeConfidences, 0, 4)
	var defaultLocaleItem *LocalizeConfidence
	var minPriorityItem *LocalizeConfidence
	for _, v := range a {
		switch v.ClientLocale.Typ {
		case ClientLocaleDefault:
			if defaultLocaleItem == nil || defaultLocaleItem.Priority < v.Priority {
				defaultLocaleItem = v
			}
		case ClientLocaleCountry, ClientLocaleLanguage:
			if minPriorityItem == nil || minPriorityItem.Priority > v.Priority {
				minPriorityItem = v
			}
			// tags := make([]language.Tag, 0, len(v.ClientLocale.Selected))
			for _, l := range v.ClientLocale.Selected {
				// tags = append(tags, language.Make(l))
				_, _, c := m.Match(language.Make(l))
				if c >= language.High {
					v.c = c
					matched = append(matched, v)
					break
				}
			}

		}
	}

	switch {
	case len(matched) == 1:
		return matched[0].Localize
	case len(matched) > 1:
		sort.Sort(matched)
		return matched[len(matched)-1].Localize
	case defaultLocaleItem != nil:
		return defaultLocaleItem.Localize
	default:
		return minPriorityItem.Localize
	}
}

// MatchLocale 匹配本地化
// 根据language和country在本地化进行匹配
// if 有匹配的本地化
//
//	return 优先级最高的本地化
//
// else 没有匹配的本地化
//
//			if 存在默认本地化
//				return 默认本地化中优先级最低的本地化内容
//			else
//	        if rMin
//				  return 所有本地化中优先级最低的本地化内容
//	        else
//	           return nil
func matchLocale(ls []*Localize, language, country string, rMin bool) (*Localize, error) {
	if len(ls) == 0 {
		return nil, ierr.InvalidArgument("本地化数据为空")
	}

	matcher, err := pkg.NewLanguageMatcher(language, "")
	if err != nil {
		return nil, err
	}

	var lcs LocalizeConfidences
	for _, v := range ls {
		lcs = append(lcs, &LocalizeConfidence{Localize: v})
	}

	return lcs.match(matcher, country, rMin), nil
}

func MatchLocale(ls []*Localize, language, country string) (*Localize, error) {
	return matchLocale(ls, language, country, true)
}

func MatchEqLocale(ls []*Localize, language, country string) (*Localize, error) {
	return matchLocale(ls, language, country, false)
}

func parseMatchLocale(ls []*Localize, language, country string, fd *api.FieldsDefinition,
	matchLocale func(ls []*Localize, language, country string) (*Localize, error)) (*Localize, error) {
	lcfs := map[string]*api.Field{}
	for _, v := range fd.Fields {
		if v.IsLocalized && !v.IsSystematized {
			lcfs[v.Code] = v
		}
	}
	var res *Localize
	if len(ls) == 0 {
		typ := pkg.ClientLocaleDefault
		selected := []string{}
		if language != "" {
			typ = pkg.ClientLocaleLanguage
			selected = []string{language}
		}
		res = &Localize{
			ClientLocale: &ClientLocale{
				Typ:      string(typ),
				Selected: selected,
			},
			Priority: 1,
			Custom:   map[string]*FieldValue{},
		}
	} else {
		lc, err := matchLocale(ls, language, country)
		if err != nil {
			return nil, err
		}
		// 当使用内存素材缓存时，如果不新建会出现并发写问题
		res = &Localize{
			Custom:       map[string]*FieldValue{},
			Priority:     lc.Priority,
			ClientLocale: lc.ClientLocale,
		}
		res.Custom = make(map[string]*FieldValue, len(lc.Custom))
		for k, v := range lc.Custom {
			res.Custom[k] = v
		}
	}

	for code, field := range lcfs {
		if _, ok := res.Custom[code]; ok {
			continue
		}
		dv, err := GetDefaultFieldValue(field)
		if err != nil {
			return nil, err
		}

		if res.Custom == nil {
			res.Custom = map[string]*FieldValue{}
		}

		res.Custom[code] = dv
	}

	return res, nil
}

func ParseMatchLocale(ls []*Localize, language, country string, fd *api.FieldsDefinition) (*Localize, error) {
	return parseMatchLocale(ls, language, country, fd, MatchLocale)
}

func ParseMatchEqLocale(ls []*Localize, language, country string, fd *api.FieldsDefinition) (*Localize, error) {
	return parseMatchLocale(ls, language, country, fd, MatchEqLocale)
}

type ReferenceValue struct {
	Base     map[string]*Reference
	Localize []map[string]*Reference
}

// GetReference 获取引用数据
func GetReferenceValue(fv FieldValueGetter, fd *api.FieldsDefinition) *ReferenceValue {
	lf := []string{}
	bf := []string{}

	for _, field := range fd.Fields {
		if !field.IsSystematized && field.CustomizedFieldType == api.CustomizedFieldType_MaterialReference {
			if field.IsLocalized {
				lf = append(lf, field.Code)
			} else {
				bf = append(bf, field.Code)
			}
		}
	}

	res := &ReferenceValue{
		Base:     map[string]*Reference{},
		Localize: []map[string]*Reference{},
	}
	if len(lf) > 0 {
		for _, l := range fv.GetLocalize() {
			rs := map[string]*Reference{}
			for _, f := range lf {
				rs[f] = l[f].GetReference()
			}
			res.Localize = append(res.Localize, rs)
		}
	}
	if len(bf) > 0 {
		for _, f := range bf {
			values := fv.GetBase()[f].GetReference()
			res.Base[f] = values
		}
	}

	return res
}

func fieldValueMatchedLocale(fv FieldValueGetter, fd *api.FieldsDefinition, language, country string) (FieldValueGetter, error) {
	fdg := &defaultFieldValueGetter{
		base:        fv.GetBase(),
		localize:    []map[string]*FieldValue{},
		rawLocalize: []*Localize{},
	}

	if len(fv.GetRawLocalize()) > 0 {
		l, err := MatchLocale(fv.GetRawLocalize(), language, country)
		if err != nil {
			return nil, err
		}

		fdg.rawLocalize = []*Localize{l}
		fdg.localize = append(fdg.localize, l.GetLocalize())
	}
	return fdg, nil
}

// GetReference 获取引用数据
func GetReferenceMatchedLocale(fv FieldValueGetter, fd *api.FieldsDefinition, language, country string) (*ReferenceValue, error) {
	fdg, err := fieldValueMatchedLocale(fv, fd, language, country)
	if err != nil {
		return nil, err
	}

	return GetReferenceValue(fdg, fd), nil
}

type FieldPackValue struct {
	Image map[string]*Image
	Video map[string]*Video
	File  map[string]*File
}
type PackValue struct {
	Base     *FieldPackValue
	Localize []*FieldPackValue
}

// GetPackValue 获取打包数据
func GetPackValue(fv FieldValueGetter, fd *api.FieldsDefinition) (*PackValue, error) {
	lf := []*api.Field{}
	bf := []*api.Field{}
	pcm := map[string]struct{}{}
	for _, v := range fd.Config.PackageCodes {
		pcm[v] = struct{}{}
	}
	for _, field := range fd.Fields {
		if !field.IsSystematized {
			if _, ok := pcm[field.Code]; ok {
				if field.IsLocalized {
					lf = append(lf, field)
				} else {
					bf = append(bf, field)
				}
			}
		}
	}
	packValue := func(packfields []*api.Field, vals map[string]*FieldValue) (*FieldPackValue, error) {
		fpv := &FieldPackValue{
			Image: map[string]*Image{},
			Video: map[string]*Video{},
			File:  map[string]*File{},
		}
		for _, f := range packfields {
			switch f.CustomizedFieldType {
			case api.CustomizedFieldType_File:
				{
					fpv.File[f.Code] = vals[f.Code].GetFile()
				}
			case api.CustomizedFieldType_Image:
				{
					fpv.Image[f.Code] = vals[f.Code].GetImage()
				}
			case api.CustomizedFieldType_Video:
				{
					fpv.Video[f.Code] = vals[f.Code].GetVideo()
				}
			default:
				return nil, InvalidFieldValue(f.Code, fmt.Sprintf("类型=%s 不支持打包", f.CustomizedFieldType.String()))
			}
		}

		return fpv, nil
	}

	res := &PackValue{
		Base:     &FieldPackValue{},
		Localize: []*FieldPackValue{},
	}
	if len(lf) > 0 {
		for _, l := range fv.GetLocalize() {
			pv, err := packValue(lf, l)
			if err != nil {
				return nil, err
			}
			res.Localize = append(res.Localize, pv)
		}
	}
	if len(bf) > 0 {
		pv, err := packValue(bf, fv.GetBase())
		if err != nil {
			return nil, err
		}
		res.Base = pv
	}

	return res, nil
}

// GetPackValueLanguageMatch 获取本地化匹配的
func GetPackValueLanguageMatch(fv FieldValueGetter, fd *api.FieldsDefinition, language, country string) (*PackValue, error) {
	fdg, err := fieldValueMatchedLocale(fv, fd, language, country)
	if err != nil {
		return nil, err
	}

	return GetPackValue(fdg, fd)
}

func BuildFieldValue(field *api.Field, data any) (*FieldValue, error) {
	var (
		validate Validater
	)
	if field.IsSystematized {
		f, ok := systemField[field.GetSysFieldType()]
		if !ok {
			return nil, InvalidFieldValue(field.Code, fmt.Sprintf("未配置系统字段类型=%s", field.GetSysFieldType().String()))
		}
		validate = f.Validater
	} else {
		f, ok := customField[field.GetCustomizedFieldType()]
		if !ok {
			return nil, InvalidFieldValue(field.Code, fmt.Sprintf("未配置自定义字段类型=%s", field.GetSysFieldType().String()))
		}
		validate = f.Validater
	}
	res, err := validate(field, data)
	if err != nil {
		return nil, err
	}

	return res, nil
}

func GetFieldValue(field *api.Field, data *FieldValue) (any, error) {
	var (
		valueGetter ValueGetter
	)
	if field.IsSystematized {
		f, ok := systemField[field.GetSysFieldType()]
		if !ok {
			return nil, InvalidFieldValue(field.Code, fmt.Sprintf("未配置系统字段类型=%s", field.GetSysFieldType().String()))
		}
		valueGetter = f.ValueGetter
	} else {
		f, ok := customField[field.GetCustomizedFieldType()]
		if !ok {
			return nil, InvalidFieldValue(field.Code, fmt.Sprintf("未配置自定义字段类型=%s", field.GetSysFieldType().String()))
		}
		valueGetter = f.ValueGetter
	}
	return valueGetter(field, data)
}

// GetDefaultFieldValue 获取字段默认值
func GetDefaultFieldValue(field *api.Field) (*FieldValue, error) {
	var (
		valueGetter DefaultValueGetter
	)
	if field.IsSystematized {
		f, ok := systemField[field.GetSysFieldType()]
		if !ok {
			return nil, InvalidFieldValue(field.Code, fmt.Sprintf("未配置系统字段类型=%s", field.GetSysFieldType().String()))
		}
		valueGetter = f.DefaultValueGetter
	} else {
		f, ok := customField[field.GetCustomizedFieldType()]
		if !ok {
			return nil, InvalidFieldValue(field.Code, fmt.Sprintf("未配置自定义字段类型=%s", field.GetSysFieldType().String()))
		}
		valueGetter = f.DefaultValueGetter
	}
	return valueGetter(field)
}

// DirectFieldValues 字段表code 对应的 fieldvalue 的直接值.
// 如: 字段表 code 为name fieldvalue 的直接值则为string
type DirectFieldValues struct {
	Base     map[string]any
	Localize []map[string]any
}

func GetDirectFieldValues(fv FieldValueGetter, fd *api.FieldsDefinition) (*DirectFieldValues, error) {
	lf := []*api.Field{}
	bf := []*api.Field{}

	for _, field := range fd.Fields {
		if field.IsLocalized {
			lf = append(lf, field)
		} else {
			bf = append(bf, field)
		}
	}

	res := new(DirectFieldValues)
	if len(lf) > 0 {
		for _, l := range fv.GetLocalize() {
			pv, err := getDirectValues(lf, l)
			if err != nil {
				return nil, err
			}
			res.Localize = append(res.Localize, pv)
		}
	}
	if len(bf) > 0 {
		pv, err := getDirectValues(bf, fv.GetBase())
		if err != nil {
			return nil, err
		}
		res.Base = pv
	}

	return res, nil
}

// GetDirectFieldValuesLanguageMatch 获取本地化匹配的
func GetDirectFieldValuesLanguageMatch(fv FieldValueGetter, fd *api.FieldsDefinition, language, country string) (*DirectFieldValues, error) {
	fdg, err := fieldValueMatchedLocale(fv, fd, language, country)
	if err != nil {
		return nil, err
	}

	return GetDirectFieldValues(fdg, fd)
}

func getDirectValues(fields []*api.Field, vals map[string]*FieldValue) (map[string]any, error) {
	fpv := make(map[string]any, 0)
	for _, f := range fields {
		if f.IsSystematized {
			switch f.SysFieldType {
			case api.SystemFieldType_Name, api.SystemFieldType_Parent, api.SystemFieldType_Summary, api.SystemFieldType_SystemText:
				fpv[f.Code] = vals[f.Code].GetText()
			case api.SystemFieldType_ValidDuration:
				fpv[f.Code] = vals[f.Code].GetPeriod()
			case api.SystemFieldType_Platform:
				fpv[f.Code] = vals[f.Code].GetTextArray()
			case api.SystemFieldType_Vip:
				fpv[f.Code] = vals[f.Code].GetBool()
			case api.SystemFieldType_ClientVersion:
				fpv[f.Code] = vals[f.Code].GetVersion()
			case api.SystemFieldType_ClientLocale:
				fpv[f.Code] = vals[f.Code].GetClientLocale()
			case api.SystemFieldType_Priority:
				fpv[f.Code] = vals[f.Code].GetNumberInt()
			case api.SystemFieldType_Tag:
				fpv[f.Code] = vals[f.Code].GetTextArray()
			case api.SystemFieldType_DataType:
				fpv[f.Code] = vals[f.Code].GetText()
			case api.SystemFieldType_SortRule:
				fpv[f.Code] = vals[f.Code].GetContentSort()
			case api.SystemFieldType_ContentSource:
				fpv[f.Code] = vals[f.Code].GetContentSource()
			case api.SystemFieldType_GradientContentSource:
				fpv[f.Code] = vals[f.Code].GetGradientContentSource()
			case api.SystemFieldType_LimitNum:
				fpv[f.Code] = vals[f.Code].GetNumberInt()
			case api.SystemFieldType_RecommendSystem:
				fpv[f.Code] = vals[f.Code].GetRecommendSystem()
			}
		} else {
			switch f.CustomizedFieldType {
			case api.CustomizedFieldType_Text, api.CustomizedFieldType_Color:
				fpv[f.Code] = vals[f.Code].GetText()
			case api.CustomizedFieldType_NumberRange:
				fpv[f.Code] = vals[f.Code].GetNumberFloatArray()
			case api.CustomizedFieldType_Datetime:
				switch f.GetDatetime().Type {
				case api.CustomizedDatetimeConfig_Point:
					fpv[f.Code] = vals[f.Code].GetNumberInt()
				case api.CustomizedDatetimeConfig_Range:
					fpv[f.Code] = vals[f.Code].GetNumberIntArray()
				}
			case api.CustomizedFieldType_Enumeration:
				if f.GetEnumeration().IsMultiple {
					switch f.GetEnumeration().ValueType {
					case 0:
						fpv[f.Code] = vals[f.Code].GetTextArray()
					case 1:
						fpv[f.Code] = vals[f.Code].GetNumberIntArray()
					case 2:
						fpv[f.Code] = vals[f.Code].GetBoolArray()
					case 3:
						fpv[f.Code] = vals[f.Code].GetNumberFloatArray()
					}
				} else {
					switch f.GetEnumeration().ValueType {
					case 0:
						fpv[f.Code] = vals[f.Code].GetText()
					case 1:
						fpv[f.Code] = vals[f.Code].GetNumberInt()
					case 2:
						fpv[f.Code] = vals[f.Code].GetBool()
					case 3:
						fpv[f.Code] = vals[f.Code].GetNumberFloat()
					}
				}

			case api.CustomizedFieldType_MaterialReference:
				fpv[f.Code] = vals[f.Code].GetReference()
			case api.CustomizedFieldType_Goto:
				fpv[f.Code] = vals[f.Code].GetGotoLink()
			case api.CustomizedFieldType_Number:
				switch f.GetNumber().Type {
				case api.CustomizedNumberConfig_Float:
					fpv[f.Code] = vals[f.Code].GetNumberFloat()
				case api.CustomizedNumberConfig_Int:
					fpv[f.Code] = vals[f.Code].GetNumberInt()
				}
			case api.CustomizedFieldType_File:
				fpv[f.Code] = vals[f.Code].GetFile()
			case api.CustomizedFieldType_Image:
				fpv[f.Code] = vals[f.Code].GetImage()
			case api.CustomizedFieldType_Video:
				fpv[f.Code] = vals[f.Code].GetVideo()
			}
		}
	}

	return fpv, nil
}

func (fv *FieldValue) BoolString() string {
	x, ok := fv.GetKind().(*FieldValue_Bool)
	if !ok {
		return ""
	}
	if x.Bool {
		return "true"
	}

	return "false"
}

func (fv *FieldValue) ClientLocalString() string {
	cl := fv.GetClientLocale()
	if cl == nil {
		return "{}"
	}

	b, _ := json.Marshal(cl)

	return string(b)
}

func (fv *FieldValue) ContentSortString() string {
	sl := fv.GetContentSort()
	if sl == nil {
		return "[]"
	}

	b, _ := json.Marshal(sl)

	return string(b)
}

func (fv *FieldValue) RecommendSystemString() string {
	sl := fv.GetRecommendSystem()
	if sl == nil {
		return ""
	}

	b, _ := json.Marshal(sl)

	return string(b)
}

func (fv *FieldValue) ContentSourceString() string {
	cs := fv.GetContentSource()
	if cs == nil {
		return "{}"
	}

	b, _ := json.Marshal(cs)

	return string(b)
}

func (fv *FieldValue) GradientContentSourceString() string {
	cs := fv.GetGradientContentSource()
	if cs == nil {
		return "{}"
	}

	b, _ := json.Marshal(cs)

	return string(b)
}

func (fv *FieldValue) BoolArrayString() string {
	ba := fv.GetBoolArray()
	if ba == nil {
		return ""
	}

	res := ""
	for _, v := range ba.GetV() {
		res = fmt.Sprintf("%s%t", res, v)
	}

	return res
}

func (fv *FieldValue) TextString() string {
	return fv.GetText()
}

func (fv *FieldValue) TextArrayString() string {
	ta := fv.GetTextArray()
	if ta == nil {
		return ""
	}

	res := ""
	for _, v := range ta.GetV() {
		res = res + v
	}

	return res
}

func (fv *FieldValue) NumberIntString() string {
	x, ok := fv.GetKind().(*FieldValue_NumberInt)
	if !ok {
		return ""
	}

	return fmt.Sprintf("%d", x.NumberInt)
}

func (fv *FieldValue) NumberIntArrayString() string {
	v := fv.GetNumberIntArray()
	if v == nil {
		return ""
	}
	res := ""
	for _, v := range v.GetV() {
		res = fmt.Sprintf("%s%d", res, v)
	}

	return res
}

func (fv *FieldValue) NumberFloatString() string {
	x, ok := fv.GetKind().(*FieldValue_NumberFloat)
	if !ok {
		return ""
	}

	return fmt.Sprintf("%g", x.NumberFloat)
}

func (fv *FieldValue) NumberFloatArrayString() string {
	vs := fv.GetNumberFloatArray()
	if vs == nil {
		return ""
	}
	res := ""
	for _, v := range vs.GetV() {
		res = fmt.Sprintf("%s%g", res, v)
	}

	return res
}

func (fv *FieldValue) FileString() string {
	return fv.GetFile().GetMD5()
}

func (fv *FieldValue) ImageString() string {
	return fv.GetImage().GetMD5()
}

func (fv *FieldValue) VideoString() string {
	return fv.GetVideo().GetMD5()
}

func (fv *FieldValue) ReferenceString() string {
	return fv.GetReference().GetRefIds()
}

func (fv *FieldValue) VersionString() string {
	return fv.GetVersion().toString()
}

func (fv *FieldValue) PeriodString() string {
	return fv.GetPeriod().toString()
}

// GetMD5 获取文件的MD5值，从文件的uri上截取
func (x *File) GetMD5() string {
	return getMD5FormURI(x.GetUri())
}

// GetMD5 获取Image的MD5值，从文件的uri上截取
func (x *Image) GetMD5() string {
	return getMD5FormURI(x.GetUri())
}

// GetMD5 获取video文件的MD5值，从文件的uri上截取
func (x *Video) GetMD5() string {
	return getMD5FormURI(x.GetUri())
}

func (x *Reference) GetRefIds() string {
	if x.GetValue() == nil {
		return ""
	}

	return strings.Join(x.GetValue(), "")
}

func (x *Version) toString() string {
	if x.GetV() == nil {
		return "{}"
	}
	b, _ := json.Marshal(x.GetV())

	return string(b)
}

func (x *Period) toString() string {
	if x == nil {
		v := new(Period)
		b, _ := json.Marshal(v)
		return string(b)
	}

	b, _ := json.Marshal(x)

	return string(b)
}

func getMD5FormURI(u string) string {
	if u == "" {
		return ""
	}

	tmp, err := url.Parse(u)
	if err != nil {
		return ""
	}

	if tmp.Path == "" {
		return ""
	}

	return strings.Replace(filepath.Base(tmp.Path), filepath.Ext(tmp.Path), "", 1)
}

type CValue interface {
	Placing
}

// GetCValue 获取字段值的任意类型值
func (fv *FieldValue) GetCValue() (CValue, bool) {

	switch v := fv.Kind.(type) {
	case *FieldValue_Bool:
		return v, true
	case *FieldValue_BoolArray:
		return v, true
	case *FieldValue_Text:
		return v, true
	case *FieldValue_TextArray:
		return v, true
	case *FieldValue_NumberInt:
		return v, true
	case *FieldValue_NumberIntArray:
		return v, true
	case *FieldValue_NumberFloat:
		return v, true
	case *FieldValue_NumberFloatArray:
		return v, true
	case *FieldValue_File:
		return v, true
	case *FieldValue_Image:
		return v, true
	case *FieldValue_Video:
		return v, true
	case *FieldValue_Reference:
		return v, true
	case *FieldValue_Version:
		return v, true
	case *FieldValue_PackInfo:
		return v, true
	case *FieldValue_GotoLink:
		return v, true
	case *FieldValue_Period:
		return v, true
	case *FieldValue_ClientLocale:
		return v, true
	case *FieldValue_FieldValues:
		return v, true
	case *FieldValue_ContentSort:
		return v, true
	case *FieldValue_ContentSource:
		return v, true
	case *FieldValue_MFieldValue:
		return v.MFieldValue, true
	case *FieldValue_Price:
		return v, true
	case *FieldValue_RecommendSystem:
		return v, true
	case *FieldValue_GradientContentSource:
		return v, true
	default:
		return nil, false
	}
}

package fieldvalue2

import (
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"path"
	"reflect"
	"strings"

	"github.com/pinguo-icc/go-base/v2/version"

	"github.com/pinguo-icc/field-definitions/api"
)

func validateBool(field *api.Field, val any) (*FieldValue, error) {
	value, ok := val.(bool)
	if !ok {
		return nil, InvalidFieldValueType(field.Code, "Bool")
	}

	return BoolFieldValue(value), nil
}
func getBool(field *api.Field, val *FieldValue) (any, error) {
	return val.GetBool(), nil
}

func validateBoolArray(even bool) Validater {
	return func(field *api.Field, val any) (*FieldValue, error) {
		value, ok := val.(*BoolArray)
		if !ok {
			return nil, InvalidFieldValueType(field.Code, "BoolArray")
		}
		if len(value.GetV()) == 0 && field.Required {
			return nil, RequiredFieldValue(field.Code)
		}
		if even && len(value.GetV())%2 != 0 {
			return nil, InvalidFieldValue(field.Code, "数组元素个数需能被2整除")
		}

		return &FieldValue{Kind: &FieldValue_BoolArray{BoolArray: value}}, nil
	}
}
func getBoolArray(field *api.Field, val *FieldValue) (any, error) {
	return val.GetBoolArray(), nil
}

func validateText(field *api.Field, val any) (*FieldValue, error) {
	value, ok := val.(string)
	if !ok {
		return nil, InvalidFieldValueType(field.Code, "Text")
	}
	if value == "" && field.Required {
		return nil, RequiredFieldValue(field.Code)
	}

	return TextFieldValue(value), nil
}
func getText(field *api.Field, val *FieldValue) (any, error) {
	return val.GetText(), nil
}
func getDefaultText(field *api.Field) (*FieldValue, error) {
	return TextFieldValue(""), nil
}

func getDefaultSortRules(field *api.Field) (*FieldValue, error) {
	return &FieldValue{}, nil
}

func getDefaultContentSource(field *api.Field) (*FieldValue, error) {
	return &FieldValue{}, nil
}

func getDefaultGradientContentSource(field *api.Field) (*FieldValue, error) {
	return &FieldValue{}, nil
}

func getDefaultRecommendSystem(field *api.Field) (*FieldValue, error) {
	return &FieldValue{}, nil
}

func validateTextArray(even bool) Validater {
	return func(field *api.Field, val any) (*FieldValue, error) {
		value, ok := val.(*TextArray)
		if !ok {
			return nil, InvalidFieldValueType(field.Code, "TextArray")
		}
		if len(value.GetV()) == 0 && field.Required {
			return nil, RequiredFieldValue(field.Code)
		}
		if even && len(value.GetV())%2 != 0 {
			return nil, InvalidFieldValue(field.Code, "数组元素个数需能被2整除")
		}

		return &FieldValue{Kind: &FieldValue_TextArray{TextArray: value}}, nil
	}
}
func getTextArray(field *api.Field, val *FieldValue) (any, error) {
	return val.GetTextArray(), nil
}

func validateNumInt(field *api.Field, val any) (*FieldValue, error) {
	bd, err := json.Marshal(val)
	if err != nil {
		return nil, err
	}
	value := int64(0)
	if err := json.Unmarshal(bd, &value); err != nil {
		return nil, InvalidFieldValueType(field.Code, "NumInt")
	}

	return NumIntFieldValue(value), nil
}
func getNumInt(field *api.Field, val *FieldValue) (any, error) {
	return val.GetNumberInt(), nil
}

func validateNumIntArray(even bool) Validater {
	return func(field *api.Field, val any) (*FieldValue, error) {
		bd, err := json.Marshal(val)
		if err != nil {
			return nil, err
		}
		value := &NumberIntArray{
			V: []int64{},
		}
		if err := json.Unmarshal(bd, value); err != nil {
			return nil, InvalidFieldValueType(field.Code, "NumIntArray")
		}

		if len(value.GetV()) == 0 && field.Required {
			return nil, RequiredFieldValue(field.Code)
		}
		if even && len(value.GetV())%2 != 0 {
			return nil, InvalidFieldValue(field.Code, "数组元素个数需能被2整除")
		}

		return &FieldValue{Kind: &FieldValue_NumberIntArray{NumberIntArray: value}}, nil
	}
}
func getNumIntArray(field *api.Field, val *FieldValue) (any, error) {
	return val.GetNumberIntArray(), nil
}

func validateNumFloat(field *api.Field, val any) (*FieldValue, error) {
	bd, err := json.Marshal(val)
	if err != nil {
		return nil, err
	}
	value := float64(0)
	if err := json.Unmarshal(bd, &value); err != nil {
		return nil, InvalidFieldValueType(field.Code, "NumFloat")
	}

	return NumFloatFieldValue(value), nil
}
func getNumFloat(field *api.Field, val *FieldValue) (any, error) {
	return val.GetNumberFloat(), nil
}

func validateNumFloatArray(even bool) Validater {
	return func(field *api.Field, val any) (*FieldValue, error) {
		bd, err := json.Marshal(val)
		if err != nil {
			return nil, err
		}
		value := &NumberFloatArray{
			V: []float64{},
		}
		if err := json.Unmarshal(bd, &value); err != nil {
			return nil, InvalidFieldValueType(field.Code, "NumFloatArray")
		}

		if len(value.GetV()) == 0 && field.Required {
			return nil, RequiredFieldValue(field.Code)
		}
		if even && len(value.GetV())%2 != 0 {
			return nil, InvalidFieldValue(field.Code, "数组元素个数需能被2整除")
		}

		return &FieldValue{Kind: &FieldValue_NumberFloatArray{NumberFloatArray: value}}, nil
	}
}
func getNumberFloatArray(field *api.Field, val *FieldValue) (any, error) {
	return val.GetNumberFloatArray(), nil
}

func getDefaultNumberRange(field *api.Field) (*FieldValue, error) {
	return &FieldValue{Kind: &FieldValue_NumberFloatArray{NumberFloatArray: &NumberFloatArray{V: []float64{0, 0}}}}, nil
}

func validateDatetime(field *api.Field, val any) (*FieldValue, error) {
	switch field.GetDatetime().Type {
	case api.CustomizedDatetimeConfig_Point:
		return validateNumInt(field, val)
	case api.CustomizedDatetimeConfig_Range:
		return validateNumIntArray(true)(field, val)
	default:
		return nil, InvalidFieldValue(field.Code, "未知时间类型")
	}
}
func getDateTime(field *api.Field, val *FieldValue) (any, error) {
	switch field.GetDatetime().Type {
	case api.CustomizedDatetimeConfig_Point:
		return val.GetNumberInt(), nil
	case api.CustomizedDatetimeConfig_Range:
		return val.GetNumberIntArray(), nil
	default:
		return nil, InvalidFieldValue(field.Code, "非法时间类型")
	}
}

func getDefaultDateTime(field *api.Field) (*FieldValue, error) {
	switch field.GetDatetime().Type {
	case api.CustomizedDatetimeConfig_Point:
		return NumIntFieldValue(0), nil
	case api.CustomizedDatetimeConfig_Range:
		return &FieldValue{Kind: &FieldValue_Period{Period: &Period{Begin: 0, End: 0}}}, nil
	default:
		return nil, InvalidFieldValue(field.Code, "非法时间类型")
	}
}

func validateEnumeration(field *api.Field, val any) (*FieldValue, error) {
	// 0: 字符串、1:整数、2:bool、3:浮点
	valueType := field.GetEnumeration().ValueType
	if field.GetEnumeration().IsMultiple {
		switch valueType {
		case 0:
			return validateTextArray(false)(field, val)
		case 1:
			return validateNumIntArray(false)(field, val)
		case 2:
			return validateBoolArray(false)(field, val)
		case 3:
			return validateNumFloatArray(false)(field, val)
		default:
			return nil, InvalidFieldValue(field.Code, "未知枚举值类型")
		}
	} else {
		switch field.GetEnumeration().ValueType {
		case 0:
			return validateText(field, val)
		case 1:
			return validateNumInt(field, val)
		case 2:
			return validateBool(field, val)
		case 3:
			return validateNumFloat(field, val)
		default:
			return nil, InvalidFieldValue(field.Code, "未知枚举值类型")
		}
	}
}

func getEnumeration(field *api.Field, val *FieldValue) (any, error) {
	// 0: 字符串、1:整数、2:bool、3:浮点
	valueType := field.GetEnumeration().ValueType
	if field.GetEnumeration().IsMultiple {
		switch valueType {
		case 0:
			return val.GetTextArray(), nil
		case 1:
			return val.GetNumberIntArray(), nil
		case 2:
			return val.GetBoolArray(), nil
		case 3:
			return val.GetNumberFloatArray(), nil
		default:
			return nil, InvalidFieldValue(field.Code, "未知枚举值类型")
		}
	} else {
		switch field.GetEnumeration().ValueType {
		case 0:
			return val.GetText(), nil
		case 1:
			return val.GetNumberInt(), nil
		case 2:
			return val.GetBool(), nil
		case 3:
			return val.GetNumberFloat(), nil
		default:
			return nil, InvalidFieldValue(field.Code, "未知枚举值类型")
		}
	}
}
func getDefaultEnumeration(field *api.Field) (*FieldValue, error) {
	if field.GetEnumeration().IsMultiple {
		return &FieldValue{}, nil
	} else {
		switch field.GetEnumeration().ValueType {
		case 0:
			return getDefaultText(field)
		case 1, 2, 3:
			return &FieldValue{}, nil
		default:
			return nil, InvalidFieldValue(field.Code, "未知枚举值类型")
		}
	}
}

func validateNumber(field *api.Field, val any) (*FieldValue, error) {
	switch field.GetNumber().Type {
	case api.CustomizedNumberConfig_Float:
		return validateNumFloat(field, val)
	case api.CustomizedNumberConfig_Int:
		return validateNumInt(field, val)
	default:
		return nil, InvalidFieldValue(field.Code, "未知数字类型")
	}
}
func getNumber(field *api.Field, val *FieldValue) (any, error) {
	switch field.GetNumber().Type {
	case api.CustomizedNumberConfig_Float:
		return getNumFloat(field, val)
	case api.CustomizedNumberConfig_Int:
		return getNumInt(field, val)
	default:
		return nil, InvalidFieldValue(field.Code, "未知数字类型")
	}
}

func getDefaultNumber(field *api.Field) (*FieldValue, error) {
	switch field.GetNumber().Type {
	case api.CustomizedNumberConfig_Float:
		return NumFloatFieldValue(0), nil
	case api.CustomizedNumberConfig_Int:
		return NumIntFieldValue(0), nil
	default:
		return nil, InvalidFieldValue(field.Code, "未知数字类型")
	}
}

func validateVIP(field *api.Field, val any) (*FieldValue, error) {
	fv, err := validateNumInt(field, val)
	if err != nil {
		return nil, err
	}
	value := fv.GetNumberInt()
	if value != 0 && value != 1 {
		return nil, InvalidFieldValue(field.Code, "类型为NumberInt的值只能为0/1")
	}

	return fv, nil
}
func getVIP(field *api.Field, val *FieldValue) (any, error) {
	return getNumInt(field, val)
}

func getContentSource(field *api.Field, val *FieldValue) (any, error) {
	return val.GetContentSource(), nil
}

func getGradientContentSource(field *api.Field, val *FieldValue) (any, error) {
	return val.GetGradientContentSource(), nil
}

func validateContentSource(field *api.Field, val any) (*FieldValue, error) {
	bd, err := json.Marshal(val)
	if err != nil {
		return nil, err
	}
	value := []*ContentSourceWithRule{}
	if err := json.Unmarshal(bd, &value); err != nil {
		return nil, InvalidFieldValueType(field.Code, "ContentSource")
	}
	if field.Required {
		if len(value) == 0 {
			return nil, InvalidFieldValue(field.Code, "ContentSources 必填")
		}
	}

	return &FieldValue{Kind: &FieldValue_ContentSource{ContentSource: &ContentSourceWithRuleArray{V: value}}}, nil
}

func validateGradientContentSource(field *api.Field, val any) (*FieldValue, error) {
	bd, err := json.Marshal(val)
	if err != nil {
		return nil, err
	}
	value := &GradientContentSource{}
	if err := json.Unmarshal(bd, value); err != nil {
		return nil, InvalidFieldValueType(field.Code, "ContentSource")
	}
	if field.Required {
		if value.GetContentsource() == nil || len(value.GetContentsource().GetProperties()) == 0 {
			return nil, InvalidFieldValue(field.Code, "ContentSources 必填")
		}
	}

	return &FieldValue{Kind: &FieldValue_GradientContentSource{GradientContentSource: value}}, nil
}

func getContentSort(field *api.Field, val *FieldValue) (any, error) {
	return val.GetContentSort(), nil
}

func validateContentSort(field *api.Field, val any) (*FieldValue, error) {
	bd, err := json.Marshal(val)
	if err != nil {
		return nil, err
	}
	value := new(ContentSort)
	if err := json.Unmarshal(bd, &value); err != nil {
		return nil, InvalidFieldValueType(field.Code, "ContentSource")
	}

	return &FieldValue{Kind: &FieldValue_ContentSort{ContentSort: value}}, nil
}

func getRecommendSystem(field *api.Field, val *FieldValue) (any, error) {
	return val.GetRecommendSystem(), nil
}

func validateRecommendSystem(field *api.Field, val any) (*FieldValue, error) {
	bd, err := json.Marshal(val)
	if err != nil {
		return nil, err
	}
	value := new(RecommendSystem)
	if err := json.Unmarshal(bd, &value); err != nil {
		return nil, InvalidFieldValueType(field.Code, "RecommendSystem")
	}

	return &FieldValue{Kind: &FieldValue_RecommendSystem{RecommendSystem: value}}, nil
}

func validateExt(fileName string, supportedExt []string) bool {
	if len(supportedExt) == 0 || fileName == "" {
		return true
	}
	fileExt := strings.TrimPrefix(path.Ext(fileName), ".")

	for _, ext := range supportedExt {
		if strings.EqualFold(strings.TrimPrefix(ext, "."), fileExt) {
			return true
		}
	}
	return false
}

func (v *File) Validate(field *api.Field) error {
	if field.Required && v.Uri == "" {
		return InvalidFieldValue(field.Code, "uri必填")
	}
	if v.Uri != "" && v.Size == 0 {
		return InvalidFieldValue(field.Code, "大小必填")
	}
	if field.GetFile() != nil && len(field.GetFile().SupportedExt) > 0 {
		if !validateExt(v.Uri, field.GetFile().SupportedExt) {
			return InvalidFieldValue(field.Code,
				"后缀验证失败, 仅支持: "+strings.Join(field.GetFile().SupportedExt, ","))
		}
	}

	return nil
}
func (v *Image) Validate(field *api.Field) error {
	if field.GetImage() != nil && len(field.GetImage().SupportedExt) > 0 {
		if !validateExt(v.Uri, field.GetImage().SupportedExt) {
			return InvalidFieldValue(field.Code,
				"后缀验证失败, 仅支持: "+strings.Join(field.GetImage().SupportedExt, ","))
		}
	}

	if field.Required && v.Uri == "" {
		return InvalidFieldValue(field.Code, "uri必填")
	}
	if v.Uri != "" && v.Size == 0 {
		return InvalidFieldValue(field.Code, "大小必填")
	}
	if v.Uri != "" && (v.Height == 0 || v.Width == 0) {
		return InvalidFieldValue(field.Code, "图片的宽/高为必填")
	}
	sps := []string{}
	if field.GetImage() != nil {
		for _, size := range field.GetImage().SupportedSize {
			if (size.Height == 0 || size.Height == v.Height) && (size.Width == 0 || size.Width == v.Width) {
				return nil
			}
			sps = append(sps, fmt.Sprintf("%vx%v", size.Width, size.Height))
		}
	}
	if len(sps) == 0 {
		return nil
	}

	return InvalidFieldValue(field.Code,
		fmt.Sprintf("错误的图片大小: %vx%v, 仅支持: %v", v.Width, v.Height, strings.Join(sps, ",")))
}
func (v *Video) Validate(field *api.Field) error {
	if field.Required && v.Uri == "" {
		return InvalidFieldValue(field.Code, "uri必填")
	}
	if v.Uri != "" && v.Size == 0 {
		return InvalidFieldValue(field.Code, "大小必填")
	}

	if field.GetVideo() != nil && len(field.GetVideo().SupportedExt) > 0 {
		if !validateExt(v.Uri, field.GetVideo().SupportedExt) {
			return InvalidFieldValue(field.Code,
				"后缀验证失败, 仅支持: "+strings.Join(field.GetVideo().SupportedExt, ","))
		}
	}
	return nil
}

func (v *ContentSource) Validate(field *api.Field) error {
	if field.Required && v == nil {
		return InvalidFieldValue(field.Code, "内容来源必填")
	}

	return nil
}

func (v *Price) Validate(field *api.Field) error {
	if field.Required && v == nil {
		return InvalidFieldValue(field.Code, "必填")
	}

	if _, ok := ValidateIAPType[v.Channel]; !ok {
		return InvalidFieldValue(field.Code, "不合法的渠道类型: "+v.Channel)
	}

	if v.Channel != IAPCustom {
		if v.ProductID == "" {
			return InvalidFieldValue(field.Code, v.Channel+"渠道商品id必填")
		}
	} else {
		if len(v.Prices) == 0 {
			return InvalidFieldValue(field.Code, "自主定价未配置价格")
		}

		for _, cp := range v.Prices {
			if err := cp.Validate(field); err != nil {
				return err
			}
		}
	}

	return nil
}

func (v *CurrencyPrice) Validate(field *api.Field) error {
	if v.Local == nil {
		return InvalidFieldValue(field.Code, "自主定价未设置本地化")
	} else {
		if v.Local.GetTyp() == "" || (v.Local.GetTyp() != "default" && len(v.Local.GetSelected()) == 0) {
			return InvalidFieldValue(field.Code, "自主定价本地化设置校验失败")
		}
	}

	if v.Currency == "" {
		return InvalidFieldValue(field.Code, "自主定价未设置货币类型")
	}

	return nil
}

type CustomValueType interface {
	File | Image | Video | Reference | Version | PackInfo | GotoLink | Period | ClientLocale | PriceArray |
		BoolArray | TextArray | NumberIntArray | NumberFloatArray
}

func validateCustomValue[T CustomValueType]() Validater {
	return func(field *api.Field, val any) (*FieldValue, error) {
		bd, err := json.Marshal(val)
		if err != nil {
			return nil, err
		}
		value := new(T)
		if err := json.Unmarshal(bd, value); err != nil {
			return nil, err
		}

		switch v := reflect.ValueOf(value).Interface().(type) {
		case *File:
			if field.Required {
				if err := v.Validate(field); err != nil {
					return nil, err
				}
			}

			return &FieldValue{Kind: &FieldValue_File{File: v}}, nil
		case *Image:
			{
				if field.Required {
					if err := v.Validate(field); err != nil {
						return nil, err
					}
				}

				return &FieldValue{Kind: &FieldValue_Image{Image: v}}, nil
			}
		case *Video:
			{
				if field.Required {
					if err := v.Validate(field); err != nil {
						return nil, err
					}
				}

				return &FieldValue{Kind: &FieldValue_Video{Video: v}}, nil
			}
		case *(PriceArray):
			if field.Required {
				if len(v.GetV()) == 0 {
					return nil, RequiredFieldValue(field.Code)
				}
				for _, p := range v.GetV() {
					if err := p.Validate(field); err != nil {
						return nil, err
					}
				}
			}

			return &FieldValue{Kind: &FieldValue_Price{Price: v}}, nil
		case *Reference:
			return &FieldValue{Kind: &FieldValue_Reference{Reference: v}}, nil
		case *PackInfo:
			return &FieldValue{Kind: &FieldValue_PackInfo{PackInfo: v}}, nil
		case *GotoLink:
			return &FieldValue{Kind: &FieldValue_GotoLink{GotoLink: v}}, nil
		case *Period:
			return &FieldValue{Kind: &FieldValue_Period{Period: v}}, nil
		case *ClientLocale:
			return &FieldValue{Kind: &FieldValue_ClientLocale{ClientLocale: v}}, nil
		case *Version:
			if err := v.Validate(field); err != nil {
				return nil, err
			}
			return &FieldValue{Kind: &FieldValue_Version{Version: v}}, nil
		case *BoolArray:
			return validateBoolArray(false)(field, v)
		case *TextArray:
			return validateTextArray(false)(field, v)
		case *NumberIntArray:
			return validateNumIntArray(false)(field, v)
		case *NumberFloatArray:
			return validateNumFloatArray(false)(field, v)
		default:
			return nil, InvalidFieldValue(field.Code, "非法自定义类型")
		}
		return nil, InvalidFieldValue(field.Code, "非法自定义类型")
	}
}

func (v *Version) Validate(field *api.Field) error {
	if v == nil || v.V == nil {
		return nil
	}

	if err := v.FormatAndReset(); err != nil {
		return InvalidFieldValue(field.Code, "版本格式错误："+err.Error())
	}

	return nil
}

func (v *Version) FormatAndReset() error {
	if v == nil || v.V == nil {
		return nil
	}

	for _, cv := range v.V {
		if err := cv.Validate(); err != nil {
			return err
		}
	}

	return nil
}

func (v *ClientVersion) Validate() error {
	return v.FormatAndReset()
}

// FormatAndReset 格式化版本并重新设置为格式化后的值
func (v *ClientVersion) FormatAndReset() error {
	if v == nil {
		return nil
	}

	if v.Max != "" {
		tv, err := semverFormat(v.Max)
		if err != nil {
			return err
		}

		v.Max = tv
	}

	if v.Min != "" {
		tv, err := semverFormat(v.Min)
		if err != nil {
			return err
		}

		v.Min = tv
	}

	unsupported := []string{}
	for _, uv := range v.Unsupported {
		tv, err := semverFormat(uv)
		if err != nil {
			return err
		}

		unsupported = append(unsupported, tv)
	}
	v.Unsupported = unsupported

	return nil
}

func semverFormat(v string) (string, error) {
	if v == "" {
		return "", nil
	}

	semver, err := version.Parse(v)
	if err != nil {
		return "", fmt.Errorf("platform version semver parse failed %s", v)
	}

	return semver.String(), nil
}

func getCustomValue[T CustomValueType]() ValueGetter {

	return func(field *api.Field, val *FieldValue) (any, error) {
		switch reflect.ValueOf(new(T)).Interface().(type) {
		case *File:
			return val.GetFile(), nil
		case *Image:
			return val.GetImage(), nil
		case *Video:
			return val.GetVideo(), nil
		case *Reference:
			return val.GetReference(), nil
		case *PackInfo:
			return val.GetPackInfo(), nil
		case *GotoLink:
			return val.GetGotoLink(), nil
		case *Period:
			return val.GetPeriod(), nil
		case *ClientLocale:
			return val.GetClientLocale(), nil
		case *Version:
			return val.GetVersion(), nil
		case *PriceArray:
			return val.GetPrice(), nil
		case *BoolArray:
			return val.GetBoolArray(), nil
		case *TextArray:
			return val.GetTextArray(), nil
		case *NumberIntArray:
			return val.GetNumberIntArray(), nil
		case *NumberFloatArray:
			return val.GetNumberFloatArray(), nil

		default:
			return nil, InvalidFieldValue(field.Code, "非法自定义类型")
		}
	}
}

func getDefaultCustomValue[T CustomValueType]() DefaultValueGetter {
	return func(field *api.Field) (*FieldValue, error) {
		switch reflect.ValueOf(new(T)).Interface().(type) {
		case *File:
			return &FieldValue{Kind: &FieldValue_File{File: &File{}}}, nil
		case *Image:
			return &FieldValue{Kind: &FieldValue_Image{Image: &Image{}}}, nil
		case *Video:
			return &FieldValue{Kind: &FieldValue_Video{Video: &Video{}}}, nil
		case *Reference:
			return &FieldValue{Kind: &FieldValue_Reference{Reference: &Reference{}}}, nil
		case *PackInfo:
			return &FieldValue{Kind: &FieldValue_PackInfo{PackInfo: &PackInfo{}}}, nil
		case *GotoLink:
			return &FieldValue{Kind: &FieldValue_GotoLink{GotoLink: &GotoLink{}}}, nil
		case *Period:
			return &FieldValue{Kind: &FieldValue_Period{Period: &Period{}}}, nil
		case *ClientLocale:
			return &FieldValue{Kind: &FieldValue_ClientLocale{ClientLocale: &ClientLocale{}}}, nil
		case *Version:
			return &FieldValue{Kind: &FieldValue_Version{Version: &Version{}}}, nil
		case *PriceArray:
			return &FieldValue{Kind: &FieldValue_Price{Price: &PriceArray{V: []*Price{}}}}, nil
		case *BoolArray:
			return &FieldValue{Kind: &FieldValue_BoolArray{BoolArray: &BoolArray{V: []bool{}}}}, nil
		case *TextArray:
			return &FieldValue{Kind: &FieldValue_TextArray{TextArray: &TextArray{V: []string{}}}}, nil
		case *NumberIntArray:
			return &FieldValue{Kind: &FieldValue_NumberIntArray{NumberIntArray: &NumberIntArray{V: []int64{}}}}, nil
		case *NumberFloatArray:
			return &FieldValue{Kind: &FieldValue_NumberFloatArray{NumberFloatArray: &NumberFloatArray{V: []float64{}}}}, nil
		default:
			return nil, InvalidFieldValue(field.Code, "非法自定义类型")
		}
	}
}

func getDefaultNullValue[T bool | int64 | float64]() DefaultValueGetter {
	return func(field *api.Field) (*FieldValue, error) {
		switch reflect.ValueOf(new(T)).Interface().(type) {
		case bool:
			return &FieldValue{Kind: &FieldValue_Bool{Bool: false}}, nil
		case int64:
			return &FieldValue{Kind: &FieldValue_NumberInt{NumberInt: 0}}, nil
		case float64:
			return &FieldValue{Kind: &FieldValue_NumberFloat{NumberFloat: 0}}, nil
		}
		return nil, InvalidFieldValue(field.Code, "非法自定义类型")
	}
}

type Validater func(field *api.Field, val any) (*FieldValue, error)
type ValueGetter func(field *api.Field, val *FieldValue) (any, error)
type DefaultValueGetter func(field *api.Field) (*FieldValue, error)

type Field struct {
	Validater          Validater
	ValueGetter        ValueGetter
	DefaultValueGetter DefaultValueGetter
}

var (
	systemField = map[api.SystemFieldType]*Field{
		api.SystemFieldType_Name:                  {Validater: validateText, ValueGetter: getText, DefaultValueGetter: getDefaultText},
		api.SystemFieldType_ValidDuration:         {Validater: validateCustomValue[Period](), ValueGetter: getCustomValue[Period](), DefaultValueGetter: getDefaultCustomValue[Period]()},
		api.SystemFieldType_Platform:              {Validater: validateTextArray(false), ValueGetter: getTextArray, DefaultValueGetter: getDefaultCustomValue[TextArray]()},
		api.SystemFieldType_Vip:                   {Validater: validateVIP, ValueGetter: getVIP, DefaultValueGetter: getDefaultNullValue[int64]()},
		api.SystemFieldType_ClientVersion:         {Validater: validateCustomValue[Version](), ValueGetter: getCustomValue[Version](), DefaultValueGetter: getDefaultCustomValue[Version]()},
		api.SystemFieldType_ClientLocale:          {Validater: validateCustomValue[ClientLocale](), ValueGetter: getCustomValue[ClientLocale](), DefaultValueGetter: getDefaultCustomValue[ClientLocale]()},
		api.SystemFieldType_Priority:              {Validater: validateNumInt, ValueGetter: getNumInt, DefaultValueGetter: getDefaultNullValue[int64]()},
		api.SystemFieldType_Parent:                {Validater: validateText, ValueGetter: getText, DefaultValueGetter: getDefaultText},
		api.SystemFieldType_Tag:                   {Validater: validateTextArray(false), ValueGetter: getTextArray, DefaultValueGetter: getDefaultCustomValue[TextArray]()},
		api.SystemFieldType_DataType:              {Validater: validateText, ValueGetter: getText, DefaultValueGetter: getDefaultText},
		api.SystemFieldType_SortRule:              {Validater: validateContentSort, ValueGetter: getContentSort, DefaultValueGetter: getDefaultSortRules},
		api.SystemFieldType_ContentSource:         {Validater: validateContentSource, ValueGetter: getContentSource, DefaultValueGetter: getDefaultContentSource},
		api.SystemFieldType_GradientContentSource: {Validater: validateContentSource, ValueGetter: getGradientContentSource, DefaultValueGetter: getDefaultGradientContentSource},
		api.SystemFieldType_LimitNum:              {Validater: validateNumInt, ValueGetter: getNumInt, DefaultValueGetter: getDefaultNullValue[int64]()},
		api.SystemFieldType_Summary:               {Validater: validateText, ValueGetter: getText, DefaultValueGetter: getDefaultText},
		api.SystemFieldType_SystemText:            {Validater: validateText, ValueGetter: getText, DefaultValueGetter: getDefaultText},
		api.SystemFieldType_SubscribeType:         {Validater: validateText, ValueGetter: getText, DefaultValueGetter: getDefaultText},
		api.SystemFieldType_Price:                 {Validater: validateCustomValue[PriceArray](), ValueGetter: getCustomValue[PriceArray](), DefaultValueGetter: getDefaultCustomValue[PriceArray]()},
		api.SystemFieldType_FreeTrial:             {Validater: validateBool, ValueGetter: getBool, DefaultValueGetter: getDefaultNullValue[bool]()},
		api.SystemFieldType_ContinuousSub:         {Validater: validateBool, ValueGetter: getBool, DefaultValueGetter: getDefaultNullValue[bool]()},

		api.SystemFieldType_RecommendSystem: {Validater: validateRecommendSystem, ValueGetter: getRecommendSystem, DefaultValueGetter: getDefaultRecommendSystem},
	}
	customField = map[api.CustomizedFieldType]*Field{
		api.CustomizedFieldType_Text:              {Validater: validateText, ValueGetter: getText, DefaultValueGetter: getDefaultText},
		api.CustomizedFieldType_NumberRange:       {Validater: validateNumFloatArray(true), ValueGetter: getNumberFloatArray, DefaultValueGetter: getDefaultNumberRange},
		api.CustomizedFieldType_Datetime:          {Validater: validateDatetime, ValueGetter: getDateTime, DefaultValueGetter: getDefaultDateTime},
		api.CustomizedFieldType_Enumeration:       {Validater: validateEnumeration, ValueGetter: getEnumeration, DefaultValueGetter: getDefaultEnumeration},
		api.CustomizedFieldType_Image:             {Validater: validateCustomValue[Image](), ValueGetter: getCustomValue[Image](), DefaultValueGetter: getDefaultCustomValue[Image]()},
		api.CustomizedFieldType_File:              {Validater: validateCustomValue[File](), ValueGetter: getCustomValue[File](), DefaultValueGetter: getDefaultCustomValue[File]()},
		api.CustomizedFieldType_MaterialReference: {Validater: validateCustomValue[Reference](), ValueGetter: getCustomValue[Reference](), DefaultValueGetter: getDefaultCustomValue[Reference]()},
		api.CustomizedFieldType_Video:             {Validater: validateCustomValue[Video](), ValueGetter: getCustomValue[Video](), DefaultValueGetter: getDefaultCustomValue[Video]()},
		api.CustomizedFieldType_Goto:              {Validater: validateCustomValue[GotoLink](), ValueGetter: getCustomValue[GotoLink](), DefaultValueGetter: getDefaultCustomValue[GotoLink]()},
		api.CustomizedFieldType_TagType:           {Validater: validateTextArray(false), ValueGetter: getTextArray, DefaultValueGetter: getDefaultCustomValue[TextArray]()},
		api.CustomizedFieldType_Number:            {Validater: validateNumber, ValueGetter: getNumber, DefaultValueGetter: getDefaultNumber},
		api.CustomizedFieldType_Color:             {Validater: validateText, ValueGetter: getText, DefaultValueGetter: getDefaultText},
	}
)

// findNoNilValue 查找FieldValue中不为nil的值
func findNoNilValue(v *FieldValue) []any {
	vals := []any{}
	if v == nil {
		return vals
	}
	if x, ok := v.GetKind().(*FieldValue_Bool); ok {
		vals = append(vals, x.Bool)
	}
	if x, ok := v.GetKind().(*FieldValue_Text); ok {
		vals = append(vals, x.Text)
	}

	if x, ok := v.GetKind().(*FieldValue_TextArray); ok {
		vals = append(vals, x.TextArray)
	}

	if x, ok := v.GetKind().(*FieldValue_NumberInt); ok {
		vals = append(vals, x.NumberInt)
	}

	if x, ok := v.GetKind().(*FieldValue_NumberIntArray); ok {
		vals = append(vals, x.NumberIntArray)
	}

	if x, ok := v.GetKind().(*FieldValue_NumberFloat); ok {
		vals = append(vals, x.NumberFloat)
	}

	if x, ok := v.GetKind().(*FieldValue_NumberFloatArray); ok {
		vals = append(vals, x.NumberFloatArray)
	}

	if x, ok := v.GetKind().(*FieldValue_File); ok {
		vals = append(vals, x.File)
	}

	if x, ok := v.GetKind().(*FieldValue_Image); ok {
		vals = append(vals, x.Image)
	}

	if x, ok := v.GetKind().(*FieldValue_Video); ok {
		vals = append(vals, x.Video)
	}

	if x, ok := v.GetKind().(*FieldValue_Reference); ok {
		vals = append(vals, x.Reference)
	}

	if x, ok := v.GetKind().(*FieldValue_Version); ok {
		vals = append(vals, x.Version)
	}

	if x, ok := v.GetKind().(*FieldValue_PackInfo); ok {
		vals = append(vals, x.PackInfo)
	}

	if x, ok := v.GetKind().(*FieldValue_GotoLink); ok {
		vals = append(vals, x.GotoLink)
	}

	if x, ok := v.GetKind().(*FieldValue_Period); ok {
		vals = append(vals, x.Period)
	}

	if x, ok := v.GetKind().(*FieldValue_ClientLocale); ok {
		vals = append(vals, x.ClientLocale)
	}

	if x, ok := v.GetKind().(*FieldValue_FieldValues); ok {
		vals = append(vals, x.FieldValues)
	}

	if x, ok := v.GetKind().(*FieldValue_ContentSort); ok {
		vals = append(vals, x.ContentSort)
	}

	if x, ok := v.GetKind().(*FieldValue_ContentSource); ok {
		vals = append(vals, x.ContentSource)
	}

	if x, ok := v.GetKind().(*FieldValue_Price); ok {
		vals = append(vals, x.Price)
	}

	if x, ok := v.GetKind().(*FieldValue_MFieldValue); ok {
		vals = append(vals, x.MFieldValue)
	}

	if x, ok := v.GetKind().(*FieldValue_RecommendSystem); ok {
		vals = append(vals, x.RecommendSystem)
	}

	return vals
}

type ValidateOption func(option *validateOption)
type validateOption struct {
	skipCode map[string]struct{}
	platform []string
}

func ValidateWithPlatform(platform []string) ValidateOption {
	return func(option *validateOption) {
		option.platform = platform
	}
}

func WithSkipCode(code ...string) ValidateOption {
	return func(option *validateOption) {
		if option.skipCode == nil {
			option.skipCode = map[string]struct{}{}
		}
		for _, v := range code {
			option.skipCode[v] = struct{}{}
		}

	}
}

// Validate 验证数据合法性
func Validate(fv FieldValueGetter, fd *api.FieldsDefinition, option ...ValidateOption) error {
	opt := &validateOption{
		skipCode: map[string]struct{}{},
	}
	for _, fn := range option {
		fn(opt)
	}
	fieldValidate := func(field *api.Field, vals map[string]*FieldValue) error {
		var (
			validate Validater
		)
		if field.IsSystematized {
			f, ok := systemField[field.GetSysFieldType()]
			if !ok {
				return InvalidFieldValue(field.Code, fmt.Sprintf("未配置系统字段类型=%s", field.GetSysFieldType().String()))
			}
			validate = f.Validater
		} else {
			f, ok := customField[field.GetCustomizedFieldType()]
			if !ok {
				return InvalidFieldValue(field.Code, fmt.Sprintf("未配置自定义字段类型=%s", field.GetSysFieldType().String()))
			}
			validate = f.Validater
		}

		fv := vals[field.Code]
		if fv == nil {
			if field.Required {
				return InvalidFieldValue(field.Code, "必填字段值不存在")
			}

			return nil
		}

		fvals := findNoNilValue(fv)
		if len(fvals) == 0 {
			if field.Required {
				return InvalidFieldValue(field.Code, "必填字段值不能为null")
			}

			return nil
		}
		if len(fvals) > 1 {
			return InvalidFieldValue(field.Code, "值无效!存在多个类型的值")
		}
		val := fvals[0]
		if val == nil {
			if field.Required {
				return InvalidFieldValue(field.Code, "必填字段值不能为null")
			}

			return nil
		}

		if _, err := validate(field, val); err != nil {
			return err
		}

		return nil
	}

	localizeCustomField := false
	for _, field := range fd.Fields {
		if len(opt.platform) != 0 && field.Platform != api.PlatformType_AllPlatform {
			var match bool
			for _, p := range opt.platform {
				if strings.EqualFold(p, api.PlatformType_name[int32(field.Platform)]) {
					match = true
				}
			}
			if !match {
				continue
			}
		}

		if _, ok := opt.skipCode[field.Code]; ok {
			continue
		}
		if field.IsLocalized {
			if !field.IsSystematized {
				// 存在本地化自定义字段
				localizeCustomField = true
			}
			for _, l := range fv.GetLocalize() {
				if err := fieldValidate(field, l); err != nil {
					return err
				}
			}
		} else {
			if err := fieldValidate(field, fv.GetBase()); err != nil {
				return err
			}
		}
	}

	if localizeCustomField && len(fv.GetLocalize()) == 0 {
		return InvalidArgumentWithMessage("本地化存在自定义字段,但没有配置本地化内容,将导致客户端下发数据缺少自定义字段!")
	}

	return nil
}

func GenerateSummaryValue(fv FieldValueGetter, fd *api.FieldsDefinition) string {
	if !fd.GetConfig().GetSummary().GetIsEnable() {
		return ""
	}

	fieldMap := make(map[string]*api.Field, len(fd.GetFields()))
	for _, v := range fd.GetFields() {
		fieldMap[v.Code] = v
	}

	fvs := make(map[string]*FieldValue)
	for k, v := range fv.GetBase() {
		fvs[k] = v
	}

	// 本地化字段只取第一个默认的值
	if len(fv.GetLocalize()) > 0 {
		for k, v := range fv.GetLocalize()[0] {
			fvs[k] = v
		}
	}

	getFDAndFV := func(code string) (*api.Field, *FieldValue, bool) {
		fd, ok := fieldMap[code]
		if !ok {
			return fd, nil, false
		}

		fv, ok := fvs[code]
		if !ok {
			return fd, fv, false
		}

		return fd, fv, true
	}

	summary := ""
	for _, v := range fd.GetConfig().GetSummary().GetParams() {
		switch v.Type {
		case api.SummaryParam_constant:
			summary = summary + v.Value
		case api.SummaryParam_varriable:
			fd, fv, ok := getFDAndFV(v.Value)
			if !ok {
				continue
			}
			summary = summary + GetFieldValueString(fd, fv)
		default:
			continue
		}
	}

	fmt.Println("summary plain text: ", summary)
	if summary == "" {
		return summary
	}

	hash := md5.Sum([]byte(summary))

	return hex.EncodeToString(hash[:])
}

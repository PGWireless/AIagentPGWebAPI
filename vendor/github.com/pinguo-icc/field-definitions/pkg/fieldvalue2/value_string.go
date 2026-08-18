package fieldvalue2

import (
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/pinguo-icc/go-base/v2/uploader/qiniu"

	"github.com/pinguo-icc/field-definitions/api"
	"github.com/pinguo-icc/field-definitions/pkg"
)

func timestampRangeString(begin, end int64) string {
	str := ""
	if begin == 0 {
		str += "无开始时间"
	} else {
		str += time.Unix(begin, 0).Format(pkg.TimeFormatString)
	}
	if end == 0 {
		str += "~无结束时间"
	} else {
		str += "~" + time.Unix(end, 0).Format(pkg.TimeFormatString)
	}
	return str
}
func clientVersionString(cv Version) string {
	res := []string{}
	for k, v := range cv.V {
		itemStr := []string{}
		itemStr = append(itemStr, k)
		if v.Min == "" {
			itemStr = append(itemStr, "最小版本=无下限")
		} else {
			itemStr = append(itemStr, fmt.Sprintf("最小版本=%s", v.Min))
		}

		if v.Max == "" {
			itemStr = append(itemStr, "最大版本=无上限")
		} else {
			itemStr = append(itemStr, fmt.Sprintf("最大版本=%s", v.Max))
		}
		if len(v.Unsupported) == 0 {
			itemStr = append(itemStr, "不支持的版本=无")
		} else {
			itemStr = append(itemStr, fmt.Sprintf("不支持的版本=%s", strings.Join(v.Unsupported, ",")))
		}
		res = append(res, strings.Join(itemStr, " "))
	}
	sort.Slice(res, func(i, j int) bool {
		return res[i] > res[j]
	})
	return strings.Join(res, ";")
}

func clientLocaleString(cl *ClientLocale) string {
	str := ""
	switch cl.Typ {
	case ClientLocaleCountry:
		str = fmt.Sprintf("国家=[%s]", strings.Join(cl.Selected, ","))
	case ClientLocaleLanguage:
		str = fmt.Sprintf("语言=[%s]", strings.Join(cl.Selected, ","))
	case ClientLocaleDefault:
		str = fmt.Sprintf("默认=[]")
	}
	return str
}
func gotoString(gt *GotoLink) string {
	switch gt.Type {
	case string(pkg.GotoLink):
		{
			strs := []string{}
			for _, v := range gt.Urls {
				strs = append(strs, fmt.Sprintf("%s=%s", v.Client, v.Url))
			}
			return "链接 " + strings.Join(strs, ",")
		}
	case string(pkg.GotoMaterial):
		{
			strs := []string{}
			for _, v := range gt.Urls {
				strs = append(strs, fmt.Sprintf("%s=%s", v.Client, v.Url))
			}
			return "素材 " + strings.Join(strs, ",")
		}
	case string(pkg.GotoHTML5):
		{
			return "H5 " + fmt.Sprintf("%s(%s)", gt.Html5.Name, gt.Html5.Id)
		}
	}
	return "未知GOTO类型"
}

// FieldStringValue 将字段值转换为字符串
func FieldStringValue(cfg *qiniu.Config, field *api.Field, fv *FieldValue) (string, error) {
	if fv == nil {
		return "", nil
	}
	stringValue := ""
	if field.IsSystematized {
		switch field.SysFieldType {
		case api.SystemFieldType_Name, api.SystemFieldType_Parent, api.SystemFieldType_Summary, api.SystemFieldType_SystemText:
			{
				stringValue = fv.GetText()
			}
		case api.SystemFieldType_ValidDuration:
			{
				value := fv.GetPeriod()
				if value == nil {
					stringValue = timestampRangeString(0, 0)
				} else {
					stringValue = timestampRangeString(value.Begin, value.End)
				}
			}
		case api.SystemFieldType_Platform:
			{
				stringValue = strings.Join(fv.GetTextArray().GetV(), ",")
			}
		case api.SystemFieldType_Vip:
			{
				value := fv.GetBool()
				stringValue = "非vip"
				if value {
					stringValue = "vip"
				}
			}
		case api.SystemFieldType_ClientVersion:
			{
				value := fv.GetVersion()
				if value != nil {
					stringValue = clientVersionString(*value)
				}
			}
		case api.SystemFieldType_ClientLocale:
			{
				value := fv.GetClientLocale()
				if value != nil {
					stringValue = clientLocaleString(value)
				}
			}
		case api.SystemFieldType_Priority:
			{
				value := fv.GetNumberInt()
				stringValue = strconv.Itoa(int(value))
			}
		case api.SystemFieldType_Tag:
			{
				stringValue = strings.Join(fv.GetTextArray().GetV(), ",")
			}
		case api.SystemFieldType_DataType:
			{
				stringValue = fv.GetText()
			}
		case api.SystemFieldType_SortRule:
			{
				srs := fv.GetContentSort()
				if srs != nil {
					bd, err := json.Marshal(srs)
					if err != nil {
						stringValue = err.Error()
					} else {
						stringValue = string(bd)
					}
				}
			}
		case api.SystemFieldType_ContentSource:
			{
				cs := fv.GetContentSource()
				if cs != nil {
					bd, err := json.Marshal(cs)
					if err != nil {
						stringValue = err.Error()
					} else {
						stringValue = string(bd)
					}
				}
			}
		case api.SystemFieldType_GradientContentSource:
			{
				cs := fv.GetGradientContentSource()
				if cs != nil {
					bd, err := json.Marshal(cs)
					if err != nil {
						stringValue = err.Error()
					} else {
						stringValue = string(bd)
					}
				}
			}
		case api.SystemFieldType_LimitNum:
			{
				value := fv.GetNumberInt()
				stringValue = strconv.Itoa(int(value))
			}
		case api.SystemFieldType_RecommendSystem:
			{
				srs := fv.GetRecommendSystem()
				if srs != nil {
					bd, err := json.Marshal(srs)
					if err != nil {
						stringValue = err.Error()
					} else {
						stringValue = string(bd)
					}
				}
			}
		}
	} else {
		switch field.CustomizedFieldType {
		case api.CustomizedFieldType_Text, api.CustomizedFieldType_Color:
			{
				stringValue = fv.GetText()
			}
		case api.CustomizedFieldType_NumberRange:
			{
				value := fv.GetNumberFloatArray()
				str := []string{}
				for _, v := range value.GetV() {
					str = append(str, strconv.FormatFloat(v, 'f', -1, 64))
				}
				stringValue = strings.Join(str, "~")
			}
		case api.CustomizedFieldType_Datetime:
			{
				switch field.GetDatetime().Type {
				case api.CustomizedDatetimeConfig_Point:
					stringValue = time.Unix(fv.GetNumberInt(), 0).Format(pkg.TimeFormatString)
				case api.CustomizedDatetimeConfig_Range:
					value := fv.GetNumberIntArray()
					if len(value.GetV()) == 0 {
						value.V = append(value.V, 0, 0)
					}
					stringValue = timestampRangeString(value.V[0], value.V[1])
				}
			}
		case api.CustomizedFieldType_Enumeration:
			{
				vl := map[string]string{}
				for _, v := range field.GetEnumeration().Items {
					vl[v.Value] = v.Label
				}
				// 0: 字符串、1:整数、2:bool、3:浮点
				valueType := field.GetEnumeration().ValueType
				if field.GetEnumeration().IsMultiple {
					labels := []string{}
					values := []string{}
					switch valueType {
					case 0:
						for _, v := range fv.GetTextArray().GetV() {
							values = append(values, v)
							if str, ok := vl[v]; ok {
								labels = append(labels, str)
							}
						}
					case 1:
						for _, v := range fv.GetNumberIntArray().GetV() {
							vstr := strconv.FormatInt(v, 10)
							values = append(values, vstr)
							if str, ok := vl[vstr]; ok {
								labels = append(labels, str)
							}
						}
					case 2:
						for _, v := range fv.GetBoolArray().GetV() {
							vstr := strconv.FormatBool(v)
							values = append(values, vstr)
							if str, ok := vl[vstr]; ok {
								labels = append(labels, str)
							}
						}
					case 3:
						for _, v := range fv.GetNumberFloatArray().GetV() {
							vstr := strconv.FormatFloat(v, 'f', -1, 64)
							values = append(values, vstr)
							if str, ok := vl[vstr]; ok {
								labels = append(labels, str)
							}
						}
					}
					stringValue = strings.Join(values, ",")
					if len(labels) > 0 {
						stringValue = strings.Join(labels, ",")
					}

				} else {
					value := ""
					switch valueType {
					case 0:
						value = fv.GetText()
					case 1:
						value = strconv.FormatInt(fv.GetNumberInt(), 10)
					case 2:
						value = strconv.FormatBool(fv.GetBool())
					case 3:
						value = strconv.FormatFloat(fv.GetNumberFloat(), 'f', -1, 64)
					}
					stringValue = value
					if label, ok := vl[value]; ok {
						stringValue = label
					}
				}
			}
		case api.CustomizedFieldType_Image:
			{
				value := fv.GetImage()
				if value != nil {
					value.FillURL(GetUploader(), cfg)
					stringValue = value.Url
				}
			}
		case api.CustomizedFieldType_File:
			{
				value := fv.GetFile()
				if value != nil {
					value.FillURL(GetUploader(), cfg)
					stringValue = value.Url
				}
			}
		case api.CustomizedFieldType_MaterialReference:
			{
				value := fv.GetReference()
				if value != nil {
					value.FillURL(GetUploader(), cfg)
					stringValue = strings.Join(value.Value, ",")
				}
			}
		case api.CustomizedFieldType_Video:
			{
				value := fv.GetVideo()
				if value != nil {
					value.FillURL(GetUploader(), cfg)
					stringValue = value.Url
				}
			}
		case api.CustomizedFieldType_Goto:
			{
				value := fv.GetGotoLink()
				if value != nil {
					stringValue = gotoString(value)
				}
			}
		case api.CustomizedFieldType_Number:
			{
				switch field.GetNumber().Type {
				case api.CustomizedNumberConfig_Float:
					stringValue = strconv.FormatFloat(fv.GetNumberFloat(), 'f', -1, 64)
				case api.CustomizedNumberConfig_Int:
					stringValue = strconv.FormatInt(fv.GetNumberInt(), 10)
				}
			}

		}
	}
	return stringValue, nil
}

func GetFieldValueString(fd *api.Field, fv *FieldValue) string {
	if fd.IsSystematized {
		switch fd.SysFieldType {
		case api.SystemFieldType_Name:
			return fv.TextString()
		case api.SystemFieldType_ValidDuration:
			return fv.PeriodString()
		case api.SystemFieldType_Platform:
			return fv.TextArrayString()
		case api.SystemFieldType_Vip:
			return fv.NumberIntString()
		case api.SystemFieldType_ClientVersion:
			return fv.VersionString()
		case api.SystemFieldType_ClientLocale:
			return fv.ClientLocalString()
		case api.SystemFieldType_Priority:
			return fv.NumberIntString()
		case api.SystemFieldType_Parent:
			return fv.TextString()
		case api.SystemFieldType_Tag:
			return fv.TextArrayString()
		case api.SystemFieldType_DataType:
			return fv.TextString()
		case api.SystemFieldType_SortRule:
			return fv.ContentSortString()
		case api.SystemFieldType_ContentSource:
			return fv.ContentSourceString()
		case api.SystemFieldType_GradientContentSource:
			return fv.GradientContentSourceString()
		case api.SystemFieldType_LimitNum:
			return fv.NumberIntString()
		case api.SystemFieldType_Summary, api.SystemFieldType_SystemText:
			return fv.TextString()
		case api.SystemFieldType_RecommendSystem:
			return fv.RecommendSystemString()
		default:
			return ""
		}
	}

	switch fd.CustomizedFieldType {
	case api.CustomizedFieldType_Text:
		return fv.TextString()
	case api.CustomizedFieldType_NumberRange:
		return fv.NumberFloatArrayString()
	case api.CustomizedFieldType_Datetime:
		return getDataTimeString(fd, fv)
	case api.CustomizedFieldType_Enumeration:
		return getEnumerationValueString(fd, fv)
	case api.CustomizedFieldType_Image:
		return fv.ImageString()
	case api.CustomizedFieldType_File:
		return fv.FileString()
	case api.CustomizedFieldType_MaterialReference:
		return fv.ReferenceString()
	case api.CustomizedFieldType_Video:
		return fv.VideoString()
	case api.CustomizedFieldType_Goto:
		return fv.GetGotoLink().String()
	case api.CustomizedFieldType_TagType:
		return fv.TextArrayString()
	case api.CustomizedFieldType_Number:
		switch fd.GetNumber().GetType() {
		case api.CustomizedNumberConfig_Float:
			return fv.NumberFloatString()
		case api.CustomizedNumberConfig_Int:
			return fv.NumberIntString()
		default:
			return ""
		}
	case api.CustomizedFieldType_Color:
		return fv.TextString()
	default:
		return ""
	}
}

func getDataTimeString(fd *api.Field, fv *FieldValue) string {
	switch fd.GetDatetime().GetType() {
	case api.CustomizedDatetimeConfig_Point:
		return fv.NumberIntString()
	case api.CustomizedDatetimeConfig_Range:
		return fv.NumberIntArrayString()
	default:
		return ""
	}
}

func getEnumerationValueString(fd *api.Field, fv *FieldValue) string {
	valueType := fd.GetEnumeration().ValueType
	if fd.GetEnumeration().GetIsMultiple() {
		switch valueType {
		case 0:
			return fv.TextArrayString()
		case 1:
			return fv.NumberIntArrayString()
		case 2:
			return fv.BoolArrayString()
		case 3:
			return fv.NumberFloatArrayString()
		default:
			return ""
		}
	}

	switch valueType {
	case 0:
		return fv.TextString()
	case 1:
		return fv.NumberIntString()
	case 2:
		return fv.BoolString()
	case 3:
		return fv.NumberFloatString()
	default:
		return ""
	}
}

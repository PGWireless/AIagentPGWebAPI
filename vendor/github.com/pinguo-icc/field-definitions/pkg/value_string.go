package pkg

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/pinguo-icc/field-definitions/api"
)

const (
	TimeFormatString = "2006-01-02 15:04:05"
)

func timestampRangeString(begin, end int64) string {
	str := ""
	if begin == 0 {
		str += "无开始时间"
	} else {
		str += time.Unix(begin, 0).Format(TimeFormatString)
	}
	if end == 0 {
		str += "~无结束时间"
	} else {
		str += "~" + time.Unix(end, 0).Format(TimeFormatString)
	}
	return str
}
func clientVersionString(cv ClientVersion) string {
	res := []string{}
	for k, v := range cv {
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
func datetimeString(dt *Datetime, typ api.CustomizedDatetimeConfig_Type) string {
	if dt.IsZero() {
		return "未设置值"
	}
	switch typ {
	case api.CustomizedDatetimeConfig_Point:
		{
			return time.Unix(*dt.Point, 0).Format(TimeFormatString)
		}
	case api.CustomizedDatetimeConfig_Range:
		{
			return timestampRangeString(dt.Range.Begin, dt.Range.End)
		}
	}

	return "时间配置错误"
}
func enumerationString(e *Enumeration, config *api.CustomizedEnumerationConfig) string {
	vl := map[string]string{}
	for _, v := range config.Items {
		vl[v.Value] = v.Label
	}
	label := ""
	if !config.IsMultiple {
		value := ""
		if e.Single == nil {
			value = ""
		} else {
			value = *e.Single
		}
		if value == "" && len(e.Multi) > 0 {
			value = e.Multi[0]
		}
		label = value
		if l, ok := vl[value]; ok {
			label = l
		}
	} else {
		labels := []string{}
		values := []string{}
		for _, v := range e.Multi {
			values = append(values, v)
			if l, ok := vl[v]; ok {
				labels = append(labels, l)
			}
		}
		label = strings.Join(values, ",")
		if len(labels) > 0 {
			label = strings.Join(labels, ",")
		}

	}

	return label
}
func gotoString(gt *Goto) string {
	switch gt.Type {
	case GotoLink:
		{
			strs := []string{}
			for _, v := range gt.Urls {
				strs = append(strs, fmt.Sprintf("%s=%s", v.Client, v.Url))
			}
			return "链接 " + strings.Join(strs, ",")
		}
	case GotoMaterial:
		{
			strs := []string{}
			for _, v := range gt.Urls {
				strs = append(strs, fmt.Sprintf("%s=%s", v.Client, v.Url))
			}
			return "素材 " + strings.Join(strs, ",")
		}
	case GotoHTML5:
		{
			return "H5 " + fmt.Sprintf("%s(%s)", gt.HTML5.Name, gt.HTML5.ID)
		}
	}
	return "未知GOTO类型"
}

// FieldStringValue 将字段值转换为字符串
func FieldStringValue(field *api.Field, fieldValue any) (string, error) {
	if fieldValue == nil {
		return "", nil
	}
	stringValue := ""
	if field.IsSystematized {
		loader := GetValueLoader(field.SysFieldType)
		val, err := loader(fieldValue)
		if err != nil {
			return "", err
		}
		switch field.SysFieldType {
		case api.SystemFieldType_Name, api.SystemFieldType_Parent, api.SystemFieldType_Summary:
			{
				stringValue = string(val.(String))
			}
		case api.SystemFieldType_ValidDuration:
			{
				value := val.(*ValidDuration)
				stringValue = timestampRangeString(value.Begin, value.End)
			}
		case api.SystemFieldType_Platform:
			{
				value := val.(Platform)
				stringValue = strings.Join(value, ",")
			}
		case api.SystemFieldType_Vip:
			{
				value := val.(VIP)
				stringValue = "非vip"
				if value {
					stringValue = "vip"
				}
			}
		case api.SystemFieldType_ClientVersion:
			{
				value := val.(*ClientVersion)
				stringValue = clientVersionString(*value)
			}
		case api.SystemFieldType_ClientLocale:
			{
				value := val.(*ClientLocale)
				stringValue = clientLocaleString(value)
			}
		case api.SystemFieldType_Priority:
			{
				value := val.(Priority)
				stringValue = strconv.Itoa(int(value))
			}
		case api.SystemFieldType_Tag:
			{

				value := val.(Tag)
				stringValue = strings.Join(value, ",")
			}
		}
	} else {
		loader := GetValueLoader(field.CustomizedFieldType)
		val, err := loader(fieldValue)
		if err != nil {
			return "", err
		}

		switch field.CustomizedFieldType {
		case api.CustomizedFieldType_Text, api.CustomizedFieldType_Color:
			{
				stringValue = string(val.(String))
			}
		case api.CustomizedFieldType_NumberRange:
			{
				value := val.(NumberRange)
				str := []string{}
				for _, v := range value {
					str = append(str, strconv.FormatFloat(v, 'f', -1, 64))
				}
				stringValue = strings.Join(str, "~")
			}
		case api.CustomizedFieldType_Datetime:
			{
				value := val.(*Datetime)
				stringValue = datetimeString(value, field.GetDatetime().Type)
			}
		case api.CustomizedFieldType_Enumeration:
			{
				value := val.(*Enumeration)
				stringValue = enumerationString(value, field.GetEnumeration())
			}
		case api.CustomizedFieldType_Image:
			{
				value := val.(*Image)
				value.tryFillURL()
				stringValue = value.URL
			}
		case api.CustomizedFieldType_File:
			{
				value := val.(*File)
				value.tryFillURL()
				stringValue = value.URL
			}
		case api.CustomizedFieldType_MaterialReference:
			{
				value := val.(MaterialReference)
				stringValue = strings.Join(value, ",")
			}
		case api.CustomizedFieldType_Video:
			{
				value := val.(*Video)
				value.tryFillURL()
				stringValue = value.URL
			}
		case api.CustomizedFieldType_Goto:
			{
				value := val.(*Goto)
				stringValue = gotoString(value)
			}
		case api.CustomizedFieldType_Number:
			{
				switch rv := val.(type) {
				case NumberFloat:
					{
						stringValue = strconv.FormatFloat(float64(rv), 'f', -1, 64)
					}
				case NumberInt:
					{
						stringValue = strconv.FormatFloat(float64(rv), 'f', -1, 64)
					}
				}
			}

		}
	}
	return stringValue, nil
}

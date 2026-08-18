package fieldvalue2

import (
	"fmt"
	"sync"

	"github.com/pinguo-icc/field-definitions/pkg/fdcache"
)

var EmptyTextValue = &FieldValue{Kind: &FieldValue_Text{}}
var BoolTrueValue = &FieldValue{Kind: &FieldValue_Bool{Bool: true}}
var BoolFalseValue = &FieldValue{Kind: &FieldValue_Bool{Bool: false}}
var ZeroIntValue = &FieldValue{Kind: &FieldValue_NumberInt{NumberInt: 0}}
var OneIntValue = &FieldValue{Kind: &FieldValue_NumberInt{NumberInt: 1}}
var TwoIntValue = &FieldValue{Kind: &FieldValue_NumberInt{NumberInt: 2}}
var ThreeIntValue = &FieldValue{Kind: &FieldValue_NumberInt{NumberInt: 3}}
var FourIntValue = &FieldValue{Kind: &FieldValue_NumberInt{NumberInt: 4}}
var FiveIntValue = &FieldValue{Kind: &FieldValue_NumberInt{NumberInt: 5}}
var SixIntValue = &FieldValue{Kind: &FieldValue_NumberInt{NumberInt: 6}}
var SevenIntValue = &FieldValue{Kind: &FieldValue_NumberInt{NumberInt: 7}}
var EightIntValue = &FieldValue{Kind: &FieldValue_NumberInt{NumberInt: 8}}
var NineIntValue = &FieldValue{Kind: &FieldValue_NumberInt{NumberInt: 9}}
var TenIntValue = &FieldValue{Kind: &FieldValue_NumberInt{NumberInt: 10}}
var EmptyImageValue = &FieldValue{Kind: &FieldValue_Image{}}
var EmptyFileValue = &FieldValue{Kind: &FieldValue_File{}}
var EmptyVideoValue = &FieldValue{Kind: &FieldValue_Video{}}

func GetVideoValue(fv *FieldValue) *FieldValue {
	if fv == nil || fv.Kind == nil || fv.GetVideo() == nil || fv.GetVideo().Uri == "" {
		return EmptyVideoValue
	}
	nv, _ := fdcache.FindOrSet("vu_"+fv.GetVideo().Uri, fdcache.GetTTL(), func() (*FieldValue, error) {
		return fv, nil
	})
	return nv
}

func GetFileValue(fv *FieldValue) *FieldValue {
	if fv == nil || fv.Kind == nil || fv.GetFile() == nil || fv.GetFile().Uri == "" {
		return EmptyFileValue
	}
	nv, _ := fdcache.FindOrSet("fu_"+fv.GetFile().Uri, fdcache.GetTTL(), func() (*FieldValue, error) {
		return fv, nil
	})
	return nv
}

func GetImageValue(fv *FieldValue) *FieldValue {
	if fv == nil || fv.Kind == nil || fv.GetImage() == nil || fv.GetImage().Uri == "" {
		return EmptyImageValue
	}
	nv, _ := fdcache.FindOrSet("iu_"+fv.GetImage().Uri, fdcache.GetTTL(), func() (*FieldValue, error) {
		return fv, nil
	})
	return nv
}

func GetTextValue(v string) *FieldValue {
	if v == "" {
		return EmptyTextValue
	}

	nv, _ := fdcache.FindOrSet("t_"+v, fdcache.GetTTL(), func() (*FieldValue, error) {
		return &FieldValue{Kind: &FieldValue_Text{Text: v}}, nil
	})
	return nv
}

func GetBoolValue(v bool) *FieldValue {
	if v {
		return BoolTrueValue
	}
	return BoolFalseValue
}

var localeCache = sync.Map{}

// GetClientLocaleValue 这个不需要过期，直接用map存
func GetClientLocaleValue(v *ClientLocale) *ClientLocale {
	key := "cl_" + v.String()
	if ov, ok := localeCache.Load(key); ok {
		return ov.(*ClientLocale)
	}
	localeCache.Store(key, v)
	return v
}

func GetNumberInt(v int64) *FieldValue {
	switch v {
	case 0:
		return ZeroIntValue
	case 1:
		return OneIntValue
	case 2:
		return TwoIntValue
	case 3:
		return ThreeIntValue
	case 4:
		return FourIntValue
	case 5:
		return FiveIntValue
	case 6:
		return SixIntValue
	case 7:
		return SevenIntValue
	case 8:
		return EightIntValue
	case 9:
		return NineIntValue
	case 10:
		return TenIntValue
	}
	nv, _ := fdcache.FindOrSet(fmt.Sprintf("i_%v", v), fdcache.GetTTL(), func() (*FieldValue, error) {
		return &FieldValue{Kind: &FieldValue_NumberInt{NumberInt: v}}, nil
	})
	return nv
}

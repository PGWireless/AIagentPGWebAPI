package fieldvalue

import (
	"fmt"
	"sync"

	"github.com/pinguo-icc/field-definitions/pkg/fdcache"
)

var EmptyTextValue = TextFieldValue("")
var BoolTrueValue = BoolFieldValue(true)
var BoolFalseValue = BoolFieldValue(false)
var ZeroIntValue = NumIntFieldValue(0)
var OneIntValue = NumIntFieldValue(1)
var TwoIntValue = NumIntFieldValue(2)
var ThreeIntValue = NumIntFieldValue(3)
var FourIntValue = NumIntFieldValue(4)
var FiveIntValue = NumIntFieldValue(5)
var SixIntValue = NumIntFieldValue(6)
var SevenIntValue = NumIntFieldValue(7)
var EightIntValue = NumIntFieldValue(8)
var NineIntValue = NumIntFieldValue(9)
var TenIntValue = NumIntFieldValue(10)
var EmptyImageValue = &FieldValue{Image: &Image{}}
var EmptyFileValue = &FieldValue{File: &File{}}
var EmptyVideoValue = &FieldValue{Video: &Video{}}

func GetVideoValue(fv *FieldValue) *FieldValue {
	if fv == nil || fv.Video == nil || fv.Video.Uri == "" {
		return EmptyVideoValue
	}
	nv, _ := fdcache.FindOrSet("vu_"+fv.Video.Uri, fdcache.GetTTL(), func() (*FieldValue, error) {
		return fv, nil
	})
	return nv
}

func GetFileValue(fv *FieldValue) *FieldValue {
	if fv == nil || fv.File == nil || fv.File.Uri == "" {
		return EmptyFileValue
	}
	nv, _ := fdcache.FindOrSet("fu_"+fv.File.Uri, fdcache.GetTTL(), func() (*FieldValue, error) {
		return fv, nil
	})
	return nv
}

func GetImageValue(fv *FieldValue) *FieldValue {
	if fv == nil || fv.Image == nil || fv.Image.Uri == "" {
		return EmptyImageValue
	}
	nv, _ := fdcache.FindOrSet("iu_"+fv.Image.Uri, fdcache.GetTTL(), func() (*FieldValue, error) {
		return fv, nil
	})
	return nv
}

func GetTextValue(v string) *FieldValue {
	if v == "" {
		return EmptyTextValue
	}

	nv, _ := fdcache.FindOrSet("t_"+v, fdcache.GetTTL(), func() (*FieldValue, error) {
		return TextFieldValue(v), nil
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
		return NumIntFieldValue(v), nil
	})
	return nv
}

package pkg

import (
	"reflect"
	"strconv"

	"github.com/pinguo-icc/field-definitions/api"
	"github.com/pinguo-icc/go-base/v2/ierr"
)

var ErrLoadValue = ierr.InvalidArgument("load value failed", "load value failed")

type ValueLoader func(val interface{}) (Validator, error)

func GetValueLoader(typ interface{}) ValueLoader {
	switch tv := typ.(type) {
	case api.SystemFieldType:
		return SystemFieldLoader[tv]
	case api.CustomizedFieldType:
		return CustomizedFieldLoader[tv]
	default:
		panic("field-definition.pkg.GetValueLoader: invalid input")
	}
}

var (
	SystemFieldLoader = map[api.SystemFieldType]ValueLoader{
		api.SystemFieldType_Name: func(val interface{}) ( /* String */ Validator, error) {
			if val == nil {
				return String(""), nil
			}
			s, ok := val.(string)
			if !ok {
				return Null, ErrLoadValue
			}
			return String(s), nil
		},
		api.SystemFieldType_Summary: func(val interface{}) ( /* String */ Validator, error) {
			if val == nil {
				return String(""), nil
			}
			s, ok := val.(string)
			if !ok {
				return Null, ErrLoadValue
			}
			return String(s), nil
		},
		api.SystemFieldType_SystemText: func(val interface{}) ( /* String */ Validator, error) {
			if val == nil {
				return String(""), nil
			}
			s, ok := val.(string)
			if !ok {
				return Null, ErrLoadValue
			}
			return String(s), nil
		},
		api.SystemFieldType_ValidDuration: func(val interface{}) ( /* *ValidDuration */ Validator, error) {
			if val == nil {
				return Null, nil
			}
			if v, ok := val.(*ValidDuration); ok {
				return v, nil
			}

			newVal := new(ValidDuration)
			if err := valueConvert(val, newVal); err != nil {
				return Null, ErrLoadValue
			}

			return newVal, nil
		},
		api.SystemFieldType_Platform: func(val /* Platform */ interface{}) ( /* Platform */ Validator, error) {
			if val == nil {
				return Platform{}, nil
			}
			switch v := val.(type) {
			case string:
				return Platform([]string{v}), nil
			case []interface{}:
				s := make(Platform, 0, len(v))
				for _, vv := range v {
					if str, ok := vv.(string); ok {
						s = append(s, str)
					} else {
						return nil, ErrLoadValue
					}
				}
				return s, nil
			case []string:
				return Platform(v), nil
			case Platform:
				return v, nil
			default:
				return Null, ErrLoadValue
			}
		},
		api.SystemFieldType_Vip: func(val interface{}) ( /* *VIP */ Validator, error) {
			if val == nil { // as a pointer of bool
				return Null, nil
			}
			switch v := val.(type) {
			case bool:
				return VIP(v), nil
			case *bool:
				return VIP(*v), nil
			default:
				if i, ok := toInt64(val); ok {
					b := i != 0
					return VIP(b), nil
				}
				return Null, ErrLoadValue
			}
		},
		api.SystemFieldType_ClientVersion: func(val interface{}) ( /* *ClientVersion */ Validator, error) {
			if val == nil {
				return Null, nil
			}
			v := new(ClientVersion)
			if err := valueConvert(val, v); err != nil {
				return Null, ErrLoadValue
			}
			return v, nil
		},
		api.SystemFieldType_ClientLocale: func(val interface{}) ( /* *ClientLocale */ Validator, error) {
			if val == nil {
				return Null, nil
			}
			v := new(ClientLocale)
			if err := valueConvert(val, v); err != nil {
				return Null, ErrLoadValue
			}
			return v, nil
		},
		api.SystemFieldType_Priority: func(val interface{}) ( /* Priority */ Validator, error) {
			if val == nil {
				return Priority(0), nil
			}
			v, ok := toInt64(val)
			if !ok {
				return Null, ErrLoadValue
			}
			return Priority(v), nil
		},
		api.SystemFieldType_Parent: func(val interface{}) ( /* String */ Validator, error) {
			if val == nil {
				return Null, nil
			}
			switch v := val.(type) {
			case string:
				return String(v), nil
			default:
				return Null, ErrLoadValue
			}
		},
		api.SystemFieldType_Tag: func(val interface{}) ( /* Tag */ Validator, error) {
			if val == nil {
				return Null, nil
			}
			switch v := val.(type) {
			case []string:
				return Tag(v), nil
			case []interface{}:
				s := make(Tag, 0, len(v))
				for _, vv := range v {
					if str, ok := vv.(string); ok {
						s = append(s, str)
					} else {
						return nil, ErrLoadValue
					}
				}
				return s, nil
			default:
				return Null, ErrLoadValue
			}
		},
		api.SystemFieldType_DataType: func(val interface{}) (Validator, error) {
			if val == nil {
				return String(""), nil
			}
			s, ok := val.(string)
			if !ok {
				return Null, ErrLoadValue
			}
			return String(s), nil
		},
		api.SystemFieldType_ContentSource: func(val interface{}) (Validator, error) {
			if val == nil {
				return Null, nil
			}

			newVal := new(ContentSource)
			if err := valueConvert(val, newVal); err != nil {
				return Null, err
			}

			return newVal, nil
		},
		api.SystemFieldType_LimitNum: func(val interface{}) (Validator, error) {
			if val == nil {
				return NumberInt(0), nil
			}
			v, ok := toInt64(val)
			if !ok {
				return Null, ErrLoadValue
			}
			return NumberInt(v), nil
		},
		api.SystemFieldType_SortRule: func(val interface{}) (Validator, error) {
			if val == nil {
				return Null, nil
			}

			newVal := SortRules{}
			if err := valueConvert(val, newVal); err != nil {
				return Null, err
			}

			return newVal, nil
		},
		api.SystemFieldType_RecommendSystem: func(val interface{}) (Validator, error) {
			if val == nil {
				return Null, nil
			}

			newVal := RecommendSystem{}
			if err := valueConvert(val, newVal); err != nil {
				return Null, err
			}

			return newVal, nil
		},
	}
	CustomizedFieldLoader = map[api.CustomizedFieldType]ValueLoader{
		api.CustomizedFieldType_Text: func(val interface{}) ( /* String */ Validator, error) {
			if val == nil {
				return String(""), nil
			}
			if s, ok := val.(string); ok {
				return String(s), nil
			}
			return Null, ErrLoadValue
		},
		api.CustomizedFieldType_NumberRange: func(val interface{}) ( /* NumberRange */ Validator, error) {
			res := NumberRange{}
			if val == nil {
				return res, nil
			}
			switch v := val.(type) {
			case []float64:
				if len(v) != 2 {
					return res, ErrLoadValue
				}
				res[0], res[1] = v[0], v[1]
				return res, nil
			case []interface{}:
				if len(v) != 2 {
					return res, ErrLoadValue
				}
				for i := range v {
					vf, ok := v[i].(float64)
					if !ok {
						return res, ErrLoadValue
					}
					res[i] = vf
				}
				return res, nil
			default:
				return res, ErrLoadValue
			}
		},
		api.CustomizedFieldType_Datetime: func(val interface{}) ( /* *Datetime */ Validator, error) {
			if val == nil {
				return Null, nil
			}

			v := new(Datetime)
			if err := v.Load(val); err != nil {
				return nil, err
			}
			return v, nil
		},
		api.CustomizedFieldType_Enumeration: func(val interface{}) ( /* *Enumeration */ Validator, error) {
			v := new(Enumeration)
			if val == nil {
				return v, nil
			}

			if err := v.Load(val); err != nil {
				return Null, err
			}
			return v, nil
		},
		api.CustomizedFieldType_Image: func(val interface{}) ( /* *Image */ Validator, error) {
			if val == nil {
				return Null, nil
			}

			newVal := new(Image)
			if err := valueConvert(val, newVal); err != nil {
				return Null, err
			}
			if err := newVal.tryFillURL(); err != nil {
				return Null, err
			}
			return newVal, nil
		},
		api.CustomizedFieldType_File: func(val interface{}) ( /* *File */ Validator, error) {
			if val == nil {
				return Null, nil
			}
			newVal := new(File)
			if err := valueConvert(val, newVal); err != nil {
				return Null, err
			}
			if err := newVal.tryFillURL(); err != nil {
				return Null, err
			}
			return newVal, nil
		},
		api.CustomizedFieldType_Video: func(val interface{}) ( /* *Video */ Validator, error) {
			if val == nil {
				return Null, nil
			}
			newVal := new(Video)
			if err := valueConvert(val, newVal); err != nil {
				return Null, err
			}
			if err := newVal.tryFillURL(); err != nil {
				return Null, err
			}
			if newVal.Screenshot != nil {
				err := newVal.Screenshot.tryFillURL()
				if err != nil {
					return Null, err
				}
			}
			return newVal, nil
		},
		api.CustomizedFieldType_MaterialReference: func(val interface{}) ( /* MaterialReference */ Validator, error) {
			if val == nil {
				return Null, nil
			}
			switch v := val.(type) {
			case string:
				return MaterialReference([]string{v}), nil
			case []interface{}:
				s := make(MaterialReference, 0, len(v))
				for _, vv := range v {
					if str, ok := vv.(string); ok {
						s = append(s, str)
					} else {
						return nil, ErrLoadValue
					}
				}
				return s, nil
			case []string:
				return MaterialReference(v), nil
			case MaterialReference:
				return v, nil
			default:
				return Null, ErrLoadValue
			}
		},
		api.CustomizedFieldType_Goto: func(val interface{}) ( /* *Goto */ Validator, error) {
			newVal := new(Goto)
			if val == nil {
				return newVal, nil
			}

			if err := newVal.Load(val); err != nil {
				return Null, ErrLoadValue
			}

			return newVal, nil
		},
		api.CustomizedFieldType_Color: func(val interface{}) (Validator, error) {
			if val == nil {
				return Null, nil
			}
			switch v := val.(type) {
			case string:
				return String(v), nil
			default:
				return Null, ErrLoadValue
			}
		},
		api.CustomizedFieldType_Number: func(val interface{}) (Validator, error) {
			if val == nil {
				return Null, nil
			}
			switch v := val.(type) {
			case float64:
				return NumberFloat(v), nil
			case int64:
				return NumberInt(v), nil
			default:
				return Null, ErrLoadValue
			}
		},
	}
)

func toInt64(v interface{}) (res int64, ok bool) {
	switch val := v.(type) {
	case float64:
		return int64(val), true
	case float32:
		return int64(val), true
	case int64:
		return val, true
	case string:
		v, err := strconv.ParseInt(val, 10, 64)
		ok = err == nil
		return v, ok
	default:
		rv := reflect.ValueOf(v)
		switch rv.Kind() {
		case reflect.Int, reflect.Int8, reflect.Int32, reflect.Int64:
			return rv.Int(), true
		}
	}
	return 0, false
}

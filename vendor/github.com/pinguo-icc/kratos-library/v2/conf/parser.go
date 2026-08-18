package conf

import (
	"reflect"
	"regexp"
	"strconv"
	"strings"

	"github.com/mitchellh/mapstructure"
)

type Size int

func (s Size) Int() int {
	return int(s)
}

func (s Size) Int64() int64 {
	return int64(s)
}

// StringToSizeHookFunc 如果要使用这个decode数据类型必须使用 Size
func StringToSizeHookFunc() mapstructure.DecodeHookFunc {
	return mapstructure.DecodeHookFuncType(func(f reflect.Type, t reflect.Type, data interface{}) (interface{}, error) {
		if f.Kind() != reflect.String {
			return data, nil
		}
		if t.Kind() != reflect.TypeOf(Size(0)).Kind() {
			return data, nil
		}

		// Convert it by parsing
		return SizeParser(data.(string)), nil
	})
}

func BoolParser(s string) interface{} {
	s = strings.ToLower(s)
	switch s {
	case "yes":
		return true
	case "no":
		return false
	}
	v, err := strconv.ParseBool(s)
	if err != nil {
		panic(err)
	}
	return v
}

func SizeParser(s string) interface{} {
	reg, _ := regexp.Compile("[^0-9]")
	if !reg.MatchString(s) {
		v, err := strconv.Atoi(s)
		if err != nil {
			panic(err)
		}
		return v
	}
	matched := reg.FindAllString(s, -1)
	if len(matched) == 0 || len(matched) > 1 {
		panic("invalid size suffix")
	}
	nv := reg.ReplaceAllString(s, "")
	num, err := strconv.Atoi(nv)
	if err != nil {
		panic(err)
	}

	switch strings.ToLower(matched[0]) {
	case "k", "kb":
		num = num * 1024
	case "m", "mb":
		num = num * 1048576
	case "g", "gb":
		num = num * 1073741824
	case "t", "tb":
		num = num * 1099511627776
	default:
		panic("invalid size suffix")
	}
	return num
}

func StringToArrayHookFunc(s string) interface{} {
	if s == "" {
		return []string{}
	}

	spl := strings.Split(s, ",")
	res := []interface{}{}
	for _, v := range spl {
		res = append(res, v)
	}

	return res
}

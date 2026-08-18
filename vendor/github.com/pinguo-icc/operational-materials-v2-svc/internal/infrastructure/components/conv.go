package components

import (
	"reflect"
	"strconv"
	"strings"
)

func ToInt(v interface{}) int {
	switch val := v.(type) {
	case bool:
		if val {
			return 1
		} else {
			return 0
		}
	case float32, float64:
		// direct type conversion may cause data loss, use reflection instead
		return int(reflect.ValueOf(v).Float())
	case int, int8, int16, int32, int64:
		return int(reflect.ValueOf(v).Int())
	case uint, uint8, uint16, uint32, uint64:
		return int(reflect.ValueOf(v).Uint())
	case string:
		return str2int(val)
	case []byte:
		return str2int(string(val))
	case nil:
		return 0
	default:
		return 0
	}
}

func str2int(s string) int {
	s = strings.TrimSpace(s)
	if i64, e := strconv.ParseInt(s, 0, 0); e == nil {
		// convert int string(decimal, hexadecimal, octal)
		return int(i64)
	} else if f64, e := strconv.ParseFloat(s, 64); e == nil {
		// convert float string
		return int(f64)
	} else {
		return 0
	}
}

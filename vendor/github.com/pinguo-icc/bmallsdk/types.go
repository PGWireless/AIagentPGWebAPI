package bmallsdk

import (
	"encoding/json"
	"fmt"
	"strconv"
)

type Platforms []string

func (s *Platforms) UnmarshalJSON(body []byte) error {
	var tmp interface{}
	err := json.Unmarshal(body, &tmp)
	if err != nil {
		return err
	}
	switch tmp.(type) {
	case string:
		*s = append(*s, tmp.(string))
	case []interface{}:
		for _, v := range tmp.([]interface{}) {
			*s = append(*s, fmt.Sprintf("%v", v))
		}
	}
	return nil
}

type Number float64

func (s Number) Int64() int64 {
	return int64(s)
}

func (s Number) String() string {
	return fmt.Sprintf("%v", float64(s))
}

func (s Number) Int32() int32 {
	return int32(s)
}

func (s Number) Int() int {
	return int(s)
}

func (s Number) Float64() float64 {
	return float64(s)
}

func (s *Number) UnmarshalJSON(body []byte) error {
	var tmp interface{}
	err := json.Unmarshal(body, &tmp)
	if err != nil {
		return err
	}
	switch tmp.(type) {
	case string:
		sv := fmt.Sprintf("%s", tmp.(string))
		if sv == "" {
			*s = Number(0)
		} else {
			v, err := strconv.ParseFloat(sv, 64)
			if err != nil {
				return fmt.Errorf("json unmarshal to Number failed, %w", err)
			}
			*s = Number(v)
		}
	case float64:
		*s = Number(tmp.(float64))
	case float32:
		*s = Number(tmp.(float32))
	case int64:
		*s = Number(tmp.(int64))
	case int32:
		*s = Number(tmp.(int32))
	case int:
		*s = Number(tmp.(int))
	default:
		return fmt.Errorf("unsupport Number value %T,%v", tmp, tmp)
	}
	return nil
}

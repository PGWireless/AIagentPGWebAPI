package pkg

import "github.com/pinguo-icc/field-definitions/api"

type Fields []*api.Field

func (f Fields) Get(code string) (*api.Field, bool) {
	for _, v := range f {
		if v.Code == code {
			return v, true
		}
	}
	return nil, false
}

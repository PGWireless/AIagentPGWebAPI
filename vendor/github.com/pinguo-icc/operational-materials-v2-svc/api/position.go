package api

import "encoding/json"

func (x *Period) MarshalJSON() ([]byte, error) {
	type period struct {
		Begin int64 `json:"begin"`
		End   int64 `json:"end"`
	}

	return json.Marshal(&period{x.Begin, x.End})
}

package previewparam

import "encoding/json"

type CustomParam struct {
	Prefetch int32 `bson:"prefetch" json:"prefetch"` // 预取多少小时的数据
}

func CustomParamFromJson(cp string) (ret *CustomParam) {
	if cp == "" {
		return nil
	}
	json.Unmarshal([]byte(cp), &ret)

	return ret
}

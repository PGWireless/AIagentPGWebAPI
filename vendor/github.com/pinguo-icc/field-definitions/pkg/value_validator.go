package pkg

import (
	"encoding/json"
	"fmt"

	"github.com/pinguo-icc/field-definitions/api"
)

var supportedPlatform = []string{IOS, Android}

func RegisterSupportedPlatform(p []string) {
	supportedPlatform = p
}

func IsSupportedPlatform(v string) bool {
	for _, s := range supportedPlatform {
		if v == s {
			return true
		}
	}
	return false
}

type ValidateError struct {
	FD      *api.Field
	ErrInfo string
}

func (ve *ValidateError) Error() string {
	return fmt.Sprintf("字段 %s [code:%s] 未通过检验: %s", ve.FD.Name, ve.FD.Code, ve.ErrInfo)
}

// ValidatorV2
// 旧验证器不能验证字段本上的配置，V2版本必须传上字段表的配置信息
type ValidatorV2 interface {
	ValidateV2(cfg *api.FieldsDefinition_Configs, f *api.Field) *ValidateError
}

type Validator interface {
	Validate(fd *api.Field) *ValidateError
}

func valueConvert(from, to interface{}) (err error) {
	fromBuf, ok := from.([]byte)
	if !ok {
		fromBuf, err = json.Marshal(from)
		if err != nil {
			return err
		}
	}

	return json.Unmarshal(fromBuf, to)
}

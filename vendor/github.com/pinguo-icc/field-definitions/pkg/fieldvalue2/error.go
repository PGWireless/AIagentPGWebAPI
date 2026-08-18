package fieldvalue2

import (
	"fmt"

	"github.com/pinguo-icc/go-base/v2/ierr"
)

func InvalidArgumentWithMessage(msg string) error {
	return ierr.InvalidArgument(msg, msg)
}

var (
	InvalidFieldValue = func(code string, msg string) error {
		return InvalidArgumentWithMessage(fmt.Sprintf("字段code=%s %s", code, msg))
	}
	InvalidFieldValueType = func(code string, typ string) error {
		return InvalidArgumentWithMessage(fmt.Sprintf("字段code=%s的数据类型需%s类型", code, typ))
	}
	RequiredFieldValue = func(code string) error {
		return InvalidArgumentWithMessage(fmt.Sprintf("字段code=%s为必填项", code))
	}
)

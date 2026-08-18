package ierr

import (
	"encoding/json"
	"net/http"
	"runtime"
	"strconv"
	"strings"
)

const (
	// 450是未定义状态码的(https://www.iana.org/assignments/http-status-codes/http-status-codes.xhtml)
	// 表示客户端需要特殊处理响应体中的code字段
	CustomizeCode = 450
	MaxCode       = 1000

	// 调用方友好的提示用户重试
	PromptUserRetryCode = 14490
	// 调用方根据重试间隔时间自动进行重试
	AutomaticRetryCode = 14500
)

var (
	ErrInvalidArgument = NewWarn(http.StatusBadRequest, "invalid argument", "invalid argument")
	ErrLoginRequired   = NewWarn(http.StatusForbidden, "login required", "login required")
	ErrNotfound        = NewWarn(http.StatusNotFound, "not found", "not found")
	ErrInternalServer  = NewError(http.StatusInternalServerError, "internal error", "internal error")
	ErrPromptUserRetry = NewWarn(PromptUserRetryCode, "prompt user retry", "prompt user retry")
)
var (
	InvalidArgument = func(reason string, message ...string) error {
		msg := "invalid argument"
		if len(message) > 0 {
			msg = strings.Join(message, "\n")
		}

		return NewWarn(http.StatusBadRequest, msg, reason)
	}
	LoginRequired = func(reason string, message ...string) error {
		msg := "login required"
		if len(message) > 0 {
			msg = strings.Join(message, "\n")
		}

		return NewWarn(http.StatusForbidden, msg, reason)
	}
	Notfound = func(reason string, message ...string) error {
		msg := "not found"
		if len(message) > 0 {
			msg = strings.Join(message, "\n")
		}

		return NewWarn(http.StatusNotFound, msg, reason)
	}
	InternalServer = func(reason string, message ...string) error {
		msg := "internal error"
		if len(message) > 0 {
			msg = strings.Join(message, "\n")
		}

		return NewError(http.StatusInternalServerError, msg, reason)
	}
	PromptUserRetry = func(reason string, message ...string) error {
		msg := "prompt user retry"
		if len(message) > 0 {
			msg = strings.Join(message, "\n")
		}

		return NewWarn(PromptUserRetryCode, msg, reason)
	}
	AutomaticRetry = func(interval int64, reason string, message ...string) error {
		msg := "automatic retry"
		if len(message) > 0 {
			msg = strings.Join(message, "\n")
		}

		err := NewWarn(AutomaticRetryCode, msg, reason)
		if ie, ok := FromError(err); ok {
			ie.RetryInterval = interval

			return ie
		}

		return err
	}
)

type IError struct {
	Code          int    // 状态码
	SubCode       int    // 子状态码
	Message       string // 错误消息 一般返回给相关方
	Reason        string // 错误原因 一般做日志记录
	Level         Level  // 错误等级
	RetryInterval int64  // 重试间隔时间（单位：ms（毫秒））
}

func (e *IError) Error() string {
	data := map[string]interface{}{
		"code":    e.Code,
		"subCode": e.SubCode,
		"message": e.Message,
		"reason":  e.Reason,
		"rank":    "level." + e.Level.String(),
	}
	body, _ := json.Marshal(data)
	return string(body)
}
func newIError(code int, message string, reason string, level Level, stackCount int) error {
	subCode := code
	if code > MaxCode {
		subCode = code
		code = CustomizeCode
	}
	if reason == "" {
		reason = message
	}

	ie := &IError{
		Code:    code,
		SubCode: subCode,
		Message: message,
		Reason:  reason,
		Level:   level,
	}

	if stackCount > 0 {
		ie.Reason = ie.Reason + "(" + buildCallerStack(2, stackCount) + ")"
	}

	return ie
}

func buildCallerStack(skip, count int) string {
	var sb strings.Builder
	var pcs [2]uintptr
	numStack := runtime.Callers(2+skip, pcs[:])
	if numStack > count {
		numStack = count
	}
	for i := 0; i < numStack; i += 1 {
		function := runtime.FuncForPC(pcs[i])
		if function == nil {
			break
		}
		filename, line := function.FileLine(pcs[i])
		sb.WriteString(filename + " " + strconv.Itoa(line) + " \n ")
	}
	return sb.String()
}

func New(code int, message string, reason string, level Level, stackCount int) error {
	return newIError(code, message, reason, level, stackCount)
}

func NewDebug(code int, message string, reason string) error {
	return newIError(code, message, reason, LevelDebug, 0)
}
func NewInfo(code int, message string, reason string) error {
	return newIError(code, message, reason, LevelInfo, 0)
}
func NewWarn(code int, message string, reason string) error {
	return newIError(code, message, reason, LevelWarn, 0)
}
func NewError(code int, message string, reason string) error {
	return newIError(code, message, reason, LevelError, 3)
}
func NewFatal(code int, message string, reason string) error {
	return newIError(code, message, reason, LevelFatal, 3)
}

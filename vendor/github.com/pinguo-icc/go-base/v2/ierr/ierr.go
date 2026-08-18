package ierr

import (
	"fmt"

	"github.com/go-kratos/kratos/v2/log"
)

func SprintError(logger log.Logger, err error, format string, args ...interface{}) {
	if err == nil {
		return
	}
	e, ok := FromError(err)
	msg := fmt.Sprintf(format, args...)
	var logErr error
	if !ok {
		logErr = logger.Log(log.LevelError, "msg", msg, "err", err.Error())
	} else {
		switch e.Level {
		case LevelInfo:
			logErr = logger.Log(log.LevelInfo, "msg", msg, "err", err.Error())
		case LevelWarn:
			logErr = logger.Log(log.LevelWarn, "msg", msg, "err", err.Error())
		case LevelError:
			logErr = logger.Log(log.LevelError, "msg", msg, "err", err.Error())
		case LevelFatal:
			logErr = logger.Log(log.LevelFatal, "msg", msg, "err", err.Error())
		case LevelDebug:
			logErr = logger.Log(log.LevelDebug, "msg", msg, "err", err.Error())
		}
	}
	if logErr != nil {
		_ = logger.Log(log.LevelWarn, "ierr-sprint-error-msg", logErr.Error())
	}
}

func PrintError(logger log.Logger, err error) {
	SprintError(logger, err, "%s", err)
}

// GetRetryInterval 获取重试间隔时间
func GetRetryInterval(err error) int64 {
	ie, ok := FromError(err)
	if !ok {
		return 0
	}

	return ie.RetryInterval
}

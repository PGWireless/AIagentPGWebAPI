package event

import (
	"context"
	"fmt"
	"runtime"

	"github.com/go-kratos/kratos/v2/log"
)

type ScheduleHandler func(ctx context.Context, topic string) error

type ReceiveSyncScheduler interface {
	Schedule(ctx context.Context, topic string, handlerCount int, handler ScheduleHandler)
}

type receiveSyncScheduler struct {
	logger log.Logger
}

func NewKafkaReceiveScheduler(logger log.Logger) ReceiveSyncScheduler {
	return &receiveSyncScheduler{logger: logger}
}

func (s *receiveSyncScheduler) Schedule(ctx context.Context, topic string, handlerCount int, handler ScheduleHandler) {
	logger := log.WithContext(ctx, s.logger)
	handlerChan := make(chan struct{}, handlerCount)
	for {
		select {
		case <-ctx.Done():
			logger.Log(log.LevelError, "method", "Schedule", "msg", "Schedule stop for context done")
			break
		default:
		}
		handlerChan <- struct{}{}
		go func() {
			defer func() {
				if err := recover(); err != nil {
					buf := make([]byte, 4096)
					n := runtime.Stack(buf, false)
					stackInfo := string(buf[:n])
					logger.Log(log.LevelError, "method", "Schedule.recover", "topic", topic, "err", fmt.Sprintf("%+v", err), "stackInfo", stackInfo)
				}
				<-handlerChan
			}()
			if err := handler(ctx, topic); err != nil {
				logger.Log(log.LevelError, "method", "Schedule.handler", "topic", topic, "err", fmt.Sprintf("%+v", err))
			}
		}()
	}
}

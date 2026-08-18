package event

import (
	"errors"
)

var (
	ErrNoRetryWithDeadLetterQueue    = errors.New("不重试且进入死信队列")
	ErrNoRetryWithoutDeadLetterQueue = errors.New("不重试且不进入死信队列")
)

func NewSkipErr() error {
	return SkipErr{}
}

type SkipErr struct {
}

// Error implement error interface
func (p SkipErr) Error() string {
	return "skip err"
}

func IsSkipErr(err error) bool {
	return errors.Is(err, SkipErr{})
}

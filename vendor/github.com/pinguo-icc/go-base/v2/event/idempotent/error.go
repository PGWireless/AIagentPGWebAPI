package idempotent

import (
	"errors"
	"fmt"
)

var (
	ProcessedErr = fmt.Errorf("processed err")
)

func IsProcessedErr(err error) bool {
	return errors.Is(err, ProcessedErr)
}

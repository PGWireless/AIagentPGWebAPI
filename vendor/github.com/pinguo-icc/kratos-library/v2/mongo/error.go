package mongo

import (
	"fmt"

	"go.mongodb.org/mongo-driver/mongo"
)

func IsNoDocumentsErr(err error) bool {
	return err == mongo.ErrNoDocuments
}

const (
	MaxPageSize     = 1000
	DefaultPage     = 1
	DefaultPageSize = 20
)

var ErrPageSizeOverLimit = fmt.Errorf("分页大小不能超过%d条", MaxPageSize)

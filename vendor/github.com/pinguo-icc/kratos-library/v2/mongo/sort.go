package mongo

import (
	"strings"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// Sort 搜索排序选项
//  ["fieldName_1", "-fieldName_2"] 将按照 fieldName_1 升序，fieldName_2 降序
type Sort []string

func NewSort(s string) Sort {
	if len(s) > 0 {
		return strings.Split(s, ",")
	}
	return nil
}

func (s Sort) Options() *options.FindOptions {
	if len(s) > 0 {
		return options.Find().SetSort(s.D())
	}
	return nil
}

func (s Sort) D() bson.D {
	doc := make(bson.D, len(s))
	for i := range s {
		if strings.HasPrefix(s[i], "-") {
			doc[i] = bson.E{Key: s[i][1:], Value: -1}
		} else {
			doc[i] = bson.E{Key: s[i], Value: 1}
		}
	}

	return doc
}

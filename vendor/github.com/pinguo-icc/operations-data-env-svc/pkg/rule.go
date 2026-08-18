package pkg

import (
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

const RuleFieldName = "_rule"
const RuleFieldIgnoreOplog = "ignoreOplog" // 不能任意修改，和Rule.IgnoreOplog bson 字段对应

func IgnoreOplog(fieldPathPrefix string, u primitive.M) {
	field := RuleFieldName
	if fieldPathPrefix != "" {
		field = strings.TrimSuffix(fieldPathPrefix, ".") + "." + field
	}

	u[field] = NewRule().SetIgnoreOplog(time.Now())
}

type Rule struct {
	IgnoreOplog primitive.Timestamp `bson:"ignoreOplog,omitempty"` // 忽略oplog
}

func NewRule() *Rule {
	return &Rule{}
}

// 忽略oplog
func (r *Rule) SetIgnoreOplog(v time.Time) *Rule {
	// 当前秒内的毫秒数
	milliseconds := v.Nanosecond() / int(time.Millisecond)
	r.IgnoreOplog = primitive.Timestamp{T: uint32(v.Unix()), I: uint32(milliseconds)}

	return r
}

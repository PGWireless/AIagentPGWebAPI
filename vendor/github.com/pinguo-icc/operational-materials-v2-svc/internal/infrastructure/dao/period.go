package dao

import (
	"time"

	"github.com/pinguo-icc/kratos-library/v2/mongo/op"
)

type Period struct {
	Begin time.Time `bson:"begin,omitempty"`
	End   time.Time `bson:"end,omitempty"`
}

func PeriodFromInt(start, end int64) *Period {
	r := &Period{}
	if start >= 0 {
		r.Begin = time.Unix(start, 0)
	}
	if end >= 0 {
		r.End = time.Unix(end, 0)
	}

	return r
}

func (p Period) Unix() (start, end int64) {
	if !p.Begin.IsZero() {
		start = p.Begin.Unix()
	}
	if !p.End.IsZero() {
		end = p.End.Unix()
	}

	return
}

// IsActive 给定时间下是否可用。仅判断结束时间
func (p Period) IsActive(t time.Time) bool {
	if p.End.IsZero() || p.End.Unix() == 0 {
		return true
	}

	return p.End.After(t)
}

func (p *Period) cond() A {
	if p == nil || p.Begin.IsZero() || p.End.IsZero() {
		return nil
	}

	return A{
		M{"begin": op.Lte(p.End)},
		M{"$or": A{
			M{"end": op.Exists(false)},
			M{"end": op.Gte(p.Begin)},
		}},
	}
}

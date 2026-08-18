package fieldvalue2

import (
	"net/http"

	"github.com/pinguo-icc/go-base/v2/ierr"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

const (
	ContentSourceTagTypeContent = "contentTag"
	ContentSourceTagTypeUser    = "userTag"
)

const (
	ContentSourceConditionIn    = "in"
	ContentSourceConditionAllIn = "allin"
	ContentSourceConditionEqual = "equal"
	ContentSourceConditionNotIn = "notin"
)

const (
	ContentSourceTypeAll = "all"
	ContentSourceTypeTag = "tag"
)

var OpsToMongo = map[string]string{
	ContentSourceConditionIn:    "$in",
	ContentSourceConditionAllIn: "$all",
	ContentSourceConditionEqual: "",
	ContentSourceConditionNotIn: "$nin",
}

const (
	ContentSourcePropertyTypeSystem = "system"
	ContentSourcePropertyTypeCustom = "custom"
)

type ToFieldI func(v *ContentSource_Property) string
type FilterI func(v *ContentSource_Property) bool

func (x *ContentSource) GetUserTagCond(ToFieldF ToFieldI) (primitive.A, error) {
	return x.getCond(ToFieldF, func(v *ContentSource_Property) bool {
		return v.Type != ContentSourceTagTypeUser
	})
}

func (x *ContentSource) GetContentCond(ToFieldF ToFieldI) (primitive.A, error) {
	return x.getCond(ToFieldF, func(v *ContentSource_Property) bool {
		return v.Type == ContentSourceTagTypeUser
	})
}

func (x *ContentSource) getCond(ToFieldF ToFieldI, filter FilterI) (primitive.A, error) {
	if x.Type == ContentSourceTypeAll {
		return nil, nil
	}

	conds := primitive.A{}
	for _, v := range x.Properties {
		if filter(v) {
			continue
		}

		field := v.Code
		if ToFieldF != nil {
			field = ToFieldF(v)
		}

		if field == "" {
			msg := "not defined Code:" + v.Code
			return nil, ierr.NewWarn(http.StatusBadRequest, msg, msg)
		}

		op, has := OpsToMongo[v.Op]
		if !has {
			msg := "not defined op:" + v.Op
			return nil, ierr.NewWarn(http.StatusBadRequest, msg, msg)
		}

		condM := primitive.M{}

		if op == "" {
			condM[field] = v.Value
		} else {
			condM[field] = primitive.M{op: v.Value}
		}

		conds = append(conds, condM)
	}

	return conds, nil
}

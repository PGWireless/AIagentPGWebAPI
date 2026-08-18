package fieldvalue2

import (
	"net/http"
	"strings"

	"github.com/pinguo-icc/go-base/v2/ierr"
)

const (
	SortRuleTypeField     = "field"
	SortRuleTypeStatistic = "statistics"
)

type SortToFieldI func(v *SortRule) string

func (x *SortRule) ModeToMongo(mode int32) string {
	SortModeToMongo := map[int32]string{
		1: "-",
		2: "",
	}

	return SortModeToMongo[mode]
}

func (x *SortRule) GetMongoSort(toFieldFunc SortToFieldI) (string, error) {
	field := x.StatisticID
	if toFieldFunc != nil {
		field = toFieldFunc(x)
	}

	if field == "" {
		msg := "not defined code:" + x.StatisticID
		return "", ierr.NewWarn(http.StatusBadRequest, msg, msg)
	}

	return x.ModeToMongo(int32(x.Mode)) + field, nil
}

func GetMongoSortStr(ss []*SortRule, toFieldFunc SortToFieldI) (string, error) {
	if len(ss) == 0 {
		return "", nil
	}

	sStr := make([]string, 0, len(ss))
	for _, v := range ss {
		sortStr, err := v.GetMongoSort(toFieldFunc)
		if err != nil {
			return "", err
		}

		sStr = append(sStr, sortStr)
	}

	return strings.Join(sStr, ","), nil
}

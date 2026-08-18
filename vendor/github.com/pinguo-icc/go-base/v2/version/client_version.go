package version

import "go.mongodb.org/mongo-driver/bson"

type ClientVersion struct {
	Min         SemVer   `json:"min" bson:"min"`
	Max         SemVer   `json:"max" bson:"max"`
	Unsupported []SemVer `json:"unsupported" bson:"unsupported"`
}

func NewClientVersion(min, max SemVer, unsupported []SemVer) *ClientVersion {
	if min != 0 && max != 0 && min > max {
		i, j := max, min
		min, max = i, j
	}
	return &ClientVersion{
		Min:         min,
		Max:         max,
		Unsupported: unsupported,
	}
}

func NewClientVersionFromString(min, max string, unsupported []string) (*ClientVersion, error) {
	s := []string{min, max}
	s = append(s, unsupported...)

	res := make([]SemVer, len(s))

	for i := range s {
		if s[i] == "" {
			res[i] = 0
		} else {
			t, err := Parse(s[i])
			if err != nil {
				return nil, err
			}
			res[i] = t
		}
	}

	if res[0] != 0 && res[1] != 0 && res[0] > res[1] {
		i, j := res[1], res[0]
		res[0], res[1] = i, j
	}

	return &ClientVersion{
		Min:         res[0],
		Max:         res[1],
		Unsupported: res[2:],
	}, nil
}

func (c ClientVersion) CanUse(version SemVer) bool {
	if (c.Min > 0 && version < c.Min) || (c.Max > 0 && version > c.Max) {
		return false
	}

	for _, v := range c.Unsupported {
		if v == version {
			return false
		}
	}

	return true
}

// MongoFilter 生成 MongoDB 查询条件
func (c ClientVersion) MongoFilter(field string, val SemVer) bson.A {
	min, max, unsupported := field+".min", field+".max", field+".unsupported"
	return bson.A{
		bson.M{field: bson.M{"$exists": 1}},
		bson.M{"$or": bson.A{
			bson.M{min: 0},
			bson.M{min: bson.M{"$lte": val}},
		}},
		bson.M{"$or": bson.A{
			bson.M{max: 0},
			bson.M{max: bson.M{"$gte": val}},
		}},
		bson.M{unsupported: bson.M{"$nin": bson.A{val}}},
	}
}

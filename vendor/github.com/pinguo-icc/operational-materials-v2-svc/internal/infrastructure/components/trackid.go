package components

import (
	"hash/fnv"
	"strconv"
	"strings"
)

func GenerateTrackID(ids []string) string {
	h := fnv.New64a()
	h.Write([]byte(strings.Join(ids, "")))
	d := int64(h.Sum64())

	return strconv.FormatInt(d, 10)
}

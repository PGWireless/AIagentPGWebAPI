package fdcache

import (
	"sync"
	"time"

	"k8s.io/apimachinery/pkg/util/rand"
)

var ttl int64 = 120

func SetTTL(sec int64) {
	ttl = sec
}

func GetTTL() int64 {
	return ttl
}

var mc = &sync.Map{}
var mct = &sync.Map{}

// 暂时用map, 没用统一cache接口，减少反射
func init() {
	go func() {
		for {
			now := time.Now().Unix()
			mct.Range(func(key, value any) bool {
				t := value.(int64)
				if t > 0 && t < now {
					mc.Delete(key)
					mct.Delete(key)
				}
				return true
			})
			time.Sleep(time.Second * 5)
		}
	}()
}

func FindOrSet[T any](key string, ttl int64, fn func() (T, error)) (T, error) {
	if v, ok := mc.Load(key); ok {
		return v.(T), nil
	}
	rs, err := fn()
	if err != nil {
		return rs, err
	}
	mc.Store(key, rs)
	if ttl > 10 {
		ttl = time.Now().Unix() + ttl + rand.Int63nRange(0, ttl/3)
	} else if ttl > 0 {
		ttl = time.Now().Unix() + ttl
	}
	mct.Store(key, ttl)
	return rs, nil
}

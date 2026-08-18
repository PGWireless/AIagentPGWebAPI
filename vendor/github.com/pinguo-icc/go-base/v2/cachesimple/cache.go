package cachesimple

import (
	"context"
	"time"

	klog "github.com/go-kratos/kratos/v2/log"
)

const (
	DefaultRefreshTimerDu  = time.Second * 30
	DefaultRefreshInterval = time.Millisecond * 10
	DefaultPageSize        = 10
)

type Groupable interface {
	Group() string
}

func GroupKeys[T any](keyLength int, fn func(i int) Groupable) map[string][]T {
	groups := make(map[string][]T)
	for i := 0; i < keyLength; i++ {
		item := fn(i)
		if _, ok := groups[item.Group()]; !ok {
			groups[item.Group()] = make([]T, 0)
		}
		groups[item.Group()] = append(groups[item.Group()], item.(T))
	}
	return groups
}

type Cache[KT any, T any] interface {
	Set(key KT, value T) error
	Get(key KT) (T, error)
	Delete(key KT) error
	Purge()
	Keys() []KT
}
type AutoRefreshCache[KT, T any] interface {
	Cache[KT, T]
	autoRefresh()
}

type options[KT, T any] struct {
	refresher       func(ctx context.Context, c []KT, del func(KT) error, set func(KT, T) error) error
	refreshTimerDu  time.Duration // 刷新缓存时间间隔
	refreshInterval time.Duration // refresh 刷新间隔时间
	logLevel        klog.Level
	pageSize        int    // 批量更新时单页大小
	identifier      string // 标识符，用于查日志
	autoRefresh     bool   // 是否开启定时更新功能
	allowPointerKey bool   // 使用指针变量做Key的时候是比较地址
}

type Option[KT, T any] func(*options[KT, T])

func WithRefreshTimerDu[KT, T any](du time.Duration) Option[KT, T] {
	return func(o *options[KT, T]) {
		o.refreshTimerDu = du
	}
}

func WithRefreshInterval[KT, T any](du time.Duration) Option[KT, T] {
	return func(o *options[KT, T]) {
		o.refreshInterval = du
	}
}

func WithAllowPointer[KT, T any](v bool) Option[KT, T] {
	return func(o *options[KT, T]) {
		o.allowPointerKey = v
	}
}

func WithRefresher[KT, T any](f func(ctx context.Context, c []KT, del func(KT) error, set func(KT, T) error) error) Option[KT, T] {
	return func(o *options[KT, T]) {
		o.refresher = f
	}
}

func WithLogLevel[KT, T any](level klog.Level) Option[KT, T] {
	return func(o *options[KT, T]) {
		o.logLevel = level
	}
}

func WithLogLevelStr[KT, T any](levelStr string) Option[KT, T] {
	return func(o *options[KT, T]) {
		level := klog.LevelDebug
		switch levelStr {
		case "debug":
			level = klog.LevelDebug
		case "info":
			level = klog.LevelInfo
		case "warn":
			level = klog.LevelInfo
		case "error":
			level = klog.LevelError
		default:
			level = klog.LevelDebug
		}
		o.logLevel = level
	}
}

func WithPageSize[KT, T any](pageSize int) Option[KT, T] {
	return func(o *options[KT, T]) {
		o.pageSize = pageSize
	}
}

func WithIdentifier[KT, T any](identifier string) Option[KT, T] {
	return func(o *options[KT, T]) {
		o.identifier = identifier
	}
}

// 是否开启定时更新功能
func WithAutoRefresh[KT, T any](autoRefresh bool) Option[KT, T] {
	return func(o *options[KT, T]) {
		o.autoRefresh = autoRefresh
	}
}

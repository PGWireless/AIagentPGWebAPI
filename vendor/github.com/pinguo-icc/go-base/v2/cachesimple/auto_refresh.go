package cachesimple

import (
	"context"
	"fmt"
	"reflect"
	"runtime/debug"
	"sync"
	"time"

	klog "github.com/go-kratos/kratos/v2/log"
)

type SimpleAutoRefreshOption[KT, T any] func(*simpleAutoRefreshOptions[KT, T])

type simpleAutoRefreshOptions[KT, T any] struct {
	common *options[KT, T]
	o      []Option[KT, T]
}

func WithCommonOption[KT, T any](opts ...Option[KT, T]) SimpleAutoRefreshOption[KT, T] {
	return func(aro *simpleAutoRefreshOptions[KT, T]) {
		aro.o = append(aro.o, opts...)
	}
}

type SimpleAutoRefreshCache[KT, T any] struct {
	once   sync.Once
	m      sync.Map
	logger *klog.Helper
	opts   *simpleAutoRefreshOptions[KT, T]
}

func NewSimpleAutoRefreshCache[KT, T any](logger klog.Logger, opts ...SimpleAutoRefreshOption[KT, T]) (AutoRefreshCache[KT, T], error) {
	opt := &simpleAutoRefreshOptions[KT, T]{
		common: &options[KT, T]{
			refresher:       nil,
			refreshTimerDu:  DefaultRefreshTimerDu,
			refreshInterval: DefaultRefreshInterval,
			logLevel:        klog.LevelDebug,
			identifier:      "cache",
			pageSize:        DefaultPageSize,
			autoRefresh:     true,
			allowPointerKey: false,
		},
	}
	for _, o := range opts {
		o(opt)
	}
	for _, o := range opt.o {
		o(opt.common)
	}

	if opt.common.refreshTimerDu == 0 {
		opt.common.refreshTimerDu = DefaultRefreshTimerDu
	}
	if opt.common.pageSize == 0 {
		opt.common.pageSize = DefaultPageSize
	}

	lh := klog.NewHelper(klog.NewFilter(
		logger,
		klog.FilterLevel(opt.common.logLevel),
	)).WithContext(context.Background())
	s := &SimpleAutoRefreshCache[KT, T]{
		once:   sync.Once{},
		m:      sync.Map{},
		logger: lh,
		opts:   opt,
	}

	if !s.opts.common.allowPointerKey {
		var tmp KT
		if reflect.ValueOf(tmp).Kind() == reflect.Pointer {
			return nil, fmt.Errorf("key can not be pointer")
		}
	}

	go s.autoRefresh()
	return s, nil
}

func (s *SimpleAutoRefreshCache[KT, T]) Set(key KT, value T) error {
	s.m.Store(key, value)
	return nil
}

func (s *SimpleAutoRefreshCache[KT, T]) Get(key KT) (value T, err error) {
	if v, ok := s.m.Load(key); ok {
		value = v.(T)
	}
	return
}

func (s *SimpleAutoRefreshCache[KT, T]) Delete(key KT) error {
	s.m.Delete(key)
	return nil
}

func (s *SimpleAutoRefreshCache[KT, T]) Purge() {
	for _, k := range s.Keys() {
		s.m.Delete(k)
	}
	s.logger.Log(klog.LevelDebug, "AutoRefresh.Purge."+s.getIdentifier(), "ok")
}

func (s *SimpleAutoRefreshCache[KT, T]) Keys() []KT {
	var keys = make([]KT, 0)
	s.m.Range(func(key, value any) bool {
		keys = append(keys, key.(KT))
		return true
	})
	return keys
}

func (s *SimpleAutoRefreshCache[KT, T]) autoRefresh() {
	ctx := context.Background()
	defer func() {
		if err := recover(); err != nil {
			s.logger.Log(klog.LevelError, "AutoRefresh.panic."+s.getIdentifier(), string(debug.Stack()))
		}
	}()
	if !s.opts.common.autoRefresh {
		s.logger.Log(klog.LevelInfo, "AutoRefresh."+s.getIdentifier(), "close")
		return
	}
	s.logger.Log(klog.LevelInfo, "AutoRefresh."+s.getIdentifier(), "start")
	if s.opts.common.refresher == nil {
		s.logger.Log(klog.LevelInfo, "AutoRefresh."+s.getIdentifier(), "refresher is nil. can't auto refresh.")
		return
	}
	timerDuration := s.opts.common.refreshTimerDu
	sleepDuration := s.opts.common.refreshInterval
	refreshTimer := time.NewTimer(timerDuration)

	refresh := func() {
		defer func() {
			if err := recover(); err != nil {
				s.logger.Log(klog.LevelError, "AutoRefresh.timer.panic."+s.getIdentifier(), string(debug.Stack()))
			}
		}()
		keys := make([]KT, 0)
		s.m.Range(func(key, value any) bool {
			keys = append(keys, key.(KT))
			if len(keys) == s.opts.common.pageSize {
				err := s.opts.common.refresher(ctx, keys, s.Delete, s.Set)
				if err != nil {
					s.logger.Log(klog.LevelError, "error AutoRefresh."+s.getIdentifier(), err.Error())
				}
				time.Sleep(sleepDuration)
				keys = []KT{}
			}
			return true
		})
		if len(keys) > 0 {
			err := s.opts.common.refresher(ctx, keys, s.Delete, s.Set)
			if err != nil {
				s.logger.Log(klog.LevelError, "error AutoRefresh."+s.getIdentifier(), err.Error())
			}
		}
		s.logger.Log(klog.LevelInfo, "AutoRefresh."+s.getIdentifier(), "Processing", "refresh", timerDuration, "interval", sleepDuration)
	}
	s.once.Do(func() {
		for range refreshTimer.C {
			refresh()
			refreshTimer.Reset(timerDuration)
		}
	})
}

func (s *SimpleAutoRefreshCache[KT, T]) getIdentifier() string {
	return s.opts.common.identifier
}

package idempotent

import (
	"context"
	"errors"

	"github.com/dgraph-io/ristretto"
)

const storageNameMemory = "memory"

func init() {
	storages[storageNameMemory] = &Memory{}
}

type Memory struct {
	config *MemoryConfig
	cache  *ristretto.Cache
}

func (m *Memory) Init(v any) error {
	conf := v.(*MemoryConfig)
	m.config = conf
	config := &ristretto.Config{
		NumCounters: conf.NumCounters,
		MaxCost:     conf.MaxCost,
		BufferItems: conf.BufferItems,
		Metrics:     conf.Metrics,
	}

	var err error
	m.cache, err = ristretto.NewCache(config)

	return err
}

func (m *Memory) CheckAndMack(ctx context.Context, key string) error {
	_, hit := m.cache.Get(key)
	if hit {
		return ProcessedErr
	}

	if !m.cache.SetWithTTL(key, false, 0, m.config.TTL) {
		return errors.New("CheckAndMack.SetWithTTL false key:" + key)
	}

	return nil
}

func (m *Memory) Done(ctx context.Context, key string) error {
	if !m.cache.SetWithTTL(key, true, 0, m.config.TTL) {
		return errors.New("Done.SetWithTTL false key:" + key)
	}

	return nil
}

func (m *Memory) Del(ctx context.Context, key string) error {
	m.cache.Del(key)

	return nil
}

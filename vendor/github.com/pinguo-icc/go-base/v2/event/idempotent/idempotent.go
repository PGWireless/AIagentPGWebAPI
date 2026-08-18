package idempotent

import (
	"context"
	"errors"
	"reflect"
	"strings"
)

type Storage interface {
	CheckAndMack(ctx context.Context, key string) error
	Done(ctx context.Context, key string) error
	Del(ctx context.Context, key string) error
	Init(conf interface{}) error
}

// 存储集
var storages = make(map[string]Storage)

func selectStorage(conf *Config) (Storage, error) {
	if conf == nil {
		return nil, errors.New("not found config")
	}

	rvConf := reflect.ValueOf(conf)
	if rvConf.Kind() != reflect.Ptr {
		return nil, errors.New("config is not ptr")
	}
	rvConf = rvConf.Elem()
	for k, v := range storages {
		name := strings.Title(k)
		rvvConf := rvConf.FieldByName(name)
		if rvvConf.IsZero() {
			continue
		}

		err := v.Init(rvvConf.Interface())

		return v, err
	}

	return nil, errors.New("not found storage")
}

func New(conf *Config) (*Idempotent, error) {
	storage, err := selectStorage(conf)
	if err != nil {
		return nil, nil
	}

	return &Idempotent{storage: storage}, nil
}

type Idempotent struct {
	storage Storage
	err     error
}

// CheckAndMack 检查是否处理过，且自动标记
func (i *Idempotent) CheckAndMack(ctx context.Context, key string) error {
	return i.storage.CheckAndMack(ctx, key)
}

// Done 标记完成请求
func (i *Idempotent) Done(ctx context.Context, key string) error {
	return i.storage.Done(ctx, key)
}

// Del 标记完成请求
func (i *Idempotent) Del(ctx context.Context, key string) error {
	return i.storage.Del(ctx, key)
}

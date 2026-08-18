package mongo

import (
	"context"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.mongodb.org/mongo-driver/mongo/readpref"
)

var lockError = func(key string) error {
	return fmt.Errorf("get lock '%s' failed", key)
}

type Locker interface {
	Lock(ctx context.Context, key string, timeout time.Duration) (bool, error)
	Release(ctx context.Context, key string) error
	Clean(ctx context.Context, timeout int64) error
}

type LockOption func(lockOptions *lockOptions)

type lockOptions struct {
	col           *mongo.Collection
	retryDuration time.Duration
}

func LockCollectionOption(db *mongo.Database, tableName string) LockOption {
	return func(lockOptions *lockOptions) {
		opts := options.Collection().SetReadPreference(readpref.Primary())
		col := db.Collection(tableName, opts)
		lockOptions.col = col
	}
}

func RetryDurationOption(duration time.Duration) LockOption {
	return func(lockOptions *lockOptions) {
		lockOptions.retryDuration = duration
	}
}

func NewLocker(opts ...LockOption) (Locker, error) {
	lockOptions := &lockOptions{}
	for _, opt := range opts {
		opt(lockOptions)
	}
	if lockOptions.col == nil {
		return nil, fmt.Errorf("mongo locker col can not be null")
	}
	ins := &locker{
		lockOptions: lockOptions,
	}
	return ins, nil
}

type locker struct {
	lockOptions *lockOptions
}

func (s *locker) Clean(ctx context.Context, timeout int64) error {
	_, err := s.lockOptions.col.DeleteMany(ctx, primitive.M{
		"createdAt": primitive.M{
			"$lt": time.Now().Unix() - timeout,
		},
	})
	return err
}

func (s *locker) Lock(ctx context.Context, key string, timeout time.Duration) (bool, error) {
	end := time.Now().Add(timeout)
	du := time.Until(end)
	if du > (time.Second * 60) {
		return false, fmt.Errorf("timeout should less than 60s")
	}
	for {
		v, err := s.lock(ctx, key)
		if err != nil {
			return false, err
		}
		if v {
			return true, nil
		}
		du := time.Until(end)
		if du > 0 {
			du := time.Second
			if s.lockOptions.retryDuration > 0 {
				du = s.lockOptions.retryDuration
			}
			time.Sleep(du)
		} else {
			break
		}
	}
	return false, lockError(key)
}

func (s *locker) lock(ctx context.Context, key string) (bool, error) {
	_, err := s.lockOptions.col.InsertOne(ctx, primitive.M{
		"_id":       key,
		"createdAt": time.Now().Unix(),
	})

	if err != nil {
		if mongo.IsDuplicateKeyError(err) {
			return false, nil
		}
		return false, lockError(key)
	}
	return true, nil
}

func (s *locker) Release(ctx context.Context, key string) error {
	_, err := s.lockOptions.col.DeleteOne(ctx, primitive.M{
		"_id": key,
	})
	return err
}

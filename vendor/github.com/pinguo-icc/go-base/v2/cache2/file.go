package cache2

import (
	"bytes"
	"context"
	"crypto/md5"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/pinguo-icc/go-base/v2/ierr"
)

const expireAtLength = 10 // 过期时间戳长度
const extension = ".txt"  // 缓存文件后缀

var minCacheLength = expireAtLength // 缓存文件最小长度

type FileCacheConfig struct {
	Path                string
	AutoCreateCachePath bool
	KeyPrefix           string
	TTL                 time.Duration
	TTLOffset           int
	AutoClean           bool          // 是否自动清理
	AutoCleanInterval   time.Duration // 自动清理间隔
}

type fileOptions struct {
	Base       *options
	FileConfig *FileCacheConfig
}

type FileCacheContent struct {
	ExpireAt int64 // 过期时间戳，0 表示永不过期
	Body     []byte
}

func (s *FileCacheContent) IsExpired() bool {
	if s.ExpireAt == 0 {
		return false
	}
	return time.Now().Unix() > s.ExpireAt
}

type FileCache[T any] CacheBase[T]

var _ CacheBase[any] = (*fileCache[any])(nil)

func NewFileCache[T any](cfg *FileCacheConfig, bOpts ...Option) (*fileCache[T], error) {
	prefix := KeyPrefix(cfg.KeyPrefix)
	baseOpts := &options{
		encoder:   DefaultCodec,
		decoder:   DefaultCodec,
		ttl:       cfg.TTL,
		ttlOffset: cfg.TTLOffset,
		keyPrefix: &prefix,
	}
	for _, opt := range bOpts {
		opt(baseOpts)
	}

	opts := &fileOptions{
		Base:       baseOpts,
		FileConfig: cfg,
	}
	c := &fileCache[T]{
		opts:      opts,
		saveOpt:   opts.Base.saveOption(),
		findOpt:   opts.Base.findOtion(),
		deleteOpt: &DeleteOption{KeyPrefix: opts.Base.keyPrefix},
		lockers:   newKeyLockers(256),
	}
	err := c.init()
	if err != nil {
		return nil, err
	}
	if opts.FileConfig.AutoClean {
		go c.startClean(opts.FileConfig.AutoCleanInterval)
	}
	return c, nil
}

type fileCache[T any] struct {
	opts      *fileOptions
	saveOpt   *SaveOption
	findOpt   *FindOption
	deleteOpt *DeleteOption
	lockers   *keyLockers
}

// keyLockers 提供按key分片的锁机制
type keyLockers struct {
	shards []*sync.RWMutex
	size   int
}

func newKeyLockers(size int) *keyLockers {
	if size <= 0 {
		size = 256
	}
	shards := make([]*sync.RWMutex, size)
	for i := 0; i < size; i++ {
		shards[i] = &sync.RWMutex{}
	}
	return &keyLockers{
		shards: shards,
		size:   size,
	}
}

func (kl *keyLockers) getLock(key string) *sync.RWMutex {
	hash := 0
	for i := 0; i < len(key); i++ {
		hash = 31*hash + int(key[i])
	}
	if hash < 0 {
		hash = -hash
	}
	return kl.shards[hash%kl.size]
}

func (kl *keyLockers) lock(key string) {
	kl.getLock(key).Lock()
}

func (kl *keyLockers) unlock(key string) {
	kl.getLock(key).Unlock()
}

func (kl *keyLockers) rLock(key string) {
	kl.getLock(key).RLock()
}

func (kl *keyLockers) rUnlock(key string) {
	kl.getLock(key).RUnlock()
}

func (fc *fileCache[T]) startClean(interval time.Duration) {
	if interval.Seconds() <= 600 { // 限制最低10分钟一次
		interval = time.Second * 600
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	clean := func() {
		// 遍历所有子目录
		entries, err := os.ReadDir(fc.opts.FileConfig.Path)
		if err != nil {
			return
		}

		const maxConcurrent = 3 // 限制并发数
		sem := make(chan struct{}, maxConcurrent)
		var wg sync.WaitGroup

		for _, entry := range entries {
			if !entry.IsDir() {
				continue
			}

			wg.Add(1)
			sem <- struct{}{} // 获取信号量

			go func(dirName string) {
				defer wg.Done()
				defer func() { <-sem }() // 释放信号量

				fc.cleanSubDir(dirName)
			}(entry.Name())
		}

		wg.Wait()
	}
	time.Sleep(time.Second * 10)
	clean()
	for range ticker.C {
		clean()
	}
}

// cleanSubDir 清理指定子目录中的过期文件
func (fc *fileCache[T]) cleanSubDir(subDir string) {
	dirPath := fmt.Sprintf("%s/%s", fc.opts.FileConfig.Path, subDir)
	entries, err := os.ReadDir(dirPath)
	if err != nil {
		return
	}

	const batchSize = 100 // 批量处理，避免一次性处理太多文件
	for i := 0; i < len(entries); i += batchSize {
		end := i + batchSize
		if end > len(entries) {
			end = len(entries)
		}

		for _, entry := range entries[i:end] {
			if entry.IsDir() {
				continue
			}

			filePath := fmt.Sprintf("%s/%s", dirPath, entry.Name())
			fc.cleanFileIfExpired(filePath)
		}

		// 每批次之间短暂休眠，降低 I/O 压力
		time.Sleep(10 * time.Millisecond)
	}
}

// cleanFileIfExpired 检查并删除过期的缓存文件
func (fc *fileCache[T]) cleanFileIfExpired(filePath string) {
	key := strings.TrimSuffix(path.Base(filePath), extension)
	fc.lockers.lock(key)
	defer fc.lockers.unlock(key)

	file, err := os.OpenFile(filePath, os.O_RDONLY, 0644)
	if err != nil {
		return
	}
	defer file.Close()

	// 只读取文件头部的过期时间戳，避免读取整个文件
	header := make([]byte, minCacheLength)
	n, err := file.Read(header)
	if err != nil || n < minCacheLength {
		return
	}

	expireAt, err := strconv.ParseInt(string(header), 10, 64)
	if err != nil {
		return
	}

	// 检查是否过期
	if expireAt == 0 {
		return // 永不过期
	}

	if time.Now().Unix() > expireAt {
		file.Close() // 先关闭文件再删除
		os.Remove(filePath)
	}
}
func (fc *fileCache[T]) init() error {
	_, err := os.Stat(fc.opts.FileConfig.Path)
	if fc.opts.FileConfig.AutoCreateCachePath {
		if err != nil && errors.Is(err, os.ErrNotExist) {
			if err := os.MkdirAll(fc.opts.FileConfig.Path, os.ModePerm); err != nil {
				return err
			}
		} else if err != nil {
			return err
		}
	} else if err != nil {
		return err
	}
	return nil
}

// FindOrSetRaw 查找数据，当数据不存在时写入数据
func (fc *fileCache[T]) FindOrSetRaw(ctx context.Context, key string, finder ByteFinder, opts ...*FindOrSetOption) (rev []byte, err error) {
	var opt = fc.mergeFindOrSetOption(opts...)
	res, err := fc.FindOrSet(ctx, key, func(context.Context) (interface{}, error) {
		return finder(ctx)
	}, opts...)
	if err != nil {
		return rev, err
	}

	if bts, ok := any(res).([]byte); ok {
		return bts, nil
	}

	if str, ok := any(res).(string); ok {
		return []byte(str), nil
	}

	if strPtr, ok := any(res).(*string); ok {
		if strPtr == nil {
			return nil, nil
		}

		return []byte(*strPtr), nil
	}

	bts, err := opt.SaveOption.Marshal(res)
	if err != nil {
		return nil, err
	}

	return bts, nil
}

// FindOrSet implements CacheBase.
func (fc *fileCache[T]) FindOrSet(ctx context.Context, key string, finder Finder, opts ...*FindOrSetOption) (rev T, err error) {
	var opt = fc.mergeFindOrSetOption(opts...)
	res, err := fc.FindOne(ctx, key, opt.FindOpt)
	if err == nil {
		return res, nil
	}

	if !errors.Is(err, ierr.ErrNotfound) {
		if opt.FindOpt.FindOrSetIgnore != nil && *opt.FindOpt.FindOrSetIgnore {
			// 忽略查找错误则继续向下执行
		} else {
			return res, nil
		}
	}

	revF, err := finder(ctx)
	if err != nil {
		return rev, err
	}

	revT, ok := revF.(T)
	if !ok {
		return rev, ierr.InvalidArgument("fileCache FindOrSet finder ret not T")
	}

	err = fc.saveFile(ctx, key, revT, opt.SaveOption)
	if err != nil {
		return rev, err
	}

	return revT, nil
}

// FindOneRaw 查找单条数据，将结果返回
func (fc *fileCache[T]) FindOneRaw(ctx context.Context, key string, opts ...*FindOption) (rev []byte, err error) {
	opt := fc.mergeFindOptions(opts...)
	cv, err := fc.readFile(ctx, opt.BuildKey(key))
	if err != nil {
		return rev, err
	}
	if cv.IsExpired() {
		return nil, ierr.ErrNotfound
	}
	return cv.Body, nil
}

// SaveMany implements CacheBase.
func (fc *fileCache[T]) SaveMany(ctx context.Context, kvs map[string]T, opts ...*SaveOption) (err error) {
	opt := fc.mergeSaveOptions(opts...)
	for key, value := range kvs {
		err = fc.saveFile(ctx, key, value, opt)
		if err != nil {
			return err
		}
	}

	return nil
}

// SaveOne implements CacheBase.
func (fc *fileCache[T]) SaveOne(ctx context.Context, key string, val T, opts ...*SaveOption) (err error) {
	opt := fc.mergeSaveOptions(opts...)
	return fc.saveFile(ctx, key, val, opt)
}

// FindOne implements CacheBase.
func (fc *fileCache[T]) FindOne(ctx context.Context, key string, opts ...*FindOption) (rev T, err error) {
	opt := fc.mergeFindOptions(opts...)

	cv, err := fc.readFile(ctx, opt.BuildKey(key))
	if err != nil {
		return rev, err
	}
	var t T
	if cv.IsExpired() {
		return t, ierr.ErrNotfound
	}
	if err := opt.Unmarshaler.Unmarshal(cv.Body, &t); err != nil {
		return rev, err
	}
	return t, nil
}

// FindMany implements CacheBase.
func (fc *fileCache[T]) FindMany(ctx context.Context, keys []string, opts ...*FindOption) (rev []T, notFoundKeys []string, err error) {
	res := make([]T, 0, len(keys))
	opt := fc.mergeFindOptions(opts...)

	for _, key := range keys {
		rKey := opt.BuildKey(key)
		item, err := fc.readFile(ctx, rKey)
		if err != nil || item.IsExpired() {
			notFoundKeys = append(notFoundKeys, key)
			continue
		}

		var t T
		if err := opt.Unmarshaler.Unmarshal(item.Body, &t); err != nil {
			notFoundKeys = append(notFoundKeys, key)
			continue
		}
		res = append(res, t)
	}

	return res, notFoundKeys, nil
}

func (fc *fileCache[T]) readFile(ctx context.Context, key string) (*FileCacheContent, error) {
	key = fc.formatKey(key)
	fc.lockers.rLock(key)
	defer fc.lockers.rUnlock(key)

	fileName, err := fc.getFileNameByKey(key, false)
	if err != nil {
		return nil, err
	}

	file, err := os.OpenFile(fileName, os.O_RDONLY, 0644)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, ierr.ErrNotfound
		}
		return nil, err
	}

	defer file.Close()

	body, err := io.ReadAll(file)
	if err != nil {
		return nil, err
	}

	if len(body) < minCacheLength {
		return nil, fmt.Errorf("cache file corrupted: insufficient length")
	}

	expireAt, err := strconv.ParseInt(string(body[0:expireAtLength]), 10, 64)
	if err != nil {
		return nil, fmt.Errorf("cache file corrupted: invalid expireAt: %w", err)
	}

	return &FileCacheContent{
		Body:     body[expireAtLength:],
		ExpireAt: expireAt,
	}, nil
}

func (fc *fileCache[T]) formatKey(key string) string {
	enc := md5.New()
	enc.Write([]byte(key))
	hashBytes := enc.Sum(nil)
	return hex.EncodeToString(hashBytes)
}

func (fc *fileCache[T]) saveFile(ctx context.Context, key string, val T, opts *SaveOption) error {
	body, err := opts.Marshaler.Marshal(val)
	if err != nil {
		return err
	}
	key = fc.formatKey(opts.BuildKey(key))

	fc.lockers.lock(key)
	defer fc.lockers.unlock(key)

	// 计算过期时间戳
	var expireAt int64
	ttl := opts.RealTTL()
	if ttl > 0 {
		expireAt = time.Now().Unix() + int64(ttl.Seconds())
		if expireAt > 9999999999 { // 超过 10 位数字
			return ierr.InvalidArgument("fileCache expireAt is too large, check your ttl setting")
		}
	}

	// 格式化过期时间戳为固定长度
	expireAtStr := fmt.Sprintf("%010d", expireAt) // 补齐到 10 位

	buf := bytes.NewBuffer([]byte(""))
	_, err = buf.WriteString(expireAtStr)
	if err != nil {
		return err
	}

	_, err = buf.Write(body)
	if err != nil {
		return err
	}

	fileName, err := fc.getFileNameByKey(key, true)
	if err != nil {
		return err
	}

	return os.WriteFile(fileName, buf.Bytes(), 0644)
}

// DeleteMany implements CacheBase.
func (fc *fileCache[T]) DeleteMany(ctx context.Context, keys []string, opts ...*DeleteOption) (int64, error) {
	opt := fc.mergeDeleteOptions(opts...)

	rm := int64(0)
	for _, k := range keys {
		err := fc.deleteFile(ctx, opt.BuildKey(k))
		if err != nil {
			return rm, err
		}
		rm++
	}

	return rm, nil
}

// DeleteOne implements CacheBase.
func (fc *fileCache[T]) DeleteOne(ctx context.Context, key string, opts ...*DeleteOption) error {
	opt := fc.mergeDeleteOptions(opts...)
	return fc.deleteFile(ctx, opt.BuildKey(key))
}

func (fc *fileCache[T]) getFileNameByKey(key string, createSubDir bool) (string, error) {
	if len(key) < 30 {
		return "", ierr.InvalidArgument("fileCache key is too short")
	}
	subDirName := key[30:]
	subDir := fmt.Sprintf("%s/%s/", fc.opts.FileConfig.Path, subDirName)
	if createSubDir {
		_, err := os.Stat(subDir)
		if err != nil && errors.Is(err, os.ErrNotExist) {
			err = os.MkdirAll(subDir, 0755)
			if err != nil {
				return "", err
			}
		} else if err != nil {
			return "", err
		}
	}
	return subDir + key + extension, nil
}

func (fc *fileCache[T]) deleteFile(ctx context.Context, key string) error {
	key = fc.formatKey(key)
	fc.lockers.lock(key)
	defer fc.lockers.unlock(key)

	fileName, err := fc.getFileNameByKey(key, false)
	if err != nil {
		return err
	}

	err = os.Remove(fileName)
	if err != nil && errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return err
}

func (fc *fileCache[T]) mergeDeleteOptions(opts ...*DeleteOption) *DeleteOption {
	opt := fc.deleteOpt
	if len(opts) > 0 {
		topts := append([]*DeleteOption{opt}, opts...)
		opt = MergeDeleteOptions(topts...)
	}

	return opt
}

func (fc *fileCache[T]) mergeFindOptions(opts ...*FindOption) *FindOption {
	opt := fc.findOpt
	if len(opts) > 0 {
		topts := append([]*FindOption{opt}, opts...)
		opt = MergeFindOptions(topts...)
	}

	return opt
}

func (fc *fileCache[T]) mergeSaveOptions(opts ...*SaveOption) *SaveOption {
	opt := fc.saveOpt
	if len(opts) > 0 {
		topts := append([]*SaveOption{opt}, opts...)
		opt = MergeSaveOptions(topts...)
	}

	return opt
}

func (fc *fileCache[T]) mergeFindOrSetOption(opts ...*FindOrSetOption) *FindOrSetOption {
	opt := &FindOrSetOption{FindOpt: fc.findOpt, SaveOption: fc.saveOpt}
	if len(opts) > 0 {
		topts := append([]*FindOrSetOption{opt}, opts...)
		opt = MergeFindOrSetOptions(topts...)
	}

	return opt
}

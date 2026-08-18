package uploader

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"path"
	"strconv"
	"strings"
	"time"

	"github.com/pinguo-icc/go-base/v2/ierr"
	"github.com/pinguo-icc/go-base/v2/uploader/qiniu"
)

type Provider string

func (s Provider) String() string {
	return string(s)
}

var Providers = struct {
	QiNiu Provider
}{
	QiNiu: "qiniu",
}

func ParseProvider(v string) (Provider, error) {
	switch v {
	case Providers.QiNiu.String():
		return Provider(v), nil
	}
	return "", ierr.InvalidArgument(fmt.Sprintf("invalid uploader provider=%s", v))
}

type Config struct {
	MaxFileSize int64
	Provider    Provider
}

func NewUploaderSvc(cfg *Config, qiniu *qiniu.QiNiu) *Uploader {
	if cfg == nil {
		cfg = &Config{}
	}
	if cfg.MaxFileSize == 0 {
		cfg.MaxFileSize = 1024 * 1024 * 10 // 10M
	}
	if cfg.Provider.String() == "" {
		cfg.Provider = "qiniu"
	}
	return &Uploader{
		qiniu: qiniu,
		cfg:   cfg,
	}
}

type ParseResult struct {
	Url  string
	Path string
}

type Uploader struct {
	qiniu *qiniu.QiNiu
	cfg   *Config
}
type ParseOption func(opts *ParseOptions)

func NewParseOptions(opts ...ParseOption) *ParseOptions {
	newOpts := &ParseOptions{
		PrivateExpire: time.Duration(3600),
	}
	for _, o := range opts {
		o(newOpts)
	}
	return newOpts
}

func NewIsPrivateParseOption(v bool) ParseOption {
	return func(opts *ParseOptions) {
		opts.IsPrivate = v
	}
}

type ParseOptions struct {
	IsPrivate     bool
	PrivateExpire time.Duration // 私有文件URL过期时间,秒
}

func (s *Uploader) ParseURI(u string) (*ParseResult, error) {
	opts := NewParseOptions()
	return s.ParseURIWithOptions(u, opts)
}

func (s *Uploader) ParseURIWithOptions(u string, opts *ParseOptions) (*ParseResult, error) {
	u = strings.TrimSpace(u)
	tmp, err := url.Parse(u)
	if err != nil {
		return nil, ierr.InvalidArgument(fmt.Sprintf("parse uri erro: %s", err.Error()))
	}
	switch strings.ToLower(tmp.Scheme) {
	case qiniu.Schema:
		return &ParseResult{
			Url:  s.qiniu.ParsePath(tmp.Path, opts.IsPrivate, opts.PrivateExpire),
			Path: tmp.Path,
		}, nil
	}
	return nil, ierr.InvalidArgument(fmt.Sprintf("invalid uri: '%s'", u))
}

func (s *Uploader) Screenshot(key string, offset, width, height int64) (*qiniu.UploadResult, error) {
	return s.qiniu.Screenshot(key, offset, width, height)
}

func (s *Uploader) Delete(key string) error {
	return s.qiniu.Delete(key)
}

func (s *Uploader) VideoTranscoding(ctx context.Context, key, format string) (string, error) {
	return s.qiniu.VideoTranscoding(ctx, key, format)
}

func (s *Uploader) VideoTranscodingV2(ctx context.Context, key string, opts ...qiniu.VideoTranscodingOption) (string, error) {
	return s.qiniu.VideoTranscodingV2(ctx, key, opts...)
}

func (s *Uploader) UploadByData(prefix, ext string, data []byte) (*qiniu.UploadResult, error) {
	return s.UploadByDataWithContext(context.Background(), prefix, ext, data)
}

func (s *Uploader) UploadWithCustomKey(ctx context.Context, key string, data []byte) (*qiniu.UploadResult, error) {
	if int64(len(data)) > s.cfg.MaxFileSize {
		msg := fmt.Sprintf("the size of the file must be lower than %vK", s.cfg.MaxFileSize/1024)
		return nil, ierr.InvalidArgument(msg, msg)
	}

	switch s.cfg.Provider {
	case Providers.QiNiu:
		return s.qiniu.UploadWithContext(ctx, key, data)
	}

	msg := fmt.Sprintf("invalid uploader provider=%s", s.cfg.Provider.String())
	return nil, ierr.InvalidArgument(msg, msg)
}

func (s *Uploader) UploadByDataWithContext(ctx context.Context, prefix, ext string, data []byte) (*qiniu.UploadResult, error) {
	if int64(len(data)) > s.cfg.MaxFileSize {
		msg := fmt.Sprintf("the size of the file must be lower than %vK", s.cfg.MaxFileSize/1024)
		return nil, ierr.InvalidArgument(msg, msg)
	}
	// 如果前缀有 '/', 在解析的时候不能找出前缀是多少
	if strings.Contains(prefix, "/") {
		msg := "invalid prefix, please remove '/' from it"
		return nil, ierr.InvalidArgument(msg, msg)
	}

	hashData := md5.Sum(data)
	key := prefix + "/" + hex.EncodeToString(hashData[:])
	if ext != "" {
		key = fmt.Sprintf("%s%s", key, ext)
	}

	switch s.cfg.Provider {
	case Providers.QiNiu:
		return s.qiniu.UploadWithContext(ctx, key, data)
	}

	msg := fmt.Sprintf("invalid uploader provider=%s", s.cfg.Provider.String())
	return nil, ierr.InvalidArgument(msg, msg)
}

func (s *Uploader) Upload(prefix string, file multipart.File, header *multipart.FileHeader) (*qiniu.UploadResult, error) {
	return s.UploadWithContext(context.Background(), prefix, file, header)
}

func (s *Uploader) UploadWithContext(ctx context.Context, prefix string, file multipart.File, header *multipart.FileHeader) (*qiniu.UploadResult, error) {
	defer file.Close()
	if header.Size > s.cfg.MaxFileSize {
		msg := fmt.Sprintf("the size of the file must be lower than %vK", s.cfg.MaxFileSize/1024)
		return nil, ierr.InvalidArgument(msg, msg)
	}
	// 如果前缀有 '/', 在解析的时候不能找出前缀是多少
	if strings.Contains(prefix, "/") {
		msg := "invalid prefix, please remove '/' from it"
		return nil, ierr.InvalidArgument(msg, msg)
	}

	buf, err := io.ReadAll(file)
	if err != nil {
		return nil, ierr.InvalidArgument(fmt.Sprintf("read file error: %s", err.Error()))
	}

	return s.UploadByDataWithContext(ctx, prefix, path.Ext(header.Filename), buf)
}

func (s *Uploader) UploadByUrl(prefix, url string) (interface{}, error) {
	return s.UploadByUrlWithContext(context.Background(), prefix, url)
}

func (s *Uploader) UploadByUrlWithContext(ctx context.Context, prefix, fileURL string) (interface{}, error) {
	url, err := url.Parse(fileURL)
	if err != nil {
		return nil, err
	}
	req := &http.Request{
		Method: http.MethodGet,
		URL:    url,
	}
	resp, err := http.DefaultClient.Do(req.WithContext(ctx))
	if err != nil {
		return nil, err
	}

	if resp.StatusCode != http.StatusOK {
		return nil, ierr.InvalidArgument(fmt.Sprintf("资源下载失败：%s", resp.Status))
	}

	fsize, err := strconv.ParseInt(resp.Header.Get("Content-Length"), 10, 32)
	if err != nil {
		return nil, err
	}

	if fsize > s.cfg.MaxFileSize {
		msg := fmt.Sprintf("the size of the file must be lower than %vK", s.cfg.MaxFileSize/1024)
		return nil, ierr.InvalidArgument(msg, msg)
	}

	defer resp.Body.Close()
	buf, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	ext := "." + strings.Split(resp.Header.Get("Content-Type"), "/")[1]
	return s.UploadByDataWithContext(ctx, prefix, ext, buf)
}

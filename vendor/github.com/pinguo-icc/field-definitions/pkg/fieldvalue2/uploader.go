package fieldvalue2

import (
	"net/url"

	"github.com/pinguo-icc/go-base/v2/uploader"
	"github.com/pinguo-icc/go-base/v2/uploader/qiniu"
)

var _uploader *uploader.Uploader

func GetUploader() *uploader.Uploader {
	return _uploader
}

func ConfigureUploader(u *uploader.Uploader) {
	_uploader = u
}

func NewUploader(cfg *qiniu.Config) *uploader.Uploader {
	return uploader.NewUploaderSvc(
		&uploader.Config{
			MaxFileSize: 1024 * 1024 * 50,
			Provider:    uploader.Providers.QiNiu,
		},
		qiniu.NewQiNiu(cfg, nil, nil),
	)
}

type UrlBuildable interface {
	GetUrl() string
	SetUrl(v string)
	GetUri() string
	GetIsPrivate() bool
	SetExpire(v int64)
}

func (x *File) SetUrl(v string) {
	x.Url = v
}
func (x *Video) SetUrl(v string) {
	x.Url = v
}
func (x *Image) SetUrl(v string) {
	x.Url = v
}

func (x *File) SetExpire(v int64) {
	x.Expire = v
}
func (x *Video) SetExpire(v int64) {
	x.Expire = v
}
func (x *Image) SetExpire(v int64) {
	x.Expire = v
}

func genUrlByQiniuUri(base, uri string) (string, error) {
	bu, err := url.Parse(base)
	if err != nil {
		return "", err
	}
	ru, err := url.Parse(uri)
	if err != nil {
		return "", err
	}

	ru.Host = bu.Host
	ru.Scheme = bu.Scheme

	return ru.String(), nil
}

func ParseQiNiuUrl(ud *uploader.Uploader, cfg *qiniu.Config, f UrlBuildable) error {
	if f.GetUrl() != "" || f.GetUri() == "" {
		return nil
	}
	if !f.GetIsPrivate() && cfg != nil {
		u, err := genUrlByQiniuUri(cfg.Url, f.GetUri())
		if err != nil {
			return err
		}
		f.SetUrl(u)

		return nil
	}
	url, expiredAt, err := fillURL(f.GetUri(), f.GetIsPrivate(), ud)
	if err != nil {
		return err
	}
	f.SetUrl(url)
	if expiredAt != 0 {
		f.SetExpire(expiredAt)
	}
	return nil
}

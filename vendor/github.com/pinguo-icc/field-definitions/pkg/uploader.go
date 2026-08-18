package pkg

import (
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

package uploader

import (
	"github.com/google/wire"
	"github.com/pinguo-icc/go-base/v2/uploader/qiniu"
)

var ProviderSet = wire.NewSet(
	NewUploaderSvc,
	qiniu.NewQiNiu,
)

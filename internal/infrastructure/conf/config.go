package conf

import (
	"time"

	lconfig "github.com/pinguo-icc/kratos-library/v2/conf"
	klog "github.com/pinguo-icc/kratos-library/v2/log"
	"github.com/pinguo-icc/kratos-library/v2/trace"
)

type Bootstrap struct {
	App     *App
	Http    *HTTP
	Params  *Params
	Trace   *trace.Config
	HTTPLog *klog.HTTPServerLogConfig
}

type Params struct {
	UserCenterSvcAddr       string
	IAMSvcAddr              string
	SmartPhotoStudioSvcAddr string
	IAMServiceToken         string
}

func Load(env string) (*Bootstrap, error) {
	out := new(Bootstrap)
	opt := lconfig.NewDefaultOption()
	opt.WithEnvPrefix("ICC_ENV_")
	err := lconfig.Load(env, out, opt)

	return out, err
}

type (
	HTTP struct {
		Address string
		Timeout time.Duration
	}
	App struct {
		Name   string
		Env    string
		Region string // 部署位置： hz(杭州)、sg(新加坡)
	}
)

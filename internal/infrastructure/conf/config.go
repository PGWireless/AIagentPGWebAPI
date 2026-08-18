package conf

import (
	"time"

	"github.com/pinguo-icc/go-base/v2/iplocator"
	lconfig "github.com/pinguo-icc/kratos-library/v2/conf"
	klog "github.com/pinguo-icc/kratos-library/v2/log"
	"github.com/pinguo-icc/kratos-library/v2/trace"
)

const AppEnv = "prod"
const Scope = "smartPhotoStudio"

type SupportScopeEnvs struct {
}

type Bootstrap struct {
	App     *App
	Http    *HTTP
	Params  *Params
	OALogin *OALogin
	Trace   *trace.Config
	HTTPLog *klog.HTTPServerLogConfig
	MaxMind *iplocator.MaxMindConfig
}

// OALogin configures the temporary OA email-to-mobile lookup used by v2 login.
type OALogin struct {
	EmailMobileMappings []EmailMobileMapping
}

type EmailMobileMapping struct {
	Email  string
	Mobile string
}

type Params struct {
	UserCenterSvcAddr       string
	IAMSvcAddr              string
	SmartPhotoStudioSvcAddr string
	OpsMaterialSvcAddr      string
	IAMServiceID            string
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

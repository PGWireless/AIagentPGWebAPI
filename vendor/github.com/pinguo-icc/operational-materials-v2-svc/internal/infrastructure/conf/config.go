package conf

import (
	"context"
	"strings"
	"time"

	"github.com/dgraph-io/ristretto"
	"github.com/go-sql-driver/mysql"
	"github.com/pinguo-icc/bmallsdk"
	"github.com/pinguo-icc/go-base/v2/event"
	"github.com/pinguo-icc/go-base/v2/uploader"
	"github.com/pinguo-icc/go-base/v2/uploader/qiniu"
	gdao "github.com/pinguo-icc/go-lib/v2/dao"
	pconf "github.com/pinguo-icc/kratos-library/v2/conf"
	"github.com/pinguo-icc/kratos-library/v2/trace"
	"github.com/pinguo-icc/operational-basic-svc/pkg/denv"
)

type ServiceConfigs struct {
	IgnoreCacheClients []string
}

type CacheBuilderConfig struct {
	TTL    time.Duration
	Scopes []struct {
		Name string
		Envs []string
	}
}

// canMakeCache 从上下文中获取 appid 和 env 根据配置判断是否要构建缓存
func (cb *CacheBuilderConfig) CanMakeCache(ctx context.Context) bool {
	if cb == nil || len(cb.Scopes) == 0 {
		return false
	}

	appid, env := denv.EnvFromIncomingContext(ctx)
	if appid == "" || env == "" {
		return false
	}

	for _, v := range cb.Scopes {
		for _, e := range v.Envs {
			if strings.ToLower(v.Name) == appid && strings.ToLower(e) == env {
				return true
			}
		}
	}

	return false
}

type Bootstrap struct {
	Http                   *HTTP
	Grpc                   *GRPC
	MongoDB                *gdao.MongodbConfig
	ServiceConfigs         *ServiceConfigs
	Uploader               *uploader.Config
	QiNiu                  *qiniu.Config
	Ristretto              *ristretto.Config
	Trace                  *trace.Config
	Bmall                  *bmallsdk.Config
	CacheV2                *CacheV2
	Oplog                  *Oplog
	App                    *App
	Params                 *Params
	Pack                   *PackConf
	BMallPack              *BMallPack
	Page                   *Page
	Kafka                  *event.Config
	Mysql                  *mysql.Config
	MigrationQiniu         *MigrationQiniu
	AuditConfig            *qiniu.AuditConfig
	CacheBuilder           CacheBuilderConfig
	FdCacheConfig          *FdCacheConfig
	MaterialProductConfigs []*MaterialProductConfig
	PriceFormatConfigs     []*PriceFormatConfig // 需要格式化价格的字段配置
}

func Load(env string) (*Bootstrap, error) {
	out := new(Bootstrap)
	opt := pconf.NewDefaultOption()
	opt.WithDecodeFunc(
		pconf.NewDecodeFunc("qiniu.isprivate", pconf.BoolParser),
		pconf.NewDecodeFunc("kafka.write.addr", pconf.StringToArrayHookFunc),
		pconf.NewDecodeFunc("kafka.read.brokers", pconf.StringToArrayHookFunc),
	)
	opt.WithMapstructureDecodeHook(pconf.StringToSizeHookFunc())
	opt.WithEnvPrefix("ICC_OPS_")
	err := pconf.Load(env, out, opt)

	return out, err
}

type (
	Params struct {
		PlacingsSvcAddr        string
		FieldDefinitionSvcAddr string
		DataEnvAddr            string
		TagAddr                string
		ProductAddr            string
	}
	HTTP struct {
		Address string
		Timeout time.Duration
		RootDir string
	}

	GRPC struct {
		Address               string
		Timeout               time.Duration
		MaxSendMessageSize    pconf.Size
		MaxReceiveMessageSize pconf.Size
	}
	App struct {
		Name string
		Env  string
	}
	Cache struct {
		Driver    string
		KeyPrefix string
		TTL       time.Duration
		TTLOffset int
		Gzip      bool
	}

	CacheV2 struct {
		Driver    string
		KeyPrefix string
		TTL       time.Duration
		TTLOffset int
		Gzip      bool
	}

	Oplog struct {
		URI string
		DB  string
	}

	PackConf struct {
		Dir string
	}
	Page struct {
		MaxComplex int // 最大复杂度
	}
	MigrationQiniu struct {
		AccessKey string
		SecretKey string
	}

	FdCacheConfig struct {
		TimerSecond        int
		IntervalMillSecond int
		LogLevel           string //日志级别:debug,info,warn,error
		PageSize           int
	}

	MaterialProductConfig struct {
		AppID      string
		Categories []*FieldCategory
	}

	FieldCategory struct {
		FieldId string
		Fields  []*RelatedField
	}
	RelatedField struct {
		FieldType              string
		RelatedIdField         string // 关联的商品id字段
		RelatedIdFieldArd      string // 关联的android商品id字段
		RelatedIdPriceField    string // 关联的商品价格字段
		RelatedIdPriceFieldArd string // 关联的商品价格字段
	}
)

type PriceFormatConfig MaterialProductConfig

func (s *Bootstrap) GetMaterialProductConfig(appID string) *MaterialProductConfig {
	for _, v := range s.MaterialProductConfigs {
		if v.AppID == appID {
			return v
		}
	}
	return nil
}

func (s *Bootstrap) GetMaterialProductApps() (res []string) {
	for _, v := range s.MaterialProductConfigs {
		res = append(res, v.AppID)
	}
	return
}

func (s *MaterialProductConfig) GetCategories(fieldId string) *FieldCategory {
	for _, f := range s.Categories {
		if f.FieldId == fieldId {
			return f
		}
	}
	return nil
}

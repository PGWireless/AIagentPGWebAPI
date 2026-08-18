package trace

import otlpgrpc "go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"

var defaultCfg *Config

const (
	slsProjectHeader         = "x-sls-otel-project"
	slsInstanceIDHeader      = "x-sls-otel-instance-id"
	slsAccessKeyIDHeader     = "x-sls-otel-ak-id"
	slsAccessKeySecretHeader = "x-sls-otel-ak-secret"
	slsSecurityTokenHeader   = "x-sls-otel-token"
)
const (
	LevelProd  = "prod"
	LevelDebug = "debug"
)

type AliConfig struct {
	Project      string                `json:"project"`
	InstanceID   string                `json:"instanceId"`
	AccessKey    string                `json:"accessKey"`
	AccessSecret string                `json:"accessSecret"`
	Insecure     bool                  `json:"insecure"`
	Endpoint     string                `json:"endpoint"`
	RetryConfig  *otlpgrpc.RetryConfig `json:"retryConfig"`
}

type Config struct {
	Name      string
	Env       string
	Jaeger    *JaegerConfig
	AliConfig *AliConfig
	Level     string
}

type JaegerConfig struct {
	Endpoint string `json:"endpoint"`
	Username string `json:"username"`
	Password string `json:"password"`
}

func DefaultConfig() *Config {
	return defaultCfg
}

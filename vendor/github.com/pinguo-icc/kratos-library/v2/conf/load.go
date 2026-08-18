package conf

import (
	"crypto/md5"
	"encoding/hex"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/fsnotify/fsnotify"
	"github.com/mitchellh/mapstructure"
	"github.com/spf13/viper"
)

type (
	Event                = fsnotify.Event
	ConfigFileChangeHook func(e Event)
)

var extraFiles string

func init() {
	flag.StringVar(&extraFiles, "extra-config-file", "", "specify extra config files")
}

// Option 配置解析行为控制
type Option struct {
	prodEnvName string // 生产环境名称，默认为 prod

	configFilePath     string // yaml 配置文件目录，默认为 configs
	prodConfigFilename string // 生产环境配置文件名，默认为 config.prod.yaml

	extraConfigFiles []string // 运行环境之外的其他配置文件

	envPrefix     string // 环境变量配置前缀，默认为 APP_
	configMapPath string // ConfigMap 配置目录，默认为 /app-config

	decodeFn         []func(map[string]interface{}) map[string]interface{}
	envNames         []string
	envWatchInterval time.Duration // 环境变量监听更新的时间间隔

	mapstructureDecodeHookFunc []mapstructure.DecodeHookFunc
	configMapFileChangeHook    ConfigFileChangeHook
	configMapFileName          string // ConfigMap 配置文件文件名 默认为 config.yaml

	hotReloadKeyName    string        // 热加载配置key名称，默认为 hotReload
	hotReloadKeys       []string      // 需要热加载的key，为空则不开启热加载(环境变量无法感知进程外的变更，只能感知进程内的变更)
	hotReloadInterval   time.Duration // 热加载配置监听更新的时间间隔
	hotReloadChangeHook func(keys []string)
}

// NewDefaultOption get Option with default configs
func NewDefaultOption() *Option {
	return defaultOption()
}

func (o *Option) WithProdEnvName(name string) *Option {
	o.prodEnvName = name
	return o
}

func (o *Option) WithConfigFilePath(path string) *Option {
	o.configFilePath = path
	return o
}

func (o *Option) WithProdConfigFilename(s string) *Option {
	o.prodConfigFilename = s
	return o
}

func (o *Option) WithEnvNames(p []string) *Option {
	o.envNames = p
	return o
}

func (o *Option) WithEnvPrefix(p string) *Option {
	o.envPrefix = p
	return o
}

func (o *Option) WithConfigMapPath(p string) *Option {
	o.configMapPath = p
	return o
}

func (o *Option) WithDecodeFunc(fn ...func(map[string]interface{}) map[string]interface{}) *Option {
	o.decodeFn = append(o.decodeFn, fn...)
	return o
}

func (o *Option) WithMapstructureDecodeHook(fn ...mapstructure.DecodeHookFunc) *Option {
	o.mapstructureDecodeHookFunc = append(o.mapstructureDecodeHookFunc, fn...)
	return o
}

func (o *Option) WithExtraConfigFiles(files ...string) *Option {
	o.extraConfigFiles = append(o.extraConfigFiles, files...)
	return o
}

func (o *Option) decodeConfigMap(m map[string]interface{}) {
	for _, fn := range o.decodeFn {
		m = fn(m)
	}
}

// WithConfigFileChangeHook 配置文件变更回调
func (o *Option) WithConfigFileChangeHook(fn ConfigFileChangeHook) *Option {
	o.configMapFileChangeHook = fn

	return o
}

// WithConfigMapFileName 设置configmap 挂在配置文件方式的文件名
func (o *Option) WithConfigMapFileName(fName string) *Option {
	o.configMapFileName = fName

	return o
}

// WithHotReloadKeyName 设置热加载配置key名称
func (o *Option) WithHotReloadKeyName(name string) *Option {
	o.hotReloadKeyName = name

	return o
}

// WithHotReloadKeys 设置需要热加载的key
func (o *Option) WithHotReloadKeys(keys []string) *Option {
	o.hotReloadKeys = keys

	return o
}

// WithEnvWatchInterval 设置环境变量监听间隔
func (o *Option) WithEnvWatchInterval(interval time.Duration) *Option {
	o.envWatchInterval = interval

	return o
}

// WithHotReloadInterval 设置热加载配置监听间隔
func (o *Option) WithHotReloadInterval(interval time.Duration) *Option {
	o.hotReloadInterval = interval

	return o
}

// WithHotReloadChangeHook 设置热加载配置变更回调
func (o *Option) WithHotReloadChangeHook(fn func(keys []string)) *Option {
	o.hotReloadChangeHook = fn

	return o
}

func loadConfig(env string, opt *Option) (*viper.Viper, error) {
	if opt == nil {
		opt = defaultOption()
	}

	cfgFiles := []string{opt.prodConfigFilename}
	if env != opt.prodEnvName {
		cfgFiles = append(cfgFiles, "config."+env+".yaml")
	}
	cfgFiles = append(cfgFiles, opt.extraConfigFiles...)

	viperIns, err := loadFiles(opt.configFilePath, cfgFiles)
	if err != nil {
		return nil, err
	}

	envSettings, _, err := loadEnvVariables(opt)
	if err != nil {
		return nil, err
	}

	opt.decodeConfigMap(envSettings)
	if err := viperIns.MergeConfigMap(envSettings); err != nil {
		return nil, err
	}

	if err := loadConfigMapWithFile(viperIns, opt); err != nil {
		return nil, err
	}
	return viperIns, nil
}

func valueMD5(v interface{}) string {
	vstr := fmt.Sprintf("%v", v)
	hash := md5.New()
	hash.Write([]byte(vstr))
	valueMD5 := hex.EncodeToString(hash.Sum(nil))
	return valueMD5
}

// hotReloadConfigWithWatch 监听并热加载配置
func hotReloadConfigWithWatch(env string, out interface{}, viperIns *viper.Viper, opt *Option) {
	chs := []<-chan struct{}{}
	chs = append(chs, watchConfigFile(opt))
	chs = append(chs, watchConfigMap(opt))
	chs = append(chs, watchEnvVariables(opt))
	ticker := time.NewTicker(opt.hotReloadInterval)
	defer ticker.Stop()
	for {
		closed := map[int]struct{}{}
		for i, ch := range chs {
			select {
			case _, ok := <-ch:
				if !ok {
					closed[i] = struct{}{}
				}
				// 重新加载配置
				nviperIns, err := loadConfig(env, opt)
				if err != nil {
					fmt.Printf("watchHotReloadConfig load config failed timeAt: %s, err: %v", time.Now().Format(time.RFC3339), err)
				} else {
					updated := false
					changeKeys := []string{}
					for _, key := range opt.hotReloadKeys {
						before := viperIns.Get(key)
						after := nviperIns.Get(key)
						beforeMD5 := valueMD5(before)
						afterMD5 := valueMD5(after)
						if beforeMD5 == afterMD5 {
							continue
						}
						fmt.Printf("watchHotReloadConfig key: %s  before、after not match \n", key)
						viperIns.Set(key, after)
						updated = true
						changeKeys = append(changeKeys, key)
					}
					if updated {
						// 更新
						if err := viperIns.Unmarshal(out, func(c *mapstructure.DecoderConfig) {
							c.ZeroFields = true // 将已有值置为零值后再更新（如果不设置为true，例如slice会在原始切片上更新，可能会存在旧值）
						}, viper.DecodeHook(
							mapstructure.ComposeDecodeHookFunc(
								opt.mapstructureDecodeHookFunc...,
							))); err != nil {
							fmt.Printf("watchHotReloadConfig unmarshal config failed  timeAt: %s, err: %v", time.Now().Format(time.RFC3339), err)
						}
						fmt.Printf("watchHotReloadConfig load config success timeAt: %s", time.Now().Format(time.RFC3339))
						if opt.hotReloadChangeHook != nil {
							opt.hotReloadChangeHook(changeKeys)
						}
					}
				}
			default:
			}
		}
		if len(closed) > 0 {
			nchs := []<-chan struct{}{}
			for i := 0; i < len(chs); i++ {
				if _, ok := closed[i]; !ok {
					nchs = append(nchs, chs[i])
				}
			}
			chs = nchs
			if len(chs) == 0 {
				break
			}
		}
		<-ticker.C
	}
	fmt.Printf("watchHotReloadConfig exit timeAt: %s", time.Now().Format(time.RFC3339))
	return
}

// Load 加载配置数据
func Load(env string, out interface{}, opt *Option) error {
	if opt == nil {
		opt = defaultOption()
	}

	viperIns, err := loadConfig(env, opt)
	if err != nil {
		return err
	}

	if err := viperIns.Unmarshal(out, viper.DecodeHook(
		mapstructure.ComposeDecodeHookFunc(
			opt.mapstructureDecodeHookFunc...,
		),
	)); err != nil {
		return err
	}

	// 从配置文件中读取热更新配置
	if viperIns.IsSet(opt.hotReloadKeyName) {
		keys := viperIns.GetStringSlice(opt.hotReloadKeyName)
		if len(keys) > 0 {
			opt.hotReloadKeys = keys
		}
	}
	if len(opt.hotReloadKeys) > 0 {
		// 热加载配置并监听
		go hotReloadConfigWithWatch(env, out, viperIns, opt)
	}

	return nil
}

// Load 加载配置数据
func LoadV2(env string, out interface{}, opt *Option) error {
	if err := Load(env, out, opt); err != nil {
		return err
	}
	return nil
}

func defaultOption() *Option {
	var ex []string
	if extraFiles != "" {
		ex = strings.Split(extraFiles, ",")
	}
	return &Option{
		prodEnvName:        "prod",
		configFilePath:     filepath.Join(filepath.Dir(filepath.Dir(os.Args[0])), "configs"),
		prodConfigFilename: "config.prod.yaml",
		envPrefix:          "",
		configMapPath:      "/app-config",
		extraConfigFiles:   ex,
		envNames:           []string{},
		envWatchInterval:   time.Second * 3,
		mapstructureDecodeHookFunc: []mapstructure.DecodeHookFunc{
			mapstructure.StringToTimeDurationHookFunc(),
			mapstructure.StringToSliceHookFunc(","),
		},
		configMapFileName: "config.yaml",
		hotReloadKeyName:  "hotReload",
		hotReloadKeys:     []string{},
		hotReloadInterval: time.Second * 3,
	}
}

func NewDecodeFunc(paramPath string, fn func(string) interface{}) func(map[string]interface{}) map[string]interface{} {
	path := strings.Split(strings.ToLower(paramPath), ".")
	return func(m map[string]interface{}) map[string]interface{} {
		val, ok := getFromMap(path, m)
		if !ok {
			return m
		}

		buildMap(m, path, fn(val.(string)))
		return m
	}
}

func getFromMap(path []string, p map[string]interface{}) (interface{}, bool) {
	if len(path) == 0 {
		return nil, false
	}
	key := path[0]
	if len(path) == 1 {
		val, ok := p[key]
		return val, ok
	}

	newPath := make([]string, len(path)-1)
	copy(newPath, path[1:])

	newP, ok := p[key].(map[string]interface{})
	if !ok {
		return nil, false
	}

	return getFromMap(newPath, newP)
}

func buildMap(src map[string]interface{}, parts []string, value interface{}, parent ...string) error {
	if len(parts) == 0 {
		return nil
	}
	key := parts[0]
	if len(parts) == 1 {
		src[key] = value
		return nil
	}

	if parent == nil {
		parent = []string{
			key,
		}
	} else {
		parent = append(parent, key)
	}
	if _, ok := src[key]; !ok {
		src[key] = make(map[string]interface{})
	}

	t, ok := src[key].(map[string]interface{})
	if !ok {
		return fmt.Errorf("conf: build map failed, the key '%s' already exists, value='%s'",
			strings.Join(parent, "."),
			src[key],
		)
	}

	return buildMap(t, parts[1:], value, parent...)
}

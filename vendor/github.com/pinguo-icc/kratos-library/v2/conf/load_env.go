package conf

import (
	"crypto/md5"
	"encoding/hex"
	"os"
	"strings"
	"time"

	"github.com/go-kratos/kratos/v2/log"
)

func loadEnvVariables(opt *Option) (map[string]interface{}, map[string]string, error) {
	res := make(map[string]interface{})
	if opt.envPrefix == "" && len(opt.envNames) == 0 {
		return res, nil, nil
	}

	keyValueMD5s := make(map[string]string)
	envNames := make(map[string]struct{})
	for _, name := range opt.envNames {
		envNames[strings.ToLower(name)] = struct{}{}
	}
	for _, v := range os.Environ() {
		i := strings.Index(v, "=")

		key := v[0:i]
		lowerKey := strings.ToLower(key)
		value := strings.TrimSpace(v[i+1:])
		if value == "" {
			continue
		}
		if len(envNames) > 0 {
			// 有指定环境变量名时，只有指定环境变量名起作用
			if _, ok := envNames[lowerKey]; !ok {
				continue
			}
		} else if opt.envPrefix == "" || !strings.HasPrefix(key, opt.envPrefix) {
			continue
		}

		// 计算value的md5
		hash := md5.New()
		hash.Write([]byte(value))
		valueMD5 := hex.EncodeToString(hash.Sum(nil))
		keyValueMD5s[key] = valueMD5

		parts := strings.Split(strings.ToLower(key[len(opt.envPrefix):]), "_")
		if err := buildMap(res, parts, value); err != nil {
			// 有问题时跳过，并记日志,不要返回，会影响服务启动
			log.Errorf("load env '%s' error, error=%s", key, err.Error())
		}
	}

	return res, keyValueMD5s, nil
}

func watchEnvVariables(opt *Option) <-chan struct{} {
	ch := make(chan struct{})
	ticker := time.NewTicker(opt.envWatchInterval)
	_, kvs, err := loadEnvVariables(opt)
	if err != nil {
		close(ch)
		return ch
	}
	// create a channel to receive system signals
	quit := make(chan os.Signal, 1)
	go func() {
		defer ticker.Stop()
		defer close(ch)
		for {
			select {
			case <-quit:
				return
			case <-ticker.C:
			}
			_, nkvs, err := loadEnvVariables(opt)
			if err != nil {
				return
			}
			match := false
			// 检查有没有新增
			for k := range nkvs {
				if _, ok := kvs[k]; !ok {
					// 新增
					ch <- struct{}{}
					match = true
					break
				}
			}
			if match {
				kvs = nkvs
				continue
			}
			match = false
			// 检查有没有删除
			for k := range kvs {
				if _, ok := nkvs[k]; !ok {
					// 删除
					ch <- struct{}{}
					match = true
					break
				}
			}
			if match {
				kvs = nkvs
				continue
			}
			match = false
			// 检查有没有修改
			for k, v := range nkvs {
				if v != kvs[k] {
					// 修改
					ch <- struct{}{}
					match = true
					break
				}
			}
			if match {
				kvs = nkvs
				continue
			}
		}
	}()
	return ch
}

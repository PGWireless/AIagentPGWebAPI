package conf

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/fsnotify/fsnotify"
	"github.com/spf13/viper"
)

func watchConfigMap(opt *Option) <-chan struct{} {
	ch := make(chan struct{})
	quit := make(chan os.Signal, 1)
	if opt.configMapPath == "" {
		close(ch)
		return ch
	}
	go func() {
		// 创建文件监听器
		watcher, err := fsnotify.NewWatcher()
		if err != nil {
			close(ch)
			return
		}
		watcher.Add(opt.configMapPath)
		defer watcher.Close()
		defer close(ch)
		for {
			select {
			case <-quit:
				fmt.Println("watchConfigMap quit")
				return
			case event, ok := <-watcher.Events:
				if !ok {
					fmt.Println("watchConfigMap watcher Events channel closed")
					return
				}
				fmt.Printf("watchConfigMap configmap file change %s %s\n", event.Name, event.Op)
				ch <- struct{}{}
			case err, ok := <-watcher.Errors:
				if !ok {
					fmt.Println("watchConfigMap watcher Errors channel closed")
					return
				}
				fmt.Printf("watchConfigMap watcher Errors %v\n", err)
				return
			}
		}
	}()

	return ch
}

func loadConfigMapWithFile(viperIns *viper.Viper, opt *Option) error {
	kvConfigMap := make(map[string]interface{})
	dir, err := os.ReadDir(opt.configMapPath)
	if os.IsNotExist(err) {
		return nil
	}

	if err != nil {
		return err
	}

	dirHasConfigMapFileName := false
	for i := range dir {
		if dir[i].IsDir() || strings.HasPrefix(dir[i].Name(), ".") {
			continue
		}

		if opt.configMapFileName != "" && opt.configMapFileName == dir[i].Name() {
			// 表示configmap 配置的是整个配置文件
			dirHasConfigMapFileName = true
		} else {
			// 加载 configmap key value 配置
			values, err := os.ReadFile(filepath.Join(opt.configMapPath, dir[i].Name()))
			if err != nil {
				return err
			}

			parts := strings.Split(strings.ToLower(dir[i].Name()), ".")
			if err := buildMap(kvConfigMap, parts, string(bytes.TrimSpace(values))); err != nil {
				return err
			}
		}
	}

	if len(kvConfigMap) > 0 {
		opt.decodeConfigMap(kvConfigMap)
		if err := viperIns.MergeConfigMap(kvConfigMap); err != nil {
			return err
		}
	}

	if dirHasConfigMapFileName {
		v := viper.New()
		v.SetConfigFile(filepath.Join(opt.configMapPath, opt.configMapFileName))
		if err := v.ReadInConfig(); err != nil {
			return err
		}

		// 统一监听更改
		// if opt.configMapFileChangeHook != nil {
		// 	v.WatchConfig()
		// 	v.OnConfigChange(func(in fsnotify.Event) {
		// 		_ = viperIns.MergeConfigMap(v.AllSettings())
		// 		_ = viperIns.Unmarshal(out, viper.DecodeHook(mapstructure.ComposeDecodeHookFunc(opt.mapstructureDecodeHookFunc...)))
		// 		opt.configMapFileChangeHook(in)
		// 	})
		// }

		if err := viperIns.MergeConfigMap(v.AllSettings()); err != nil {
			return err
		}
	}

	return nil
}

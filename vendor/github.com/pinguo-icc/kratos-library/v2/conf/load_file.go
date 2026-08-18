package conf

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/fsnotify/fsnotify"
	"github.com/spf13/viper"
)

func loadFiles(dir string, files []string) (*viper.Viper, error) {
	viperIns := viper.New()
	viperIns.SetConfigFile(filepath.Join(dir, files[0]))
	if err := viperIns.ReadInConfig(); err != nil {
		return nil, err
	}

	for i := 1; i < len(files); i++ {
		v := viper.New()
		var fn = files[i]
		if _, err := os.Stat(fn); err != nil {
			fn = filepath.Join(dir, fn)
		}

		v.SetConfigFile(fn)
		if err := v.ReadInConfig(); err != nil {
			return nil, err
		}
		if err := viperIns.MergeConfigMap(v.AllSettings()); err != nil {
			return nil, err
		}
	}

	return viperIns, nil
}

func watchConfigFile(opt *Option) <-chan struct{} {
	ch := make(chan struct{})
	quit := make(chan os.Signal, 1)
	if opt.configFilePath == "" {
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
		watcher.Add(opt.configFilePath)
		defer watcher.Close()
		defer close(ch)
		for {
			select {
			case <-quit:
				fmt.Println("watchConfigFile quit")
				return
			case event, ok := <-watcher.Events:
				if !ok {
					fmt.Println("watchConfigFile watcher Events channel closed")
					return
				}
				fmt.Printf("watchConfigFile configmap file change %s %s\n", event.Name, event.Op)
				ch <- struct{}{}
			case err, ok := <-watcher.Errors:
				if !ok {
					fmt.Println("watchConfigFile watcher Errors channel closed")
					return
				}
				fmt.Printf("watchConfigFile watcher Errors %v\n", err)
				return
			}
		}
	}()

	return ch
}

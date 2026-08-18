package cachesimple

import "fmt"

// EnvKey 分应用和空间的Key
// @TODO 和denv放一起???
type EnvKey struct {
	Scope string
	Env   string
	Key   string
}

func (i EnvKey) Group() string {
	return fmt.Sprintf("%s-%s", i.Scope, i.Env)
}

func NewEnvKey(scope, env, key string) EnvKey {
	return EnvKey{
		Scope: scope,
		Env:   env,
		Key:   key,
	}
}

type GroupedEnvKeys struct {
	Scope string
	Env   string
	Keys  []string
}

func GroupEnvKeys(keys []EnvKey) map[string]*GroupedEnvKeys {
	groups := make(map[string]*GroupedEnvKeys)
	for _, k := range keys {
		if _, ok := groups[k.Group()]; !ok {
			groups[k.Group()] = &GroupedEnvKeys{
				Scope: k.Scope,
				Env:   k.Env,
				Keys: []string{
					k.Key,
				},
			}
		} else {
			groups[k.Group()].Keys = append(groups[k.Group()].Keys, k.Key)
		}
	}
	return groups
}

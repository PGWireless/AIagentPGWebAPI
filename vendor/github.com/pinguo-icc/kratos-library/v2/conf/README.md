# 配置加载

提供读取配置的能力，方便应用从多个配置源加载配置数据。

## 特性

- [x] 从多个`yaml`配置文件加载
- [x] 从环境变量加载
- [x] 从[ConfigMap](https://kubernetes.io/zh/docs/concepts/configuration/configmap/)加载 
- [ ] 实时监听 [ConfigMap](https://kubernetes.io/zh/docs/concepts/configuration/configmap/)
- [ ] 从环境变量、ConfigMap读取出指定类型的值

## 使用

### 加载源

将从配置文件，环境变量，ConfigMap 三个配置源加载配置数据，后加载的配置会覆盖前面加载的配置。其中环境变量、ConfigMap 的命名须遵循如下规则：

* 环境变量

  `APP_SOMEKEY_SUBKEY=value`

  其中 `APP_`为环境变量前缀（前缀名可配置）

* ConfigMap Key 命名规则

  `somekey.subkey`

默认情况下，ConfigMap 的配置挂载目录为 `/app-config`，可通过`Option`自定义挂载目录。

**特别注意：从环境变量、ConfigMap加载的数据格式均为字符串，若需要其他数据类型可通过自定义解码函数实现。见[[自定义解码函数](#decode-fn)]**

### 环境

默认以 `prod` 标识生产环境，可通过`conf.Option.WithProdEnvName(name string)`自定义生产环境标识。

### 从 yaml 文件加载

默认情况下，配置文件存放目录为可执行文件父目录所在目录下的 `configs `目录，文件名格式为 `config.<env>.yaml`。其中 `env` 是指所使用的环境，如：`prod`, `qa`, `dev` 等。默认会以 `config.prod.yaml` 文件为基准，其他文件可覆盖基准文件中的配置。

配置文件存放目录及默认的生产环境配置文件名可自定义。

```go
// 定义一个用于接收全部配置参数的结构
type Config struct {
    MongoDSN string
}

opt := conf.NewDefaltOption()
opt.WithConfigFilePath("./configs") // 修改配置文件存放目录
opt.WithProdConfigFilename("config.prod.yaml") // 修改生产环境配置文件名称

appConfig := new(Config)
conf.Load("prod", appConfig, opt) // 读取生产环境配置
```

### 环境变量定义

```go
type Config struct {
    MongoDSN string
    Params struct {
        Admin string
    }
}

// 环境变量
// APP_MONGODSN=localhost:27017/test
// APP_PARAMS_ADMIN=pinguo
```

### ConfigMap定义

```
/app-config
├── mongodsn
├── params.admin
```

上面的文件将被解析为

```go
map[string]interface{}{
    "mongodsn": "xxxx",
    "params": map[string]interface{}{
        "admin": "xxxx",
    },
}
```

<h3 id="decode-fn"> 自定义解码函数</h3>

```go
type Config struct {
    Retry int
}
```

若存在环境变量 `APP_RETRY=3`，直接读取配置将发生错误，需要定义函数将读取到的字符串值转换成正确的数据类型

```go
intDecode := func(v string) interface{} {
    i, _ := strconv.Atoi(v)
    return i
}

opt := config.NewDefaultOption()
opt.WithDecodeFunc(conf.NewDecodeFunc("retry", intDecode))
```

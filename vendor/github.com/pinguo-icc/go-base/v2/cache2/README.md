<h1 align="center">定制化 Cache 组件</h1>

Cache 组件旨在提供统一的API，并实现定制化的功能，包含：数据的编、解码，缓存 Key 前缀，缓存过期时间抖动等。
```go
//操作示例
//redis://<user>:<password>@<host>:<port>/<db_number>
// 单例
// uri = "redis://localhost:6379?db=0&dial_timeout=3s&read_timeout=2s&write_timeout=1s&max_retries=2&pool_size=5"
// 集群
clusterUri = "redis://192.168.1.236:31000?dial_timeout=3s&read_timeout=2s&write_timeout=1s&max_retries=2&pool_size=5&addr=192.168.1.236:31000"
// 获取缓存对象
func createCache(t *testing.T) Cache[string] {
client, err := NewRedisClient(uri)
if err != nil {
t.Error(err)
}

cache, err := NewRedisCache[string](client,
klog.DefaultLogger,
RedisOptionWithBase(WithKeyPrefix("icc:testing:")), //自定义配置 可选
)
if err != nil {
t.Error(err)
}

return cache
}
//获取集群缓存对象
func createClusterCache(t *testing.T) Cache[string] {
client, err := NewRedisClusterClient(clusterUri)
if err != nil {
t.Error(err)
}

cache, err := NewClusterCache[string](client,
klog.DefaultLogger,
RedisOptionWithBase(WithKeyPrefix("icc:testing-cluster:")), //自定义配置 可选
)
if err != nil {
t.Error(err)
}

return cache
}

//新增
key := "key"
value:="value"
//新增一个
err := cache.SaveOne(context.Background(), key, value)
if err != nil {
return err
}

//特定Option的新增
so := &SaveOption{}
so.SetTTL(5 * time.Second)
//测试SaveMany的TTL
err := cache.SaveOne(context.Background(), key, value,so)
if err != nil {
return err
}
```
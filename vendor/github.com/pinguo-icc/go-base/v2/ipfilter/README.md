# IPFilter ip白名单过滤
#### 使用
1. 添加配置
    ```yaml
    ipFilterConfig:
        ips:
          qiniuCallback:
            - "192.168.0.0"
            - "101.251.144.0/24"
            - "101.71.22.0/24"
            - "106.120.184.0/24"
            - "106.38.227.0/24"
            - "110.242.48.0/24"
            - "111.1.36.0/24"
    ```
2. 使用方式
    - 创建ipfiletr对象
        ```go 
          ipf := ipfilter.New(ipFilterConfig)
          // 在路由注册函数使用
          r.Group("/qiniu", ipf.FilterFunc("qiniucallback"))
        ```
    - 初始化方式
        ```go
            // 调用初始化函数进行初始化
            ipfilter.Init(ipFilterConfig) 
            // 在路由注册函数直接使用ipfilter下的DO函数
            r.Group("/qiniu", ipfilter.DO("qiniucallback"))
        ```

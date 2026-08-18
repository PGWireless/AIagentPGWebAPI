# 事件总线库
主要用于kafka，内存
## Event 事件-消息
## Sender 发送者
## Receiver 接受者
## 使用示例
```yaml
kafka:
  base: // 会自动填充值到event header里面
    systemName: "系统名字"
    system: "系统标识"
  write: // 发送者配置 其他参数见config.go
    requiredAcks: 1
    numPartitions: 1
    addr:
      - 127.0.0.1:9092
  read: // 消息接收者配置 其他参数见config.go
    brokers:
      - 172.28.3.246:9092
    queueCapacity: 1
    minBytes: 1
    maxBytes: 100000
```
```go
NewEvent()

```

package event

import (
	"fmt"
	"time"

	"github.com/pinguo-icc/go-base/v2/event/idempotent"
	"github.com/pinguo-icc/go-base/v2/ierr"
	"github.com/segmentio/kafka-go"
)

type ConfigOption func(*Config)

func WithGlobalDeadLetterTopic(topic string) ConfigOption {
	return func(c *Config) {
		if c.Read.GlobalReadConfig == nil || c.Read.GlobalReadConfig.RetryConfig == nil {
			return
		}
		c.Read.GlobalReadConfig.RetryConfig.deadLetterTopic = topic
	}
}

func WithReadTopicDeadLetterTopic(topic, deadLetterTopic string) ConfigOption {
	return func(c *Config) {
		if c.Read.TopicReadConfig == nil {
			return
		}

		rc, ok := c.Read.TopicReadConfig[topic]
		if !ok {
			return
		}
		if rc.RetryConfig == nil {
			return
		}

		rc.RetryConfig.deadLetterTopic = deadLetterTopic
	}
}

type Config struct {
	Base              BaseConfig
	Write             WriteConfig
	Read              ReaderConfig
	Idempotent        *idempotent.Config
	kafkaWriter       *kafka.Writer
	kafkaReaderConfig *kafka.ReaderConfig
	idempotentConfig  *idempotent.Config
}

func (c *Config) SetKafkaWrite(writer *kafka.Writer) {
	c.kafkaWriter = writer
}

func (c *Config) SetKafkaReaderConfig(config *kafka.ReaderConfig) {
	c.kafkaReaderConfig = config
}

func (c *Config) SetIdempotentConfig(config *idempotent.Config) {
	c.idempotentConfig = config
}

type BaseConfig struct {
	SystemName string
	System     string
	UserName   string // 用户名(默认明文且不验证证书)
	Password   string // 密码(默认明文且不验证证书)
}

type WriteConfig struct {
	// Address of the kafka cluster that this writer is configured to send
	// messages to.
	//
	// This field is required, attempting to write messages to a writer with a
	// nil address will error.
	Addr []string

	// Topic is the name of the topic that the writer will produce messages to.
	//
	// Setting this field or not is a mutually exclusive option. If you set Topic
	// here, you must not set Topic for any produced Message. Otherwise, if you	do
	// not set Topic, every Message must have Topic specified.
	Topic string

	// Limit on how many attempts will be made to deliver a message.
	//
	// The default is to try at most 10 times.
	MaxAttempts int

	// WriteBackoffMin optionally sets the smallest amount of time the writer waits before
	// it attempts to write a batch of messages
	//
	// Default: 100ms
	WriteBackoffMin time.Duration

	// WriteBackoffMax optionally sets the maximum amount of time the writer waits before
	// it attempts to write a batch of messages
	//
	// Default: 1s
	WriteBackoffMax time.Duration

	// Limit on how many messages will be buffered before being sent to a
	// partition.
	//
	// The default is to use a target batch size of 100 messages.
	BatchSize int

	// Limit the maximum size of a request in bytes before being sent to
	// a partition.
	//
	// The default is to use a kafka default value of 1048576.
	BatchBytes int64

	// Time limit on how often incomplete message batches will be flushed to
	// kafka.
	//
	// The default is to flush at least every second.
	BatchTimeout time.Duration

	// Timeout for read operations performed by the Writer.
	//
	// Defaults to 10 seconds.
	ReadTimeout time.Duration

	// Timeout for write operation performed by the Writer.
	//
	// Defaults to 10 seconds.
	WriteTimeout time.Duration

	// Number of acknowledges from partition replicas required before receiving
	// a response to a produce request, the following values are supported:
	//
	//  RequireNone (0)  fire-and-forget, do not wait for acknowledgements from the
	//  RequireOne  (1)  wait for the leader to acknowledge the writes
	//  RequireAll  (-1) wait for the full ISR to acknowledge the writes
	//
	// Defaults to RequireNone.
	RequiredAcks *int

	// Setting this flag to true causes the WriteMessages method to never block.
	// It also means that errors are ignored since the caller will not receive
	// the returned value. Use this only if you don't care about guarantees of
	// whether the messages were written to kafka.
	//
	// Defaults to false.
	Async *bool

	// NumPartitions 分区数量
	NumPartitions int

	// ReplicationFactor 副本数量
	ReplicationFactor int
	// A transport used to send messages to kafka clusters.
	//
	// If nil, DefaultTransport is used.
	Transport kafka.RoundTripper
}

type ReaderConfig struct {
	// The list of broker addresses used to connect to the kafka cluster.
	Brokers []string

	// GroupID holds the optional consumer group id.  If GroupID is specified, then
	// Partition should NOT be specified e.g. 0
	GroupID string

	// GroupTopics allows specifying multiple topics, but can only be used in
	// combination with GroupID, as it is a consumer-group feature. As such, if
	// GroupID is set, then either Topic or GroupTopics must be defined.
	GroupTopics []string

	// The topic to read messages from.
	Topic string

	// The capacity of the internal message queue, defaults to 100 if none is
	// set.
	QueueCapacity int

	// MinBytes indicates to the broker the minimum batch size that the consumer
	// will accept. Setting a high minimum when consuming from a low-volume topic
	// may result in delayed delivery when the broker does not have enough data to
	// satisfy the defined minimum.
	//
	// Default: 1
	MinBytes int

	// MaxBytes indicates to the broker the maximum batch size that the consumer
	// will accept. The broker will truncate a message to satisfy this maximum, so
	// choose a value that is high enough for your largest message size.
	//
	// Default: 1MB
	MaxBytes int

	// Maximum amount of time to wait for new data to come when fetching batches
	// of messages from kafka.
	//
	// Default: 10s
	MaxWait time.Duration

	// ReadLagInterval sets the frequency at which the reader lag is updated.
	// Setting this field to a negative value disables lag reporting.
	ReadLagInterval time.Duration

	// HeartbeatInterval sets the optional frequency at which the reader sends the consumer
	// group heartbeat update.
	//
	// Default: 3s
	//
	// Only used when GroupID is set
	HeartbeatInterval time.Duration

	// CommitInterval indicates the interval at which offsets are committed to
	// the broker.  If 0, commits will be handled synchronously.
	//
	// Default: 0
	//
	// Only used when GroupID is set
	CommitInterval time.Duration

	// PartitionWatchInterval indicates how often a reader checks for partition changes.
	// If a reader sees a partition change (such as a partition add) it will rebalance the group
	// picking up new partitions.
	//
	// Default: 5s
	//
	// Only used when GroupID is set and WatchPartitionChanges is set.
	PartitionWatchInterval time.Duration

	// WatchForPartitionChanges is used to inform kafka-go that a consumer group should be
	// polling the brokers and rebalancing if any partition changes happen to the topic.
	WatchPartitionChanges *bool

	// SessionTimeout optionally sets the length of time that may pass without a heartbeat
	// before the coordinator considers the consumer dead and initiates a rebalance.
	//
	// Default: 30s
	//
	// Only used when GroupID is set
	SessionTimeout time.Duration

	// RebalanceTimeout optionally sets the length of time the coordinator will wait
	// for members to join as part of a rebalance.  For kafka servers under higher
	// load, it may be useful to set this value higher.
	//
	// Default: 30s
	//
	// Only used when GroupID is set
	RebalanceTimeout time.Duration

	// JoinGroupBackoff optionally sets the length of time to wait between re-joining
	// the consumer group after an error.
	//
	// Default: 5s
	JoinGroupBackoff time.Duration

	// RetentionTime optionally sets the length of time the consumer group will be saved
	// by the broker
	//
	// Default: 24h
	//
	// Only used when GroupID is set
	RetentionTime time.Duration

	// StartOffset determines from whence the consumer group should begin
	// consuming when it finds a partition without a committed offset.  If
	// non-zero, it must be set to one of FirstOffset or LastOffset.
	//
	// Default: FirstOffset
	//
	// Only used when GroupID is set
	StartOffset int64

	// BackoffDelayMin optionally sets the smallest amount of time the reader will wait before
	// polling for new messages
	//
	// Default: 100ms
	ReadBackoffMin time.Duration

	// BackoffDelayMax optionally sets the maximum amount of time the reader will wait before
	// polling for new messages
	//
	// Default: 1s
	ReadBackoffMax time.Duration

	// Limit of how many attempts will be made before delivering the error.
	//
	// The default is to try 3 times.
	MaxAttempts int

	// An dialer used to open connections to the kafka server. This field is
	// optional, if nil, the default dialer is used instead.
	Dialer *kafka.Dialer

	// 消费的全局配置
	GlobalReadConfig *GlobalReadConfig
	// topic的消费配置
	TopicReadConfig map[string]*TopicReadConfig
}

func (c *ReaderConfig) ValidateReadConfig() error {
	if len(c.TopicReadConfig) != 0 {
		return nil
	}
	if c.GroupID == "" {
		return ierr.InvalidArgument("GroupID is empty")
	}
	if len(c.GroupTopics) == 0 && c.Topic == "" && len(c.TopicReadConfig) == 0 {
		return ierr.InvalidArgument("topic is empty")
	}
	if c.GlobalReadConfig == nil {
		return ierr.InvalidArgument("GlobalReadConfig is empty")
	} else {
		if c.GlobalReadConfig.Idempotent && c.GlobalReadConfig.IdempotentKeyRule == nil {
			return ierr.InvalidArgument("IdempotentKeyRule is empty")
		}

		if c.GlobalReadConfig.ParallelConfig == nil {
			return ierr.InvalidArgument("ParallelConfig is empty")
		}

		if err := c.GlobalReadConfig.RetryConfig.Validate(); err != nil {
			return err
		}
	}

	for topic := range c.TopicReadConfig {
		config := c.GetTopicReadConfig(topic)
		if config.Handler == nil {
			return ierr.InvalidArgument(fmt.Sprintf("topic:%s handler is empty", topic))
		}
		if config.Idempotent == nil || (*config.Idempotent && config.IdempotentKeyRule == nil) {
			return ierr.InvalidArgument(fmt.Sprintf("topic:%s Idempotent config is invalid", topic))
		}
		if config.ParallelConfig == nil {
			return ierr.InvalidArgument(fmt.Sprintf("topic:%s ParallelConfig config is invalid", topic))
		}
		if err := config.RetryConfig.Validate(); err != nil {
			return ierr.InvalidArgument(fmt.Sprintf("topic:%s RetryConfig.Validate() err:%v", topic, err))
		}
	}

	return nil
}

func (c *ReaderConfig) GetTopicReadConfig(topic string) *TopicReadConfig {
	config := c.TopicReadConfig[topic]
	nconfig := *config
	nnconfig := nconfig
	config = &nnconfig
	if config.Idempotent == nil {
		config.Idempotent = &c.GlobalReadConfig.Idempotent
	}
	if config.IdempotentKeyRule == nil {
		config.IdempotentKeyRule = c.GlobalReadConfig.IdempotentKeyRule
	}
	if config.ParallelConfig == nil {
		config.ParallelConfig = c.GlobalReadConfig.ParallelConfig
	}
	if config.ParallelConfig == nil {
		config.ParallelConfig = &ReadParallelConfig{
			MatchPationCount: false,
		}
	}
	if config.RetryConfig == nil {
		config.RetryConfig = c.GlobalReadConfig.RetryConfig
	}

	if config.RetryConfig == nil {
		config.RetryConfig = &ReadRetryConfig{
			MaxRetryCount: 0,
		}
	}
	// 指定死信队列
	if config.RetryConfig.deadLetterTopic == "" {
		config.RetryConfig.deadLetterTopic = ReadDeadLetterTopic
	}
	return config
}

const (
	ReadDeadLetterTopic = "dead-letter"
)

type ReadRetryConfig struct {
	MaxRetryCount   int    // 最大重试次数
	deadLetterTopic string // 死信队列
}

func (c *ReadRetryConfig) ResetDeadLetterTopic(topic string) {
	c.deadLetterTopic = topic
}

func (c *ReadRetryConfig) CanRetry() bool {
	return c.MaxRetryCount > 0
}

func (c *ReadRetryConfig) Validate() error {
	if c.MaxRetryCount < 0 || c.deadLetterTopic == "" {
		return ierr.InvalidArgument("重试和死信队列配置无效")
	}
	return nil
}

type ReadParallelConfig struct {
	MatchPationCount bool // 匹配pation数量
}

type GlobalReadConfig struct {
	Idempotent        bool                // 是否幂等
	IdempotentKeyRule idempotent.KeyRule  // 幂等key配置
	RetryConfig       *ReadRetryConfig    // 重试配置
	ParallelConfig    *ReadParallelConfig // 并发配置
}

type TopicReadConfig struct {
	Idempotent        *bool               // 是否幂等
	IdempotentKeyRule idempotent.KeyRule  // 幂等key配置
	RetryConfig       *ReadRetryConfig    // 重试配置
	ParallelConfig    *ReadParallelConfig // 并发配置
	Handler           Handler             // 消费配置
}

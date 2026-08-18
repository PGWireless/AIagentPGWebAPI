package event

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"sync"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/pinguo-icc/go-base/v2/event/idempotent"
	"github.com/segmentio/kafka-go"
	"github.com/segmentio/kafka-go/sasl/plain"
)

var _ Receiver = (*kafkaReceiver)(nil)

type kafkaReceiverBase struct {
	config     *Config
	idempotent *idempotent.Idempotent
}

func newkafkaReceiverBase(config *Config) (*kafkaReceiverBase, error) {
	idempotentConf := config.Idempotent
	if config.idempotentConfig != nil {
		idempotentConf = config.idempotentConfig
	}

	var iObj *idempotent.Idempotent
	if idempotentConf != nil {
		var err error
		if iObj, err = idempotent.New(idempotentConf); err != nil {
			return nil, err
		}
	}

	return &kafkaReceiverBase{config: config, idempotent: iObj}, nil
}

func (k *kafkaReceiverBase) buildReaderConfig() kafka.ReaderConfig {
	reader := kafka.ReaderConfig{}

	if k.config.Read.GroupID != "" {
		reader.GroupID = k.config.Read.GroupID
	}
	c := k.config

	topics := map[string]struct{}{}
	for _, topic := range c.Read.GroupTopics {
		if _, ok := topics[topic]; !ok {
			topics[topic] = struct{}{}
			reader.GroupTopics = append(reader.GroupTopics, topic)
		}
	}

	for topic := range c.Read.TopicReadConfig {
		if _, ok := topics[topic]; !ok {
			topics[topic] = struct{}{}
			reader.GroupTopics = append(reader.GroupTopics, topic)
		}
	}

	if c.Read.Topic != "" {
		reader.Topic = c.Read.Topic
	}

	if c.Read.QueueCapacity > 0 {
		reader.QueueCapacity = c.Read.QueueCapacity
	}

	if c.Read.MinBytes > 0 {
		reader.MinBytes = c.Read.MinBytes
	}

	if c.Read.MaxBytes > 0 {
		reader.MaxBytes = c.Read.MaxBytes
	}

	if c.Read.MaxWait > 0 {
		reader.MaxWait = c.Read.MaxWait
	}

	if c.Read.ReadLagInterval > 0 {
		reader.ReadLagInterval = c.Read.ReadLagInterval
	}

	if c.Read.HeartbeatInterval > 0 {
		reader.HeartbeatInterval = c.Read.HeartbeatInterval
	}

	if c.Read.CommitInterval > 0 {
		reader.CommitInterval = c.Read.CommitInterval
	}

	if c.Read.PartitionWatchInterval > 0 {
		reader.PartitionWatchInterval = c.Read.PartitionWatchInterval
	}

	if c.Read.WatchPartitionChanges != nil {
		reader.WatchPartitionChanges = *c.Read.WatchPartitionChanges
	}

	if c.Read.SessionTimeout > 0 {
		reader.SessionTimeout = c.Read.SessionTimeout
	}

	if c.Read.RebalanceTimeout > 0 {
		reader.RebalanceTimeout = c.Read.RebalanceTimeout
	}

	if c.Read.JoinGroupBackoff > 0 {
		reader.JoinGroupBackoff = c.Read.JoinGroupBackoff
	}

	if c.Read.RetentionTime > 0 {
		reader.RetentionTime = c.Read.RetentionTime
	}

	if c.Read.StartOffset != 0 {
		reader.StartOffset = c.Read.StartOffset
	}

	if c.Read.ReadBackoffMin > 0 {
		reader.ReadBackoffMin = c.Read.ReadBackoffMin
	}

	if c.Read.ReadBackoffMax > 0 {
		reader.ReadBackoffMax = c.Read.ReadBackoffMax
	}

	if c.Read.MaxAttempts > 0 {
		reader.MaxAttempts = c.Read.MaxAttempts
	}

	if c.Base.UserName != "" && c.Base.Password != "" {
		mechanism := plain.Mechanism{
			Username: c.Base.UserName,
			Password: c.Base.Password,
		}
		reader.Dialer = &kafka.Dialer{
			SASLMechanism: mechanism,
			TLS:           &tls.Config{InsecureSkipVerify: true},
		}
	}
	if c.Read.Dialer != nil {
		reader.Dialer = c.Read.Dialer
	}

	if c.kafkaReaderConfig != nil {
		reader = *c.kafkaReaderConfig
	}

	if len(c.Read.Brokers) > 0 {
		reader.Brokers = c.Read.Brokers
	}
	return reader
}

func (k *kafkaReceiverBase) idempotentCheck(ctx context.Context, reader *kafka.Reader, message *kafka.Message, rule idempotent.KeyRule) error {
	if rule == nil {
		return nil
	}

	keyStr := rule.Key(reader.Config().GroupID, message)
	if keyStr == "" {
		return fmt.Errorf("not found idempotent key topic:%s key:%s", message.Topic, string(message.Key))
	}

	return k.idempotent.CheckAndMack(ctx, keyStr)
}

func (k *kafkaReceiverBase) idempotentDone(ctx context.Context, reader *kafka.Reader, message *kafka.Message, rule idempotent.KeyRule) error {
	if rule == nil {
		return nil
	}

	return k.idempotent.Done(ctx, rule.Key(reader.Config().GroupID, message))
}

func (k *kafkaReceiverBase) idempotentDel(ctx context.Context, reader *kafka.Reader, message *kafka.Message, rule idempotent.KeyRule) error {
	if rule == nil {
		return nil
	}

	return k.idempotent.Del(ctx, rule.Key(reader.Config().GroupID, message))
}

func (k *kafkaReceiverBase) receiveWithNewReader(ctx context.Context, topic string, handler Handler, rule idempotent.KeyRule) error {
	if topic == "" {
		return errors.New("topic is empty")
	}
	readerConfig := k.buildReaderConfig()
	readerConfig.Topic = topic
	readerConfig.GroupTopics = []string{topic}
	reader := kafka.NewReader(readerConfig)
	defer reader.Close()
	return k.receive(ctx, reader, handler, rule)
}

func (k *kafkaReceiverBase) receive(ctx context.Context, reader *kafka.Reader, handler Handler, rule idempotent.KeyRule) error {
	for {
		select {
		case <-ctx.Done():
			return errors.New("receive stop FetchMessage for context done")
		default:
		}
		m, err := reader.FetchMessage(ctx)
		if err != nil {
			return err
		}

		h := make(map[string]string)
		if len(m.Headers) > 0 {
			for _, header := range m.Headers {
				h[header.Key] = string(header.Value)
			}
		}

		event := &event{
			key:       string(m.Key),
			value:     m.Value,
			headers:   h,
			topic:     m.Topic,
			partition: m.Partition,
			date:      m.Time,
			offset:    m.Offset,
		}

		if err := k.idempotentCheck(ctx, reader, &m, rule); err != nil {
			if idempotent.IsProcessedErr(err) {
				continue
			}

			return err
		}

		if err := func() error {
			var idempotentDel bool
			defer func() {
				if idempotentDel {
					k.idempotentDel(ctx, reader, &m, rule)
				}
			}()

			err = handler(context.Background(), event)
			if err != nil {
				idempotentDel = true
				if IsSkipErr(err) {
					return nil
				}

				return err
			}

			if err := reader.CommitMessages(ctx, m); err != nil {
				idempotentDel = true
				return err
			}

			return k.idempotentDone(ctx, reader, &m, rule)
		}(); err != nil {
			return err
		}

	}

	return nil
}

type kafkaReceiver struct {
	reader       *kafka.Reader
	idempotent   *idempotent.Idempotent
	receiverBase *kafkaReceiverBase
}

func (k *kafkaReceiver) Reader() *kafka.Reader {
	return k.reader
}

// ReceiveSyncIdempotent 同步方式接收消息并使用幂等
func (k *kafkaReceiver) ReceiveSyncIdempotent(ctx context.Context, handler Handler, rule idempotent.KeyRule) error {
	if k.reader.Config().GroupID == "" {
		return errors.New("undefined GroupID")
	}

	return k.receiverBase.receive(ctx, k.reader, handler, rule)

}

func (k *kafkaReceiver) ReceiveSync(ctx context.Context, handler Handler) error {
	if k.reader.Config().GroupID == "" {
		return errors.New("undefined GroupID")
	}

	return k.receiverBase.receive(ctx, k.reader, handler, nil)
}

func (k *kafkaReceiver) Close() error {
	return k.reader.Close()
}

func NewKafkaReceiver(c *Config) (Receiver, func(), error) {
	rbase, err := newkafkaReceiverBase(c)
	if err != nil {
		return nil, func() {}, err
	}

	readerConfig := rbase.buildReaderConfig()

	reader := kafka.NewReader(readerConfig)

	return &kafkaReceiver{
			reader:       reader,
			receiverBase: rbase,
		}, func() {
			reader.Close()
		}, nil
}

type kafkaSimpleReceiver struct {
	config       *Config
	idempotent   *idempotent.Idempotent
	schedule     ReceiveSyncScheduler
	retry        *KafkaRetryHandler
	receiverBase *kafkaReceiverBase
	KafkaService *KafkaService
}

func NewKafkaSimpleReceiver(c *Config, logger log.Logger, options ...ConfigOption) (SimpleReceiver, func(), error) {
	// 更改配置
	for _, option := range options {
		option(c)
	}
	if err := c.Read.ValidateReadConfig(); err != nil {
		return nil, func() {}, err
	}
	rbase, err := newkafkaReceiverBase(c)
	if err != nil {
		return nil, func() {}, err
	}

	retry, close := NewKafkaRetryHandler(c, logger)
	schedule := NewKafkaReceiveScheduler(logger)

	kafkaSvc := NewKafkaService(c.Read.Brokers, c)
	return &kafkaSimpleReceiver{
		retry:        retry,
		schedule:     schedule,
		config:       c,
		receiverBase: rbase,
		KafkaService: kafkaSvc,
	}, close, nil
}

func (k *kafkaSimpleReceiver) ReceiveSync(ctx context.Context) error {
	readConfig := k.config.Read
	topics := []string{}
	for topic := range readConfig.TopicReadConfig {
		topics = append(topics, topic)
	}
	topicPartitionCount, err := k.KafkaService.GetTopicPartition(topics...)
	if err != nil {
		return err
	}

	receiveHandler := func(topicReadConfig *TopicReadConfig) ScheduleHandler {
		var keyRule idempotent.KeyRule
		if *topicReadConfig.Idempotent {
			keyRule = topicReadConfig.IdempotentKeyRule
		}

		return func(ctx context.Context, topic string) error {
			return k.receiverBase.receiveWithNewReader(ctx, topic, k.retry.Handler, keyRule)
		}
	}
	var wg sync.WaitGroup
	for topic := range readConfig.TopicReadConfig {
		topic := topic
		topicConfig := readConfig.GetTopicReadConfig(topic)
		partitionCount := topicPartitionCount[topic]
		if partitionCount == 0 || !topicConfig.ParallelConfig.MatchPationCount {
			partitionCount = 1
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			k.schedule.Schedule(ctx, topic, partitionCount, receiveHandler(topicConfig))
		}()
	}

	wg.Wait()
	return nil
}

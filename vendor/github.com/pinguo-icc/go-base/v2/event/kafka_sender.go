package event

import (
	"context"
	"crypto/tls"
	"errors"
	"time"

	"github.com/segmentio/kafka-go"
	"github.com/segmentio/kafka-go/protocol"
	"github.com/segmentio/kafka-go/sasl/plain"
)

var _ Sender = (*kafkaSender)(nil)

type kafkaSender struct {
	writer            *kafka.Writer
	baseConfig        BaseConfig
	numPartitions     int
	replicationFactor int
	kafkaService      *KafkaService
}

func (s *kafkaSender) GenHeaders(ctx context.Context, message Event) []protocol.Header {
	h := make([]kafka.Header, 0, len(message.Headers()))
	for k, v := range message.Headers() {
		h = append(h, protocol.Header{
			Key:   k,
			Value: []byte(v),
		})
	}

	inSlice := func(s []protocol.Header, k string) bool {
		for _, v := range s {
			if v.Key == k {
				return true
			}
		}

		return false
	}

	if s.baseConfig.System != "" && !inSlice(h, headerSystem) {
		h = append(h, protocol.Header{
			Key:   headerSystem,
			Value: []byte(s.baseConfig.System),
		})
	}

	if s.baseConfig.SystemName != "" && !inSlice(h, headerSystemName) {
		h = append(h, protocol.Header{
			Key:   headerSystemName,
			Value: []byte(s.baseConfig.SystemName),
		})
	}

	return h
}

func (s *kafkaSender) Send(ctx context.Context, messages ...Event) error {
	if len(messages) == 0 {
		return errors.New("empty messages")
	}

	kms := make([]kafka.Message, 0, len(messages))
	topics := make(map[string]struct{})
	if s.writer.Topic != "" {
		topics[s.writer.Topic] = struct{}{}
	}
	for _, message := range messages {
		hL := len(message.Headers())
		h := make([]kafka.Header, 0, hL)
		if hL > 0 {
			h = s.GenHeaders(ctx, message)
		}

		km := kafka.Message{
			Key:     []byte(message.Key()),
			Value:   message.Value(),
			Headers: h,
			Topic:   s.writer.Topic,
		}

		if me, ok := message.(*event); ok {
			if me.topic != "" {
				km.Topic = me.topic
				topics[me.topic] = struct{}{}
			}

			if me.partition > 0 {
				km.Partition = me.partition
			}
		}

		kms = append(kms, km)
	}

	createTopicRetry := false
	sendTryNum := 0
	sendTryMax := 10
	sleepInterval := 1 * time.Second

startWrite:

	err := s.writer.WriteMessages(ctx, kms...)
	if createTopicRetry && kafka.UnknownTopicOrPartition == err {
		// 如果新创建了主题，但是写入失败，则重试
		sendTryNum++
		if sendTryNum >= sendTryMax {
			return err
		}
		time.Sleep(sleepInterval)
		goto startWrite
	}

	if !createTopicRetry && kafka.UnknownTopicOrPartition == err {
		cErr := s.kafkaService.CreateTopic(topics, s.numPartitions, s.replicationFactor)
		// kafka.InvalidTopic 已存在的主题会报这个错误，需要确认真正无效的主题名
		if cErr != nil && cErr != kafka.InvalidTopic {
			return cErr
		}

		// 第一次创建完成后等待同步时间
		time.Sleep(sleepInterval)
		createTopicRetry = true

		goto startWrite
	}

	return err
}

func (s *kafkaSender) Close() error {
	return s.writer.Close()

}

func NewKafkaSender(c *Config) (Sender, func()) {
	write := &kafka.Writer{}
	if c.Write.Topic != "" {
		write.Topic = c.Write.Topic
	}
	if c.Write.WriteBackoffMax > 0 {
		write.WriteBackoffMax = c.Write.WriteBackoffMax
	}
	if c.Write.WriteBackoffMin > 0 {
		write.WriteBackoffMin = c.Write.WriteBackoffMin
	}
	if c.Write.MaxAttempts > 0 {
		write.MaxAttempts = c.Write.MaxAttempts
	}

	if c.Write.BatchSize > 0 {
		write.BatchSize = c.Write.BatchSize
	}

	if c.Write.BatchBytes > 0 {
		write.BatchBytes = c.Write.BatchBytes
	}

	if c.Write.BatchTimeout > 0 {
		write.BatchTimeout = c.Write.BatchTimeout
	}

	if c.Write.ReadTimeout > 0 {
		write.ReadTimeout = c.Write.ReadTimeout
	}

	if c.Write.WriteTimeout > 0 {
		write.WriteTimeout = c.Write.WriteTimeout
	}

	if c.Write.RequiredAcks != nil {
		write.RequiredAcks = kafka.RequiredAcks(*c.Write.RequiredAcks)
	}
	if c.Base.UserName != "" && c.Base.Password != "" {
		mechanism := plain.Mechanism{
			Username: c.Base.UserName,
			Password: c.Base.Password,
		}
		write.Transport = &kafka.Transport{
			SASL: mechanism,
			TLS:  &tls.Config{InsecureSkipVerify: true},
		}
	}
	if c.Write.Transport != nil {
		write.Transport = c.kafkaWriter.Transport
	}

	numPartitions := 1
	if c.Write.NumPartitions > 0 {
		numPartitions = c.Write.NumPartitions
	}

	replicationFactor := 1
	if c.Write.ReplicationFactor > 0 {
		replicationFactor = c.Write.ReplicationFactor
	}

	if c.kafkaWriter != nil {
		write = c.kafkaWriter
	}

	write.Addr = kafka.TCP(c.Write.Addr...)

	if write.Balancer == nil {
		write.Balancer = &kafka.ReferenceHash{}
	}
	kafkaSvc := NewKafkaService(c.Write.Addr, c)
	return &kafkaSender{writer: write, baseConfig: c.Base, numPartitions: numPartitions, replicationFactor: replicationFactor, kafkaService: kafkaSvc}, func() {
		write.Close()
	}
}

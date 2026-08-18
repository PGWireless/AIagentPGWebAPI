package event

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"time"

	"github.com/go-kratos/kratos/v2/log"
)

type KafkaRetryHandler struct {
	Sender          Sender
	TopicReadConfig map[string]*TopicReadConfig
	ReadGroupID     string
	logger          log.Logger
}

func NewKafkaRetryHandler(config *Config, logger log.Logger) (*KafkaRetryHandler, func()) {
	readConfig := config.Read
	topicReadConfigs := map[string]*TopicReadConfig{}
	sender, close := NewKafkaSender(config)
	for topic := range readConfig.TopicReadConfig {
		topicReadConfigs[topic] = readConfig.GetTopicReadConfig(topic)
	}

	return &KafkaRetryHandler{
		logger:          logger,
		Sender:          sender,
		TopicReadConfig: topicReadConfigs,
		ReadGroupID:     config.Read.GroupID,
	}, close
}

func (h *KafkaRetryHandler) Handler(ctx context.Context, event Event) error {
	logger := log.WithContext(ctx, h.logger)
	topic := event.Topic()
	topicConfig := h.TopicReadConfig[topic]
	retryConsumerGroupID := event.RetryConsumerGroupID(event.Topic())
	if retryConsumerGroupID != "" && (retryConsumerGroupID != h.ReadGroupID || !topicConfig.RetryConfig.CanRetry()) {
		// 重试消息消费者不匹配或未开启重试，不重试
		logger.Log(log.LevelInfo,
			"method", "Handler",
			"topic", topic,
			"key", event.Key(),
			"msg", fmt.Sprintf("重试消息消费者(%s)不匹配或未开启重试(%t)，不重试", retryConsumerGroupID, topicConfig.RetryConfig.CanRetry()))
		return nil
	}

	err := topicConfig.Handler(ctx, event)
	if err == nil {
		return nil
	}

	retriedCount := event.RetriedCount(topic) + 1
	// 不重试且不进入死信队列
	if errors.Is(err, ErrNoRetryWithoutDeadLetterQueue) {
		logger.Log(log.LevelWarn,
			"method", "Handler",
			"topic", topic,
			"key", event.Key(),
			"msg", "不重试且不进入死信队列",
			"err", err)
		return nil
	}

	deadletterQueue := topicConfig.RetryConfig.deadLetterTopic
	// topic-consumerGroupID-retriedCount
	value := func(msg string) string {
		return fmt.Sprintf("%s %s", time.Now().Format(time.RFC3339), msg)
	}
	// 不再重试且进入死信队列
	if errors.Is(err, ErrNoRetryWithDeadLetterQueue) {
		h.sendKafka(ctx, deadletterQueue, event,
			WithHeaderKey(buildEventRetriedCountHeaderKey(topic), fmt.Sprintf("%d", retriedCount)),
			WithHeaderKey(buildEventRetryConsumerGroupIDHeaderKey(topic), h.ReadGroupID),
			WithHeaderKey(fmt.Sprintf("%s-%s-%d", event.Topic(), h.ReadGroupID, retriedCount), value(err.Error())))

		logger.Log(log.LevelWarn,
			"method", "Handler",
			"topic", topic,
			"key", event.Key(),
			"msg", "不再重试且进入死信队列",
			"err", err)
		return nil
	}

	// 尝试重试
	if retriedCount < int32(topicConfig.RetryConfig.MaxRetryCount+1) {
		// 重新进入当前队列
		h.sendKafka(ctx, event.Topic(), event,
			WithHeaderKey(buildEventRetriedCountHeaderKey(topic), fmt.Sprintf("%d", retriedCount)),
			WithHeaderKey(buildEventRetryConsumerGroupIDHeaderKey(topic), h.ReadGroupID),
			WithHeaderKey(fmt.Sprintf("%s-%s-%d", event.Topic(), h.ReadGroupID, retriedCount), value(err.Error())))

		logger.Log(log.LevelWarn,
			"method", "Handler",
			"topic", topic,
			"key", event.Key(),
			"msg", fmt.Sprintf("当前执行次数%d(最大%d),重新进去当前队列", retriedCount, topicConfig.RetryConfig.MaxRetryCount+1),
			"err", err)
		return nil
	}

	h.sendKafka(ctx, deadletterQueue, event,
		WithHeaderKey(buildEventRetriedCountHeaderKey(topic), fmt.Sprintf("%d", retriedCount)),
		WithHeaderKey(buildEventRetryConsumerGroupIDHeaderKey(topic), h.ReadGroupID),
		WithHeaderKey(fmt.Sprintf("%s-%s-%d", event.Topic(), h.ReadGroupID, retriedCount), value(err.Error())))

	logger.Log(log.LevelWarn,
		"method", "Handler",
		"topic", topic,
		"key", event.Key(),
		"msg", fmt.Sprintf("当前执行次数%d(最大%d),进入死信队列", retriedCount, topicConfig.RetryConfig.MaxRetryCount+1),
		"err", err)
	return nil
}

func (h *KafkaRetryHandler) sendKafka(ctx context.Context, topic string, event Event, headerkv ...Option) {
	logger := log.WithContext(ctx, h.logger)
	opts := []Option{}
	opts = append(opts, WithDate(event.Date()))
	opts = append(opts, WithTopic(topic))
	opts = append(opts, WithHeaders(event.Headers()))
	opts = append(opts, headerkv...)

	data := NewEvent(event.Value(), event.Key(), opts...)

	for i := 1; i <= 3; i++ {
		if err := h.Sender.Send(ctx, data); err != nil {
			logger.Log(log.LevelError,
				"method", "sendKafka.Send",
				"msg", fmt.Sprintf("第%d此发送消息失败", i+1),
				"err", err)
			time.Sleep(time.Duration(i) * time.Second)
			continue
		}
		return
	}

	eventb, err := json.Marshal(event)
	if err != nil {
		logger.Log(log.LevelError,
			"method", "sendKafka.Marshal(event)",
			"msg", "kafka消息发送失败,序列化event报错",
			"topic", topic,
			"err", err)
		return
	}

	logger.Log(log.LevelError,
		"method", "sendKafka.Send",
		"msg", "kafka消息发送失败",
		"topic", topic,
		"data", string(eventb),
	)
}

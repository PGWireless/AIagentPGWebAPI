package event

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/pinguo-icc/go-base/v2/event/idempotent"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

const (
	headerTraceID              = "traceID"
	headerSystem               = "system"
	headerSystemName           = "systemName"
	headerRetriedCount         = "retriedCount"
	headerRetryConsumerGroupID = "retryConsumerGroupID"
)

// Event 事件
type Event interface {
	Key() string
	Value() []byte
	Headers() map[string]string
	Topic() string
	Partition() int
	Date() time.Time
	Offset() int64
	RetriedCount(topic string) int32
	RetryConsumerGroupID(topic string) string
	RetryTopicConsumerGroupID() map[string]string
}

// Handler Receiver 回调函数
type Handler func(context.Context, Event) error

// Sender 消息发送者
type Sender interface {
	Send(ctx context.Context, msg ...Event) error
	Close() error
}

// Receiver 消息接收者
type Receiver interface {
	ReceiveSync(ctx context.Context, handler Handler) error
	ReceiveSyncIdempotent(ctx context.Context, handler Handler, rule idempotent.KeyRule) error
	Close() error
}

type SimpleReceiver interface {
	ReceiveSync(ctx context.Context) error
}

var _ Event = (*event)(nil)

type event struct {
	key       string
	value     []byte
	headers   map[string]string
	topic     string
	partition int
	date      time.Time
	offset    int64
}

func (m *event) Key() string {
	return m.key
}

func (m *event) Value() []byte {
	return m.value
}

func (m *event) Headers() map[string]string {
	return m.headers
}

func (m *event) Topic() string {
	return m.topic
}

func (m *event) Partition() int {
	return m.partition
}

func (m *event) Date() time.Time {
	return m.date
}
func (m *event) Offset() int64 {
	return m.offset
}

func buildEventRetriedCountHeaderKey(topic string) string {
	return fmt.Sprintf("%s-%s", topic, headerRetriedCount)
}
func buildEventRetryConsumerGroupIDHeaderKey(topic string) string {
	return fmt.Sprintf("%s-%s", topic, headerRetryConsumerGroupID)
}
func (m *event) RetriedCount(topic string) int32 {
	retriedCount, ok := m.headers[buildEventRetriedCountHeaderKey(topic)]
	if !ok {
		return 0
	}
	val, err := strconv.Atoi(retriedCount)
	if err != nil {
		return 0
	}

	return int32(val)
}
func (m *event) RetryConsumerGroupID(topic string) string {
	return m.headers[buildEventRetryConsumerGroupIDHeaderKey(topic)]
}

// 获取重试topic和消费者组id
func (m *event) RetryTopicConsumerGroupID() map[string]string {
	res := map[string]string{}
	for k, v := range m.headers {
		if strings.HasSuffix(k, headerRetryConsumerGroupID) {
			topic := strings.TrimSuffix(k, "-"+headerRetryConsumerGroupID)
			res[topic] = v
		}
	}
	return res
}

func NewEvent(value []byte, key string, opts ...Option) Event {
	e := &event{
		key:   key,
		value: value,
	}

	for _, opt := range opts {
		opt(e)
	}

	return e
}

type Option func(e *event)

func WithTopic(topic string) Option {
	return func(e *event) {
		if topic != "" {
			e.topic = topic
		}
	}
}

func WithDate(date time.Time) Option {
	return func(e *event) {
		if !date.IsZero() {
			e.date = date
		}
	}
}

func WithHeaders(headers map[string]string) Option {
	return func(e *event) {
		if len(headers) == 0 {
			return
		}

		if len(e.headers) == 0 {
			e.headers = make(map[string]string)
		}

		for k, v := range headers {
			e.headers[k] = v
		}

	}
}

func WithHeaderKey(key, value string) Option {
	return func(e *event) {
		if key == "" || value == "" {
			return
		}

		if len(e.headers) == 0 {
			e.headers = make(map[string]string)
		}

		e.headers[key] = value

	}
}

func WithHeaderTrackID(trackID string) Option {
	return WithHeaderKey(headerTraceID, trackID)
}

func WithPartition(partition int) Option {
	return func(e *event) {
		e.partition = partition
	}
}

type ProtoJSONUnmarshalOption func(*protojson.UnmarshalOptions)

func WithProtoJSONUnmarshalDiscardUnknown(v bool) ProtoJSONUnmarshalOption {
	return func(uo *protojson.UnmarshalOptions) {
		uo.DiscardUnknown = v
	}
}

func ProtoJSONUnmarshal(b []byte, m proto.Message, options ...ProtoJSONUnmarshalOption) error {
	opt := &protojson.UnmarshalOptions{DiscardUnknown: true}
	for _, fn := range options {
		fn(opt)
	}
	if err := opt.Unmarshal(b, m); err != nil {
		return err
	}

	return nil
}

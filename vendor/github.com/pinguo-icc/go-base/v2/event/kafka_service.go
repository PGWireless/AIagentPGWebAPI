package event

import (
	"crypto/tls"
	"net"
	"strconv"

	"github.com/segmentio/kafka-go"
	"github.com/segmentio/kafka-go/sasl/plain"
)

type KafkaService struct {
	addr   []string
	dialer *kafka.Dialer
}

func NewKafkaService(addr []string, c *Config) *KafkaService {
	dialer := kafka.DefaultDialer
	if c.Base.UserName != "" && c.Base.Password != "" {
		dialer = &kafka.Dialer{
			DualStack: true,
			SASLMechanism: plain.Mechanism{
				Username: c.Base.UserName,
				Password: c.Base.Password,
			},
			TLS: &tls.Config{InsecureSkipVerify: true},
		}
	}

	return &KafkaService{addr: addr, dialer: dialer}
}

func (svc *KafkaService) CreateTopic(topics map[string]struct{}, numPartitions, replicationFactor int) error {
	conn, err := svc.dialer.Dial("tcp", svc.addr[0])
	if err != nil {
		return err
	}
	defer conn.Close()

	controller, err := conn.Controller()
	if err != nil {
		return err
	}

	var controllerConn *kafka.Conn

	controllerConn, err = svc.dialer.Dial("tcp", net.JoinHostPort(controller.Host, strconv.Itoa(controller.Port)))
	if err != nil {
		return err
	}
	defer controllerConn.Close()

	topicConfigs := make([]kafka.TopicConfig, 0, len(topics))

	for topic := range topics {
		topicConfigs = append(topicConfigs, kafka.TopicConfig{
			Topic:             topic,
			NumPartitions:     numPartitions,
			ReplicationFactor: replicationFactor,
		})
	}

	return controllerConn.CreateTopics(topicConfigs...)
}
func (svc *KafkaService) GetTopicPartition(topic ...string) (map[string]int, error) {
	conn, err := svc.dialer.Dial("tcp", svc.addr[0])
	if err != nil {
		return nil, err
	}
	defer conn.Close()

	controller, err := conn.Controller()
	if err != nil {
		return nil, err
	}

	var controllerConn *kafka.Conn

	controllerConn, err = svc.dialer.Dial("tcp", net.JoinHostPort(controller.Host, strconv.Itoa(controller.Port)))
	if err != nil {
		return nil, err
	}
	defer controllerConn.Close()

	partitions, err := controllerConn.ReadPartitions(topic...)
	if err != nil {
		return nil, err
	}
	res := map[string]int{}
	for _, v := range partitions {
		count, ok := res[v.Topic]
		if !ok {
			count = 0
		}
		count++
		res[v.Topic] = count
	}

	return res, nil

}

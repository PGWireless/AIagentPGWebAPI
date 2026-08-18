package idempotent

import (
	"fmt"

	"github.com/segmentio/kafka-go"
)

type KeyRule interface {
	Key(groupID string, message *kafka.Message) string
}

func NewKeyRuleOffset() KeyRule {
	return &KeyRuleOffset{}
}

type KeyRuleOffset struct {
}

func (k *KeyRuleOffset) Key(groupID string, message *kafka.Message) string {
	return "KeyRuleOffset-" + groupID + "-" + message.Topic + fmt.Sprintf("-%d-%d", message.Partition, message.Offset)
}

func NewKeyRuleKey() KeyRule {
	return &KeyRuleOffset{}
}

type KeyRuleKey struct {
}

func (k *KeyRuleKey) Key(groupID string, message *kafka.Message) string {
	return "KeyRuleKey-" + groupID + "-" + message.Topic + "-" + string(message.Key)
}

func NewKeyRuleHeader(headerField string) KeyRule {
	return &KeyRuleHeader{field: headerField}
}

type KeyRuleHeader struct {
	field string
}

func (k *KeyRuleHeader) Key(groupID string, message *kafka.Message) string {
	hKey := ""
	for _, header := range message.Headers {
		if header.Key == k.field {
			hKey = string(header.Value)
		}
	}

	if hKey == "" {
		return ""
	}

	return "KeyRuleHeader-" + groupID + "-" + message.Topic + "-" + hKey
}

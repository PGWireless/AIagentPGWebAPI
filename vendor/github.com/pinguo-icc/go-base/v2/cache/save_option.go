package cache

import (
	"math/rand"
	"time"
)

type SaveOption struct {
	*KeyPrefix
	TTL              *time.Duration
	TTLOffset        *int
	DisableTTLOffset *bool
	Marshaler
}

func Save() *SaveOption { return &SaveOption{} }

func (so *SaveOption) SetKeyPrefix(prefix string) *SaveOption {
	p := KeyPrefix(prefix)
	so.KeyPrefix = &p

	return so
}

func (so *SaveOption) SetTTL(ttl time.Duration) *SaveOption {
	so.TTL = &ttl

	return so
}

func (so *SaveOption) SetTTLOffset(sec int) *SaveOption {
	so.TTLOffset = &sec

	return so
}

func (so *SaveOption) SetMarshaler(m Marshaler) *SaveOption {
	so.Marshaler = m

	return so
}

func (so *SaveOption) SetDisableTTLOffset(disable bool) *SaveOption {
	so.DisableTTLOffset = &disable

	return so
}

func (so *SaveOption) RealTTL() time.Duration {
	if so.TTL == nil {
		return time.Duration(0)
	}

	if so.TTLOffset == nil || *so.TTLOffset < minTTLOffset {
		return *so.TTL
	}

	if so.DisableTTLOffset != nil && *so.DisableTTLOffset {
		return *so.TTL
	}
	rand.Seed(time.Now().UnixNano())
	n := rand.Int63n(int64(*so.TTLOffset))

	return *so.TTL + time.Duration(n)*time.Second
}

func MergeSaveOptions(opts ...*SaveOption) *SaveOption {
	o := &SaveOption{}
	for _, opt := range opts {
		if opt == nil {
			continue
		}

		if opt.KeyPrefix != nil {
			o.KeyPrefix = opt.KeyPrefix
		}
		if opt.TTL != nil {
			o.TTL = opt.TTL
		}
		if opt.TTLOffset != nil {
			o.TTLOffset = opt.TTLOffset
		}
		if opt.Marshaler != nil {
			o.Marshaler = opt.Marshaler
		}
		if opt.DisableTTLOffset != nil {
			o.DisableTTLOffset = opt.DisableTTLOffset
		}
	}

	return o
}

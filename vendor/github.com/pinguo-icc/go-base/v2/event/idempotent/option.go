package idempotent

type Option func(config *Config)

func WithTopic(topic string) Option {
	return func(e *Config) {
		if topic != "" {
		}
	}
}

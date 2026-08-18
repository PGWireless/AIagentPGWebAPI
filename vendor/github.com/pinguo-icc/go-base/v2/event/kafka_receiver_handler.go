package event

import (
	"context"
	"time"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/go-kratos/kratos/v2/middleware/tracing"
	"go.opentelemetry.io/otel/trace"
)

func newCarrier() *carrier {
	return &carrier{
		data: map[string]string{},
	}
}

type carrier struct {
	data map[string]string
}

func (c *carrier) Get(key string) string {
	return c.data[key]
}

func (c *carrier) Set(key string, value string) {
	c.data[key] = value
}

func (c *carrier) Keys() []string {
	return []string{}
}

func EventHandlerWithTrace(provider trace.TracerProvider, handler Handler) Handler {
	return func(ctx context.Context, e Event) error {
		tracer := tracing.NewTracer(trace.SpanKindServer, tracing.WithTracerProvider(provider))
		car := newCarrier()
		car.Set("topic", e.Topic())
		ctx, span := tracer.Start(ctx, e.Key(), car)
		defer func() { tracer.End(ctx, span, "", nil) }()
		return handler(ctx, e)
	}
}

func EventHandlerWithLog(logger log.Logger, handler Handler) Handler {
	return func(ctx context.Context, e Event) error {
		lg := log.WithContext(ctx, logger)
		lg.Log(log.LevelInfo,
			"topic", e.Topic(),
			"partion", e.Partition(),
			"offset", e.Offset(),
			"key", e.Key(),
			"headers", e.Headers(),
			"createdAt", e.Date().Format(time.RFC3339),
		)

		if err := handler(ctx, e); err != nil {
			lg.Log(log.LevelInfo,
				"topic", e.Topic(),
				"partion", e.Partition(),
				"offset", e.Offset(),
				"key", e.Key(),
				"headers", e.Headers(),
				"createdAt", e.Date().Format(time.RFC3339),
				"err", err,
			)
			return err
		}

		return nil
	}
}

func EventHandlerWithTraceLog(logger log.Logger, provider trace.TracerProvider, handler Handler) Handler {
	return EventHandlerWithTrace(provider, EventHandlerWithLog(logger, handler))
}

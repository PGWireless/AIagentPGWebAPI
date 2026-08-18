package trace

import (
	"context"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/trace"
)

func NewFactory(cfg *Config) *Factory {
	return &Factory{
		cfg:          cfg,
		noopProvider: trace.NewNoopTracerProvider(),
	}
}

type Factory struct {
	cfg          *Config
	noopProvider trace.TracerProvider
}

func (s *Factory) Debug(ctx context.Context, name string) (context.Context, trace.Tracer, trace.Span) {
	var t trace.Tracer
	if s.cfg.Level != LevelDebug {
		t = s.noopProvider.Tracer(name)
	} else {
		t = otel.Tracer(name)
	}
	ctx2, span := t.Start(ctx, name)
	return ctx2, t, span
}

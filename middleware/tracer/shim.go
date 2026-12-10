package tracer

import (
	"context"

	oteltracer "github.com/alexferl/zerohttp-contrib/middleware/tracer/otel"

	otelTrace "go.opentelemetry.io/otel/trace"
)

// OTelTracer is the legacy name for the OpenTelemetry leaf's Tracer type.
type OTelTracer = oteltracer.Tracer

// OTelSpan is the legacy name for the OpenTelemetry leaf's Span type.
type OTelSpan = oteltracer.Span

// NewOTelTracer creates a new tracer wrapping the provided OpenTelemetry
// tracer.
func NewOTelTracer(tracer otelTrace.Tracer) *OTelTracer {
	return oteltracer.New(tracer)
}

// NewHTTPDefault creates a new tracer with a default OTLP/HTTP exporter.
func NewHTTPDefault(ctx context.Context, serviceName, endpoint string, insecure bool) (*OTelTracer, func(), error) {
	return oteltracer.NewHTTPDefault(ctx, serviceName, endpoint, insecure)
}

// NewGRPCDefault creates a new tracer with a default OTLP/gRPC exporter.
func NewGRPCDefault(ctx context.Context, serviceName, endpoint string, insecure bool) (*OTelTracer, func(), error) {
	return oteltracer.NewGRPCDefault(ctx, serviceName, endpoint, insecure)
}

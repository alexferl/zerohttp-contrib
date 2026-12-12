package tracer

import (
	"context"
	"fmt"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.26.0"
	otelTrace "go.opentelemetry.io/otel/trace"
	"go.zerohttp.dev/zerohttp/v2/trace"
)

// Tracer wraps OpenTelemetry tracer for zerohttp.
type Tracer struct {
	tracer otelTrace.Tracer
}

// New creates a new Tracer wrapping the provided OpenTelemetry tracer.
func New(tracer otelTrace.Tracer) *Tracer {
	return &Tracer{tracer: tracer}
}

// NewHTTPDefault creates a new Tracer with default OTLP HTTP exporter setup.
// It configures a tracer provider with the given service name and endpoint.
// Returns the tracer, a shutdown function to flush and close the provider, and any error.
func NewHTTPDefault(ctx context.Context, serviceName, endpoint string, insecure bool) (*Tracer, func(), error) {
	opts := []otlptracehttp.Option{
		otlptracehttp.WithEndpoint(endpoint),
	}
	if insecure {
		opts = append(opts, otlptracehttp.WithInsecure())
	}
	exporter, err := otlptracehttp.New(ctx, opts...)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to create trace exporter: %w", err)
	}

	provider := sdktrace.NewTracerProvider(
		sdktrace.WithBatcher(exporter),
		sdktrace.WithResource(resource.NewWithAttributes(
			semconv.SchemaURL,
			semconv.ServiceNameKey.String(serviceName),
		)),
	)

	otel.SetTracerProvider(provider)

	tracer := provider.Tracer("zerohttp")
	shutdown := func() {
		_ = provider.Shutdown(ctx)
	}

	return New(tracer), shutdown, nil
}

// NewGRPCDefault creates a new Tracer with default OTLP gRPC exporter setup.
// It configures a tracer provider with the given service name and endpoint.
// Returns the tracer, a shutdown function to flush and close the provider, and any error.
func NewGRPCDefault(ctx context.Context, serviceName, endpoint string, insecure bool) (*Tracer, func(), error) {
	opts := []otlptracegrpc.Option{
		otlptracegrpc.WithEndpoint(endpoint),
	}
	if insecure {
		opts = append(opts, otlptracegrpc.WithInsecure())
	}
	exporter, err := otlptracegrpc.New(ctx, opts...)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to create trace exporter: %w", err)
	}

	provider := sdktrace.NewTracerProvider(
		sdktrace.WithBatcher(exporter),
		sdktrace.WithResource(resource.NewWithAttributes(
			semconv.SchemaURL,
			semconv.ServiceNameKey.String(serviceName),
		)),
	)

	otel.SetTracerProvider(provider)

	tracer := provider.Tracer("zerohttp")
	shutdown := func() {
		_ = provider.Shutdown(ctx)
	}

	return New(tracer), shutdown, nil
}

// Start creates a new span and returns the updated context.
//
// If ctx carries a zerohttp trace context (for example the one extracted from
// an incoming traceparent header by zerohttp's tracer middleware) and has no
// active OpenTelemetry span, the trace context is converted to an
// OpenTelemetry remote parent so the new span joins the caller's trace. When
// ctx already carries an active span, that span stays the parent; otherwise a
// nested Start would detach the child from its actual parent and re-parent it
// to the incoming caller. Attributes supplied through trace.WithAttributes are
// applied to the span, and the returned context contains both the
// OpenTelemetry span and the zerohttp span.
func (t *Tracer) Start(ctx context.Context, name string, opts ...trace.SpanOption) (context.Context, trace.Span) {
	if !otelTrace.SpanContextFromContext(ctx).IsValid() {
		if tc, ok := trace.TraceContextFromContext(ctx); ok {
			if sc := spanContextFromTraceContext(tc); sc.IsValid() {
				ctx = otelTrace.ContextWithSpanContext(ctx, sc)
			}
		}
	}

	ctx, otelSpan := t.tracer.Start(ctx, name)
	if attrs := trace.AttributesFromSpanOptions(opts...); len(attrs) > 0 {
		otelSpan.SetAttributes(toOtelAttributes(attrs)...)
	}

	span := &Span{span: otelSpan}
	return trace.ContextWithSpan(ctx, span), span
}

// spanContextFromTraceContext converts a W3C trace context into an
// OpenTelemetry remote span context.
func spanContextFromTraceContext(tc trace.TraceContext) otelTrace.SpanContext {
	if !tc.Valid() {
		return otelTrace.SpanContext{}
	}
	traceID, err := otelTrace.TraceIDFromHex(tc.TraceID)
	if err != nil {
		return otelTrace.SpanContext{}
	}
	spanID, err := otelTrace.SpanIDFromHex(tc.SpanID)
	if err != nil {
		return otelTrace.SpanContext{}
	}
	traceState, _ := otelTrace.ParseTraceState(tc.TraceState)
	return otelTrace.NewSpanContext(otelTrace.SpanContextConfig{
		TraceID:    traceID,
		SpanID:     spanID,
		TraceFlags: otelTrace.TraceFlags(tc.Flags),
		TraceState: traceState,
		Remote:     true,
	})
}

// Span wraps an OpenTelemetry span for zerohttp.
type Span struct {
	span otelTrace.Span
}

// End completes the span.
func (s *Span) End() { s.span.End() }

// SetStatus sets the status of the span.
func (s *Span) SetStatus(code trace.Code, desc string) { s.span.SetStatus(toOtelCode(code), desc) }

// RecordError records an error as an exception on the span.
func (s *Span) RecordError(err error, opts ...trace.ErrorOption) {
	var otelOpts []otelTrace.EventOption
	if attrs := trace.AttributesFromErrorOptions(opts...); len(attrs) > 0 {
		otelOpts = append(otelOpts, otelTrace.WithAttributes(toOtelAttributes(attrs)...))
	}
	s.span.RecordError(err, otelOpts...)
}

// SetAttributes adds attributes to the span.
func (s *Span) SetAttributes(attrs ...trace.Attribute) {
	for _, attr := range attrs {
		s.span.SetAttributes(toOtelAttribute(attr))
	}
}

func toOtelAttributes(attrs []trace.Attribute) []attribute.KeyValue {
	out := make([]attribute.KeyValue, len(attrs))
	for i, attr := range attrs {
		out[i] = toOtelAttribute(attr)
	}
	return out
}

func toOtelAttribute(attr trace.Attribute) attribute.KeyValue {
	switch v := attr.Value.(type) {
	case string:
		return attribute.String(attr.Key, v)
	case int:
		return attribute.Int(attr.Key, v)
	case int64:
		return attribute.Int64(attr.Key, v)
	case float64:
		return attribute.Float64(attr.Key, v)
	case bool:
		return attribute.Bool(attr.Key, v)
	default:
		return attribute.String(attr.Key, "")
	}
}

func toOtelCode(code trace.Code) codes.Code {
	switch code {
	case trace.CodeOk:
		return codes.Ok
	case trace.CodeError:
		return codes.Error
	default:
		return codes.Unset
	}
}

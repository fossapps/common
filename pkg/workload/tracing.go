package workload

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"strings"

	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/resource"
	"go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.45.0"
)

// WithTracing traces HTTP requests with OpenTelemetry, and exports all spans over OTLP. Exporting is only enabled if
// TRACING_EXPORTER is set, to any value. TRACING_COLLECTOR_ENDPOINT is the collector's URL, whose scheme selects the
// protocol: http, https, grpc or grpcs.
//
// When exporting is enabled, it replaces the global tracer provider and propagator. With an invalid endpoint, it logs a
// warning and the service runs without exporting.
func (w *Workload) WithTracing(ctx context.Context) *Workload {
	w.middlewares = append(w.middlewares, otelhttp.NewMiddleware(w.config.Name))

	// also add a tracing middleware.
	if os.Getenv("TRACING_EXPORTER") == "" {
		w.logger.Warn("TRACING_EXPORTER is not set, tracing disabled")

		return w
	}
	exporter, err := getConfiguredTraceExporter(ctx, os.Getenv("TRACING_COLLECTOR_ENDPOINT"))
	if err != nil {
		w.logger.Warn("failed initializing exporter, tracing disabled", "err", err.Error())

		return w
	}
	provider := trace.NewTracerProvider(
		trace.WithBatcher(exporter),
		trace.WithResource(resource.NewWithAttributes(
			semconv.SchemaURL,
			semconv.ServiceName(w.config.Name),
			semconv.ServiceVersion(w.config.Version),
		)),
	)
	otel.SetTracerProvider(provider)
	otel.SetTextMapPropagator(propagation.TraceContext{})

	w.WithCleanups(func(err error) { //nolint:contextcheck // it's a cleanup step
		const timeout = defaultReadHeaderTimeout
		ctx, cancel := context.WithTimeout(context.Background(), timeout)
		defer cancel()
		_ = provider.ForceFlush(ctx)
		_ = provider.Shutdown(ctx)
	})

	return w
}

func getConfiguredTraceExporter(ctx context.Context, endpoint string) (*otlptrace.Exporter, error) {
	endpointURL := endpoint
	if !strings.Contains(endpointURL, "://") {
		endpointURL = "http://" + endpointURL
	}

	collectorURL, err := url.Parse(endpointURL)
	if err != nil || collectorURL.Host == "" {
		return nil, fmt.Errorf("invalid tracing collector endpoint %q", endpoint)
	}

	switch collectorURL.Scheme {
	case "http", "https":
		exporter, err := otlptracehttp.New(ctx, otlptracehttp.WithEndpointURL(endpointURL))
		if err != nil {
			return nil, fmt.Errorf("HTTP trace exporter initialization failed: %w", err)
		}

		return exporter, nil
	case "grpc", "grpcs":
		grpcURL := "http://" + collectorURL.Host
		if collectorURL.Scheme == "grpcs" {
			grpcURL = "https://" + collectorURL.Host
		}

		exporter, err := otlptracegrpc.New(ctx, otlptracegrpc.WithEndpointURL(grpcURL))
		if err != nil {
			return nil, fmt.Errorf("gRPC trace exporter initialization failed: %w", err)
		}

		return exporter, nil
	default:
		return nil, fmt.Errorf("unsupported tracing collector endpoint scheme %q", collectorURL.Scheme)
	}
}

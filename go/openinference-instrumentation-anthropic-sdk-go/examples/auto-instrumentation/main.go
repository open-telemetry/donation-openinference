// Auto-instrumentation example: every call to client.Messages.New
// emits an OpenInference LLM span automatically via the SDK middleware.
//
// Run with either backend:
//
//	# Any OTLP backend
//	OTEL_EXPORTER_OTLP_ENDPOINT=... OTEL_EXPORTER_OTLP_HEADERS=... ANTHROPIC_API_KEY=... \
//	  go run . -backend=otlp
//
//	# Self-hosted Phoenix (default localhost:6006)
//	ANTHROPIC_API_KEY=... go run . -backend=phoenix
//
// See ../manual-instrumentation/ for the manual-span pattern using
// semconv constants directly.
package main

import (
	"context"
	"crypto/tls"
	"flag"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/anthropics/anthropic-sdk-go"
	"github.com/anthropics/anthropic-sdk-go/option"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"

	anthropicotel "github.com/Arize-ai/openinference/go/openinference-instrumentation-anthropic-sdk-go"
)

func main() {
	backend := flag.String("backend", "phoenix", "where to send traces: otlp | phoenix")
	flag.Parse()

	ctx := context.Background()
	tp, err := newTracerProvider(ctx, *backend)
	if err != nil {
		log.Printf("tracer setup: %v", err)
		return
	}
	defer func() {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = tp.Shutdown(shutdownCtx)
	}()

	// One line wires up the auto-instrumentor: every /v1/messages call
	// emits an LLM-kind span with the OpenInference attributes.
	client := anthropic.NewClient(
		option.WithMiddleware(anthropicotel.Middleware(tp.Tracer("anthropic-auto-example"))),
	)

	resp, err := client.Messages.New(ctx, anthropic.MessageNewParams{
		Model:     "claude-3-5-sonnet-latest",
		MaxTokens: 100,
		Messages: []anthropic.MessageParam{
			anthropic.NewUserMessage(anthropic.NewTextBlock("In one sentence, what is observability?")),
		},
	})
	if err != nil {
		log.Printf("anthropic: %v", err)
		return
	}
	for _, block := range resp.Content {
		log.Println(block.Text)
	}
}

// newTracerProvider builds the OTel TracerProvider for the requested
// backend. The "otlp" backend uses an OTLP/HTTP exporter pointed at the
// endpoint from OTEL_EXPORTER_OTLP_ENDPOINT with any auth headers from
// OTEL_EXPORTER_OTLP_HEADERS; Phoenix uses the same exporter but against
// the local Phoenix collector.
func newTracerProvider(ctx context.Context, backend string) (*sdktrace.TracerProvider, error) {
	var opts []otlptracehttp.Option
	switch backend {
	case "otlp":
		opts = []otlptracehttp.Option{
			otlptracehttp.WithEndpoint(getenvOr("OTEL_EXPORTER_OTLP_ENDPOINT", "localhost:4317")),
		}
		if headers := parseOTLPHeaders(os.Getenv("OTEL_EXPORTER_OTLP_HEADERS")); len(headers) > 0 {
			opts = append(opts, otlptracehttp.WithHeaders(headers))
		}
	case "phoenix":
		opts = []otlptracehttp.Option{
			otlptracehttp.WithEndpoint(getenvOr("PHOENIX_ENDPOINT", "localhost:6006")),
			otlptracehttp.WithInsecure(),
		}
	default:
		log.Fatalf("unknown backend %q (use otlp or phoenix)", backend)
	}
	// Avoid implicit system-cert paths in CI when running with -insecure.
	_ = tls.Config{}

	exp, err := otlptracehttp.New(ctx, opts...)
	if err != nil {
		return nil, err
	}
	res, _ := resource.New(ctx, resource.WithAttributes(
		attribute.String("service.name", "anthropic-auto-example"),
		attribute.String("openinference.project.name", "anthropic-auto-example"),
	))
	return sdktrace.NewTracerProvider(
		sdktrace.WithBatcher(exp),
		sdktrace.WithResource(res),
	), nil
}

// parseOTLPHeaders parses the standard OTEL_EXPORTER_OTLP_HEADERS format
// ("key1=value1,key2=value2") into a header map.
func parseOTLPHeaders(raw string) map[string]string {
	headers := map[string]string{}
	for _, pair := range strings.Split(raw, ",") {
		pair = strings.TrimSpace(pair)
		if pair == "" {
			continue
		}
		k, v, ok := strings.Cut(pair, "=")
		if !ok {
			continue
		}
		headers[strings.TrimSpace(k)] = strings.TrimSpace(v)
	}
	return headers
}

func getenvOr(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

var _ = http.DefaultTransport

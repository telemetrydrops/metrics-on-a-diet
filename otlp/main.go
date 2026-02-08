// Package main implements an OTLP payload size benchmark.
//
// NOTE: This benchmark uses manual SDK setup instead of otelconf (the recommended
// configuration-driven approach) because we need a custom exporter to capture
// and measure payload sizes. In production applications, use otelconf with YAML
// configuration files as described in the ai-context/go/setup-sdk.md guide.
package main

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"

	"go.opentelemetry.io/otel/sdk/metric/metricdata"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

func main() {
	ctx := context.Background()

	// --- Setup: SDK initialization ---
	sdk, err := InitSDK(ctx)
	if err != nil {
		panic(fmt.Sprintf("failed to initialize SDK: %v", err))
	}
	defer func() {
		if err := sdk.Shutdown(ctx); err != nil {
			panic(fmt.Sprintf("failed to shutdown SDK: %v", err))
		}
	}()

	// --- Setup: Instrument initialization ---
	instruments, err := InitInstruments(sdk.Provider)
	if err != nil {
		panic(fmt.Sprintf("failed to initialize instruments: %v", err))
	}

	// --- Measurement: Simulate business activity ---
	RecordMetrics(ctx, instruments)

	// --- Benchmark execution ---
	runBenchmark(ctx, sdk)
}

func runBenchmark(ctx context.Context, sdk *SDK) {
	const exportCount = 10

	// Create capture server with handlers
	server := NewCaptureServer()
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/metrics/proto", server.ProtoHandler())
	mux.HandleFunc("/v1/metrics/json", server.JSONHandler())

	fmt.Println("=== OTLP Payload Sizes (Cumulative, via HTTP) ===")
	fmt.Println()
	fmt.Println("Export | Protobuf | JSON")
	fmt.Println("-------|----------|--------")

	for i := range exportCount {
		// Collect metrics from the SDK
		var rm metricdata.ResourceMetrics
		if err := sdk.Reader.Collect(ctx, &rm); err != nil {
			panic(fmt.Sprintf("failed to collect metrics: %v", err))
		}

		// Transform to OTLP protobuf format
		protoMetrics := transformResourceMetrics(&rm)

		// Serialize to protobuf
		protoBytes, err := proto.Marshal(protoMetrics)
		if err != nil {
			panic(fmt.Sprintf("failed to marshal protobuf: %v", err))
		}

		// Serialize to JSON
		jsonBytes, err := protojson.Marshal(protoMetrics)
		if err != nil {
			panic(fmt.Sprintf("failed to marshal JSON: %v", err))
		}

		// Send protobuf via HTTP POST (simulating real OTLP export)
		protoReq := httptest.NewRequest(http.MethodPost, "/v1/metrics/proto", bytes.NewReader(protoBytes))
		protoReq.Header.Set("Content-Type", "application/x-protobuf")
		protoW := httptest.NewRecorder()
		mux.ServeHTTP(protoW, protoReq)

		// Send JSON via HTTP POST (simulating real OTLP export)
		jsonReq := httptest.NewRequest(http.MethodPost, "/v1/metrics/json", bytes.NewReader(jsonBytes))
		jsonReq.Header.Set("Content-Type", "application/json")
		jsonW := httptest.NewRecorder()
		mux.ServeHTTP(jsonW, jsonReq)

		lastProto, lastJSON, _, _, _ := server.Stats()
		fmt.Printf("%6d | %8s | %s\n", i+1,
			formatNumber(lastProto),
			formatNumber(lastJSON))
	}

	_, _, totalProto, totalJSON, _ := server.Stats()

	fmt.Println()
	fmt.Println("=== Summary ===")
	fmt.Printf("Protobuf - Total: %s bytes, Average: %s bytes/export\n",
		formatNumber(totalProto),
		formatNumber(totalProto/exportCount))
	fmt.Printf("JSON     - Total: %s bytes, Average: %s bytes/export\n",
		formatNumber(totalJSON),
		formatNumber(totalJSON/exportCount))
}

// formatNumber formats an integer with thousand separators
func formatNumber(n int) string {
	str := fmt.Sprintf("%d", n)
	if len(str) <= 3 {
		return str
	}

	result := ""
	for i, c := range str {
		if i > 0 && (len(str)-i)%3 == 0 {
			result += ","
		}
		result += string(c)
	}
	return result
}

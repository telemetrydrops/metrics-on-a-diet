# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## What This Is

A benchmark comparing wire payload sizes between Prometheus text format and OTLP (Protobuf and JSON) for identical metric instrumentation. Both implementations record the same 5 metrics across 10 AWS regions (260 time series total), then measure the raw HTTP payload sizes without compression.

## Build and Run

```bash
# Build both benchmarks
go build -o ./bin/prom ./prom
go build -o ./bin/otlp ./otlp

# Run benchmarks
go run ./prom
go run ./otlp

# Format
go fmt ./...
```

There are no tests, no linter config, and no Makefile.

## Architecture

Two independent `main` packages (`prom/` and `otlp/`) share constants from `common/`. Each follows the same layered pattern:

1. **Setup** (`setup.go`) — Initialize SDK, create metric instruments. Returns `SDK` and `Instruments` structs.
2. **Business** (`business.go`) — Record static metric values across all regions using shared constants from `common/`.
3. **Benchmark** (`main.go`) — Collect/scrape metrics via HTTP (using `httptest`), measure payload byte sizes across 10 cycles.

The OTLP package has two additional files:
- `server.go` — HTTP server that captures POST request body sizes (protobuf + JSON endpoints).
- `transform.go` — Manual conversion from OTel SDK `metricdata` types to OTLP protobuf wire types. Handles Sum, Gauge, and Histogram with both int64 and float64 variants.

The Prom package has one additional file:
- `capture.go` — `http.ResponseWriter` wrapper that counts bytes written during a scrape.

## Key Design Choices

- Both use `httptest` (no real network) to measure payload sizes fairly.
- OTLP uses `ManualReader` + manual protobuf transform (not a standard exporter) for controlled collection.
- Prometheus uses a dedicated `prometheus.Registry` (not the default global one).
- Metric names follow OTel naming conventions from `ai-context/general/naming.md`.
- All metric constants (names, descriptions, units, bucket boundaries, sample values, regions) live in `common/metrics.go`.

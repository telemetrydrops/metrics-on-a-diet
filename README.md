# Metrics on a Diet 🥗

Putting metrics on a diet: comparing wire payload sizes between Prometheus text format and OTLP (Protobuf and JSON) for identical instrumentation.

## Results

| Format                | Per-cycle    | 10 cycles     | vs Prometheus |
| --------------------- | ------------ | ------------- | ------------- |
| **Prometheus** (text) | 20,411 bytes | 204,110 bytes | baseline      |
| **OTLP Protobuf**     | 6,769 bytes  | 67,690 bytes  | **-66.8%**    |
| **OTLP JSON**         | 12,932 bytes | 129,320 bytes | **-36.6%**    |

OTLP Protobuf is the most efficient format, nearly 3x smaller than Prometheus text.

## Metrics

Both implementations instrument 5 metrics with 10 series each (using 10 AWS regions):

| Metric           | Type                   | OTel Name                    | Prom Name                            |
| ---------------- | ---------------------- | ---------------------------- | ------------------------------------ |
| Requests         | Counter                | `benchmark.requests`         | `benchmark_requests_total`           |
| Request duration | Histogram (11 buckets) | `benchmark.request.duration` | `benchmark_request_duration_seconds` |
| Connection count | Gauge/UpDownCounter    | `benchmark.connection.count` | `benchmark_connection_count`         |
| Data I/O         | Counter                | `benchmark.data.io`          | `benchmark_data_io_bytes_total`      |
| Queue duration   | Histogram (8 buckets)  | `benchmark.queue.duration`   | `benchmark_queue_duration_seconds`   |

Total cardinality: 260 time series

## Usage

```bash
# Run Prometheus benchmark
go run ./prom

# Run OTLP benchmark (outputs both Protobuf and JSON sizes)
go run ./otlp
```

## Code Organization

Both implementations follow the same structure, separating concerns into distinct layers:

```
prom/                           otlp/
├── setup.go      # SDK init    ├── setup.go      # SDK init
├── business.go   # Metrics     ├── business.go   # Metrics
├── capture.go    # HTTP cap    ├── server.go     # HTTP cap
└── main.go       # Benchmark   ├── transform.go  # SDK→Proto
                                └── main.go       # Benchmark
```

### Layers

| Layer               | Description                           | Prometheus                          | OTLP                                 |
| ------------------- | ------------------------------------- | ----------------------------------- | ------------------------------------ |
| **SDK Init**        | Initialize the metrics infrastructure | Registry + HTTP Handler             | MeterProvider + Reader + Exporter    |
| **Instrument Init** | Create metric instruments             | CounterVec, HistogramVec, GaugeVec  | Int64Counter, Float64Histogram, etc. |
| **Business**        | Record metric values (simulated)      | `WithLabelValues().Add/Observe/Set` | `Add/Record` with attributes         |
| **Benchmark**       | Measure payload sizes                 | Self-scrape via HTTP                | POST to HTTP server                  |

### Key Types

```go
// SDK holds infrastructure components
type SDK struct {
    // Prometheus: Registry, Handler, Capture
    // OTLP: Provider, Reader, Exporter
}

// Instruments holds all metric instruments
type Instruments struct {
    Requests        // Counter
    RequestDuration // Histogram
    ConnectionCount // Gauge/UpDownCounter
    DataIO          // Counter
    QueueDuration   // Histogram
}
```

## Directory Structure

```
.
├── common/
│   └── metrics.go       # Shared metric definitions, names, and values
├── prom/
│   ├── setup.go         # SDK and instrument initialization
│   ├── business.go      # Metric recording (simulated business logic)
│   ├── capture.go       # HTTP response capture middleware
│   └── main.go          # Benchmark execution
├── otlp/
│   ├── setup.go         # SDK and instrument initialization
│   ├── business.go      # Metric recording (simulated business logic)
│   ├── server.go        # HTTP server for capturing request body sizes
│   ├── transform.go     # SDK metrics to OTLP protobuf transformation
│   └── main.go          # Benchmark execution
└── results/
    └── .gitkeep         # Results output directory
```

## Design Decisions

1. **HTTP transport for both**: Both benchmarks use HTTP to ensure fair comparison (Prometheus GET response body vs OTLP POST request body)
2. **Static metric values**: All metrics use the same values across exports/scrapes for consistent comparison
3. **Cumulative temporality**: OTLP uses cumulative temporality to match Prometheus semantics
4. **No compression**: Measures raw payload sizes without gzip
5. **Self-collection**: Both implementations control their own collection cycles
6. **Manual SDK setup**: Uses manual OTel SDK setup instead of `otelconf` for controlled benchmarking

## Why the Size Differences?

- **Prometheus text**: Human-readable format with metric names and labels repeated for every series, plus HELP/TYPE metadata lines
- **OTLP Protobuf**: Binary encoding with varint compression, shared resource attributes, efficient numeric encoding
- **OTLP JSON**: Same structure as Protobuf but text-encoded with field names as strings and numbers as text

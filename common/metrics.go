package common

// Metric names following OTel semantic conventions and naming best practices
// See: ai-context/general/naming.md
//
// Key rules applied:
// - Counters for countable items: pluralized (benchmark.requests)
// - UpDownCounters: use .count suffix, NOT pluralized (benchmark.connection.count)
// - Time measurements: use .duration suffix (benchmark.request.duration)
// - Data transfer: use .io suffix (benchmark.data.io)
// - NO service/company names in metric names
const (
	// OTel metric names
	OtelRequests        = "benchmark.requests"         // Counter - pluralized for countable items
	OtelRequestDuration = "benchmark.request.duration" // Histogram - .duration for time measurements
	OtelConnectionCount = "benchmark.connection.count" // UpDownCounter - .count suffix, not pluralized
	OtelDataIO          = "benchmark.data.io"          // Counter - .io for data transfer
	OtelQueueDuration   = "benchmark.queue.duration"   // Histogram - .duration for time measurements

	// Prometheus metric names (follow Prom conventions with _total suffix for counters)
	PromRequests        = "benchmark_requests_total"
	PromRequestDuration = "benchmark_request_duration_seconds"
	PromConnectionCount = "benchmark_connection_count"
	PromDataIO          = "benchmark_data_io_bytes_total"
	PromQueueDuration   = "benchmark_queue_duration_seconds"
)

// Metric descriptions
const (
	DescRequests        = "Number of requests processed"
	DescRequestDuration = "Duration of request processing"
	DescConnectionCount = "Number of active connections"
	DescDataIO          = "Bytes transferred"
	DescQueueDuration   = "Time spent waiting in queue"
)

// Metric units following UCUM specification
const (
	UnitRequest    = "{request}"
	UnitConnection = "{connection}"
	UnitBytes      = "By"
	UnitSeconds    = "s"
)

// Attribute keys
const (
	AttrRegion = "region"
)

// Regions for creating 10 series per metric
var Regions = []string{
	"us-east-1",
	"us-west-2",
	"eu-west-1",
	"eu-central-1",
	"ap-northeast-1",
	"ap-southeast-1",
	"ap-south-1",
	"sa-east-1",
	"ca-central-1",
	"af-south-1",
}

// Resource attributes (OTel) / Target labels (Prom)
const (
	DeploymentEnv     = "deployment.environment.name"
	ServiceName       = "service.name"
	ServiceVersion    = "service.version"
	ServiceNamespace  = "service.namespace"
	DeploymentEnvVal  = "production"
	ServiceNameVal    = "benchmark-service"
	ServiceVersionVal = "1.0.0"
	ServiceNsVal      = "benchmark"
)

// Instrumentation scope for OTel (following domain/service pattern)
const (
	Scope = "github.com/jpkrohling/content/prom-vs-otlp"
)

// Histogram bucket boundaries for request duration (seconds)
var RequestDurationBuckets = []float64{
	0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5, 10,
}

// Histogram bucket boundaries for queue wait time (seconds)
var QueueWaitTimeBuckets = []float64{
	0.001, 0.005, 0.01, 0.05, 0.1, 0.5, 1, 5,
}

// Sample metric values to record (static values for benchmark)
const (
	SampleRequestCount    = 1000
	SampleRequestDuration = 0.123 // seconds
	SampleConnectionCount = 42
	SampleDataIO          = 1048576 // bytes
	SampleQueueDuration   = 0.025   // seconds
)

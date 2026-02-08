package main

import (
	"context"

	"github.com/google/uuid"

	"github.com/telemetrydrops/metrics-on-a-diet/common"

	"go.opentelemetry.io/otel"
	api "go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/resource"
	semconv "go.opentelemetry.io/otel/semconv/v1.27.0"
)

// SDK holds the OpenTelemetry SDK components
type SDK struct {
	Provider *metric.MeterProvider
	Reader   *metric.ManualReader
}

// Instruments holds all the metric instruments
type Instruments struct {
	Requests        api.Int64Counter
	RequestDuration api.Float64Histogram
	ConnectionCount api.Int64UpDownCounter
	DataIO          api.Int64Counter
	QueueDuration   api.Float64Histogram
}

// InitSDK initializes the OpenTelemetry SDK with a manual reader
func InitSDK(ctx context.Context) (*SDK, error) {
	// Create resource with service information
	res, err := resource.New(ctx,
		resource.WithAttributes(
			semconv.DeploymentEnvironmentName(common.DeploymentEnvVal),
			semconv.ServiceName(common.ServiceNameVal),
			semconv.ServiceVersion(common.ServiceVersionVal),
			semconv.ServiceNamespace(common.ServiceNsVal),
			semconv.ServiceInstanceID(uuid.New().String()),
		),
	)
	if err != nil {
		return nil, err
	}

	// Create manual reader for controlled exports (cumulative temporality is the default)
	reader := metric.NewManualReader()

	// Create meter provider
	provider := metric.NewMeterProvider(
		metric.WithResource(res),
		metric.WithReader(reader),
	)

	otel.SetMeterProvider(provider)

	return &SDK{
		Provider: provider,
		Reader:   reader,
	}, nil
}

// InitInstruments creates all metric instruments
func InitInstruments(provider *metric.MeterProvider) (*Instruments, error) {
	meter := provider.Meter(common.Scope)

	requests, err := meter.Int64Counter(
		common.OtelRequests,
		api.WithDescription(common.DescRequests),
		api.WithUnit(common.UnitRequest),
	)
	if err != nil {
		return nil, err
	}

	requestDuration, err := meter.Float64Histogram(
		common.OtelRequestDuration,
		api.WithDescription(common.DescRequestDuration),
		api.WithUnit(common.UnitSeconds),
		api.WithExplicitBucketBoundaries(common.RequestDurationBuckets...),
	)
	if err != nil {
		return nil, err
	}

	connectionCount, err := meter.Int64UpDownCounter(
		common.OtelConnectionCount,
		api.WithDescription(common.DescConnectionCount),
		api.WithUnit(common.UnitConnection),
	)
	if err != nil {
		return nil, err
	}

	dataIO, err := meter.Int64Counter(
		common.OtelDataIO,
		api.WithDescription(common.DescDataIO),
		api.WithUnit(common.UnitBytes),
	)
	if err != nil {
		return nil, err
	}

	queueDuration, err := meter.Float64Histogram(
		common.OtelQueueDuration,
		api.WithDescription(common.DescQueueDuration),
		api.WithUnit(common.UnitSeconds),
		api.WithExplicitBucketBoundaries(common.QueueWaitTimeBuckets...),
	)
	if err != nil {
		return nil, err
	}

	return &Instruments{
		Requests:        requests,
		RequestDuration: requestDuration,
		ConnectionCount: connectionCount,
		DataIO:          dataIO,
		QueueDuration:   queueDuration,
	}, nil
}

// Shutdown gracefully shuts down the SDK
func (s *SDK) Shutdown(ctx context.Context) error {
	return s.Provider.Shutdown(ctx)
}

package main

import (
	"context"

	"github.com/telemetrydrops/metrics-on-a-diet/common"

	"go.opentelemetry.io/otel/attribute"
	api "go.opentelemetry.io/otel/metric"
)

// RecordMetrics simulates business activity by recording metric values
// for all regions. In a real application, these would be called from
// actual business logic (HTTP handlers, message processors, etc.).
func RecordMetrics(ctx context.Context, instruments *Instruments) {
	for _, region := range common.Regions {
		attrs := attribute.NewSet(attribute.String(common.AttrRegion, region))
		opt := api.WithAttributeSet(attrs)

		instruments.Requests.Add(ctx, common.SampleRequestCount, opt)
		instruments.RequestDuration.Record(ctx, common.SampleRequestDuration, opt)
		instruments.ConnectionCount.Add(ctx, common.SampleConnectionCount, opt)
		instruments.DataIO.Add(ctx, common.SampleDataIO, opt)
		instruments.QueueDuration.Record(ctx, common.SampleQueueDuration, opt)
	}
}

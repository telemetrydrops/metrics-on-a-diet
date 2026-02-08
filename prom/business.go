package main

import (
	"github.com/telemetrydrops/metrics-on-a-diet/common"
)

// RecordMetrics simulates business activity by recording metric values
// for all regions. In a real application, these would be called from
// actual business logic (HTTP handlers, message processors, etc.).
func RecordMetrics(instruments *Instruments) {
	for _, region := range common.Regions {
		instruments.Requests.WithLabelValues(region).Add(common.SampleRequestCount)
		instruments.RequestDuration.WithLabelValues(region).Observe(common.SampleRequestDuration)
		instruments.ConnectionCount.WithLabelValues(region).Set(common.SampleConnectionCount)
		instruments.DataIO.WithLabelValues(region).Add(common.SampleDataIO)
		instruments.QueueDuration.WithLabelValues(region).Observe(common.SampleQueueDuration)
	}
}

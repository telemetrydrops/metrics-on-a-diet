package main

import (
	"net/http"

	"github.com/telemetrydrops/metrics-on-a-diet/common"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// SDK holds the Prometheus SDK components
type SDK struct {
	Registry *prometheus.Registry
	Handler  http.Handler
	Capture  *responseCapture
}

// Instruments holds all the metric instruments
type Instruments struct {
	Requests        *prometheus.CounterVec
	RequestDuration *prometheus.HistogramVec
	ConnectionCount *prometheus.GaugeVec
	DataIO          *prometheus.CounterVec
	QueueDuration   *prometheus.HistogramVec
}

// InitSDK initializes the Prometheus registry and HTTP handler
func InitSDK() *SDK {
	registry := prometheus.NewRegistry()

	// Create HTTP handler with capture middleware
	promHandler := promhttp.HandlerFor(registry, promhttp.HandlerOpts{})
	capture, wrappedHandler := newCaptureHandler(promHandler)

	return &SDK{
		Registry: registry,
		Handler:  wrappedHandler,
		Capture:  capture,
	}
}

// InitInstruments creates and registers all metric instruments
func InitInstruments(registry *prometheus.Registry) *Instruments {
	requests := prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: common.PromRequests,
			Help: common.DescRequests,
		},
		[]string{common.AttrRegion},
	)

	requestDuration := prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    common.PromRequestDuration,
			Help:    common.DescRequestDuration,
			Buckets: common.RequestDurationBuckets,
		},
		[]string{common.AttrRegion},
	)

	connectionCount := prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: common.PromConnectionCount,
			Help: common.DescConnectionCount,
		},
		[]string{common.AttrRegion},
	)

	dataIO := prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: common.PromDataIO,
			Help: common.DescDataIO,
		},
		[]string{common.AttrRegion},
	)

	queueDuration := prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    common.PromQueueDuration,
			Help:    common.DescQueueDuration,
			Buckets: common.QueueWaitTimeBuckets,
		},
		[]string{common.AttrRegion},
	)

	// Register all metrics
	registry.MustRegister(requests)
	registry.MustRegister(requestDuration)
	registry.MustRegister(connectionCount)
	registry.MustRegister(dataIO)
	registry.MustRegister(queueDuration)

	return &Instruments{
		Requests:        requests,
		RequestDuration: requestDuration,
		ConnectionCount: connectionCount,
		DataIO:          dataIO,
		QueueDuration:   queueDuration,
	}
}

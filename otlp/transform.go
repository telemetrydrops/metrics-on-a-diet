package main

import (
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/sdk/metric/metricdata"
	commonpb "go.opentelemetry.io/proto/otlp/common/v1"
	metricspb "go.opentelemetry.io/proto/otlp/metrics/v1"
	resourcepb "go.opentelemetry.io/proto/otlp/resource/v1"
)

// transformResourceMetrics converts SDK ResourceMetrics to OTLP protobuf format
func transformResourceMetrics(rm *metricdata.ResourceMetrics) *metricspb.ResourceMetrics {
	protoRM := &metricspb.ResourceMetrics{}

	// Transform resource attributes
	if rm.Resource.Len() > 0 {
		protoRM.Resource = &resourcepb.Resource{
			Attributes: make([]*commonpb.KeyValue, 0, rm.Resource.Len()),
		}
		iter := rm.Resource.Iter()
		for iter.Next() {
			attr := iter.Attribute()
			protoRM.Resource.Attributes = append(protoRM.Resource.Attributes, &commonpb.KeyValue{
				Key:   string(attr.Key),
				Value: transformValue(attr.Value),
			})
		}
	}

	// Transform scope metrics
	protoRM.ScopeMetrics = make([]*metricspb.ScopeMetrics, 0, len(rm.ScopeMetrics))
	for _, sm := range rm.ScopeMetrics {
		protoSM := &metricspb.ScopeMetrics{
			Scope: &commonpb.InstrumentationScope{
				Name:    sm.Scope.Name,
				Version: sm.Scope.Version,
			},
			Metrics: make([]*metricspb.Metric, 0, len(sm.Metrics)),
		}

		for _, m := range sm.Metrics {
			protoM := transformMetric(m)
			protoSM.Metrics = append(protoSM.Metrics, protoM)
		}

		protoRM.ScopeMetrics = append(protoRM.ScopeMetrics, protoSM)
	}

	return protoRM
}

// transformMetric converts a metric to OTLP protobuf format
func transformMetric(m metricdata.Metrics) *metricspb.Metric {
	protoM := &metricspb.Metric{
		Name:        m.Name,
		Description: m.Description,
		Unit:        m.Unit,
	}

	switch data := m.Data.(type) {
	case metricdata.Sum[int64]:
		protoM.Data = transformSum(data)
	case metricdata.Sum[float64]:
		protoM.Data = transformSumFloat(data)
	case metricdata.Gauge[int64]:
		protoM.Data = transformGauge(data)
	case metricdata.Gauge[float64]:
		protoM.Data = transformGaugeFloat(data)
	case metricdata.Histogram[int64]:
		protoM.Data = transformHistogram(data)
	case metricdata.Histogram[float64]:
		protoM.Data = transformHistogramFloat(data)
	}

	return protoM
}

// Helper functions for transforming different metric types
func transformSum(data metricdata.Sum[int64]) *metricspb.Metric_Sum {
	sum := &metricspb.Sum{
		DataPoints:             make([]*metricspb.NumberDataPoint, 0, len(data.DataPoints)),
		AggregationTemporality: metricspb.AggregationTemporality(data.Temporality),
		IsMonotonic:            data.IsMonotonic,
	}

	for _, dp := range data.DataPoints {
		sum.DataPoints = append(sum.DataPoints, &metricspb.NumberDataPoint{
			Attributes:        transformAttributes(dp.Attributes),
			StartTimeUnixNano: uint64(dp.StartTime.UnixNano()),
			TimeUnixNano:      uint64(dp.Time.UnixNano()),
			Value:             &metricspb.NumberDataPoint_AsInt{AsInt: dp.Value},
		})
	}

	return &metricspb.Metric_Sum{Sum: sum}
}

func transformSumFloat(data metricdata.Sum[float64]) *metricspb.Metric_Sum {
	sum := &metricspb.Sum{
		DataPoints:             make([]*metricspb.NumberDataPoint, 0, len(data.DataPoints)),
		AggregationTemporality: metricspb.AggregationTemporality(data.Temporality),
		IsMonotonic:            data.IsMonotonic,
	}

	for _, dp := range data.DataPoints {
		sum.DataPoints = append(sum.DataPoints, &metricspb.NumberDataPoint{
			Attributes:        transformAttributes(dp.Attributes),
			StartTimeUnixNano: uint64(dp.StartTime.UnixNano()),
			TimeUnixNano:      uint64(dp.Time.UnixNano()),
			Value:             &metricspb.NumberDataPoint_AsDouble{AsDouble: dp.Value},
		})
	}

	return &metricspb.Metric_Sum{Sum: sum}
}

func transformGauge(data metricdata.Gauge[int64]) *metricspb.Metric_Gauge {
	gauge := &metricspb.Gauge{
		DataPoints: make([]*metricspb.NumberDataPoint, 0, len(data.DataPoints)),
	}

	for _, dp := range data.DataPoints {
		gauge.DataPoints = append(gauge.DataPoints, &metricspb.NumberDataPoint{
			Attributes:   transformAttributes(dp.Attributes),
			TimeUnixNano: uint64(dp.Time.UnixNano()),
			Value:        &metricspb.NumberDataPoint_AsInt{AsInt: dp.Value},
		})
	}

	return &metricspb.Metric_Gauge{Gauge: gauge}
}

func transformGaugeFloat(data metricdata.Gauge[float64]) *metricspb.Metric_Gauge {
	gauge := &metricspb.Gauge{
		DataPoints: make([]*metricspb.NumberDataPoint, 0, len(data.DataPoints)),
	}

	for _, dp := range data.DataPoints {
		gauge.DataPoints = append(gauge.DataPoints, &metricspb.NumberDataPoint{
			Attributes:   transformAttributes(dp.Attributes),
			TimeUnixNano: uint64(dp.Time.UnixNano()),
			Value:        &metricspb.NumberDataPoint_AsDouble{AsDouble: dp.Value},
		})
	}

	return &metricspb.Metric_Gauge{Gauge: gauge}
}

func transformHistogram(data metricdata.Histogram[int64]) *metricspb.Metric_Histogram {
	hist := &metricspb.Histogram{
		DataPoints:             make([]*metricspb.HistogramDataPoint, 0, len(data.DataPoints)),
		AggregationTemporality: metricspb.AggregationTemporality(data.Temporality),
	}

	for _, dp := range data.DataPoints {
		hist.DataPoints = append(hist.DataPoints, &metricspb.HistogramDataPoint{
			Attributes:        transformAttributes(dp.Attributes),
			StartTimeUnixNano: uint64(dp.StartTime.UnixNano()),
			TimeUnixNano:      uint64(dp.Time.UnixNano()),
			Count:             dp.Count,
			Sum:               ptrFloat64(float64(dp.Sum)),
			BucketCounts:      dp.BucketCounts,
			ExplicitBounds:    dp.Bounds,
		})
	}

	return &metricspb.Metric_Histogram{Histogram: hist}
}

func transformHistogramFloat(data metricdata.Histogram[float64]) *metricspb.Metric_Histogram {
	hist := &metricspb.Histogram{
		DataPoints:             make([]*metricspb.HistogramDataPoint, 0, len(data.DataPoints)),
		AggregationTemporality: metricspb.AggregationTemporality(data.Temporality),
	}

	for _, dp := range data.DataPoints {
		hist.DataPoints = append(hist.DataPoints, &metricspb.HistogramDataPoint{
			Attributes:        transformAttributes(dp.Attributes),
			StartTimeUnixNano: uint64(dp.StartTime.UnixNano()),
			TimeUnixNano:      uint64(dp.Time.UnixNano()),
			Count:             dp.Count,
			Sum:               ptrFloat64(dp.Sum),
			BucketCounts:      dp.BucketCounts,
			ExplicitBounds:    dp.Bounds,
		})
	}

	return &metricspb.Metric_Histogram{Histogram: hist}
}

func transformAttributes(attrs attribute.Set) []*commonpb.KeyValue {
	result := make([]*commonpb.KeyValue, 0, attrs.Len())
	iter := attrs.Iter()
	for iter.Next() {
		attr := iter.Attribute()
		result = append(result, &commonpb.KeyValue{
			Key:   string(attr.Key),
			Value: transformValue(attr.Value),
		})
	}
	return result
}

func transformValue(v attribute.Value) *commonpb.AnyValue {
	switch v.Type() {
	case attribute.BOOL:
		return &commonpb.AnyValue{Value: &commonpb.AnyValue_BoolValue{BoolValue: v.AsBool()}}
	case attribute.INT64:
		return &commonpb.AnyValue{Value: &commonpb.AnyValue_IntValue{IntValue: v.AsInt64()}}
	case attribute.FLOAT64:
		return &commonpb.AnyValue{Value: &commonpb.AnyValue_DoubleValue{DoubleValue: v.AsFloat64()}}
	case attribute.STRING:
		return &commonpb.AnyValue{Value: &commonpb.AnyValue_StringValue{StringValue: v.AsString()}}
	default:
		return &commonpb.AnyValue{Value: &commonpb.AnyValue_StringValue{StringValue: v.AsString()}}
	}
}

func ptrFloat64(f float64) *float64 {
	return &f
}

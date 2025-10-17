package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
)

var (
	RequestsTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "requests_total",
			Help: "Total number of HTTP requests processed, labeled by method and status code",
		},
		[]string{"method", "path", "status"},
	)

	RequestLatencyHistogram = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "request_latency_seconds",
			Help:    "Histogram of request latency (seconds) per path",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"method", "path"},
	)

	TasksCount = prometheus.NewGauge(
		prometheus.GaugeOpts{
			Name: "tasks_count",
			Help: "Current number of tasks in the database",
		},
	)
)

func RegisterMetrics() {
	prometheus.MustRegister(RequestsTotal)
	prometheus.MustRegister(RequestLatencyHistogram)
	prometheus.MustRegister(TasksCount)
}

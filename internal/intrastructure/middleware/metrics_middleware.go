package middleware

import (
	"tasks/internal/intrastructure/metrics"
	"time"

	"github.com/gin-gonic/gin"
)

func PrometheusMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()

		c.Next()

		duration := time.Since(start).Seconds()
		status := c.Writer.Status()
		method := c.Request.Method
		path := c.FullPath()
		if path == "" {
			path = c.Request.URL.Path // fallback for unregistered routes
		}

		metrics.RequestsTotal.WithLabelValues(method, path, httpStatusLabel(status)).Inc()
		metrics.RequestLatencyHistogram.WithLabelValues(method, path).Observe(duration)
	}
}

func httpStatusLabel(status int) string {
	switch {
	case status >= 500:
		return "5xx"
	case status >= 400:
		return "4xx"
	case status >= 300:
		return "3xx"
	case status >= 200:
		return "2xx"
	default:
		return "other"
	}
}

package server

import (
	"net/http"
	"strconv"
	"time"

	"github.com/prometheus/client_golang/prometheus"
)

// metrics holds the Prometheus collectors exposed on /metrics. A private registry is used
// instead of the default one so repeated handler construction in tests never panics on
// duplicate registration and no process-wide metrics leak into the exposition.
type metrics struct {
	registry  *prometheus.Registry
	requests  *prometheus.CounterVec
	duration  *prometheus.HistogramVec
	inflight  prometheus.Gauge
	dbUp      prometheus.Gauge
	buildInfo *prometheus.GaugeVec
	startedAt time.Time
	runtime   *runtimeMetrics
}

func newMetrics(version string) *metrics {
	registry := prometheus.NewRegistry()
	m := &metrics{
		registry: registry,
		requests: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "radar_http_requests_total",
			Help: "Total number of HTTP requests handled, by route, method and status code.",
		}, []string{"route", "method", "status"}),
		duration: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Name:    "radar_http_request_duration_seconds",
			Help:    "HTTP request latency in seconds, by route and method.",
			Buckets: prometheus.DefBuckets,
		}, []string{"route", "method"}),
		inflight: prometheus.NewGauge(prometheus.GaugeOpts{
			Name: "radar_http_inflight_requests",
			Help: "Number of HTTP requests currently being handled.",
		}),
		dbUp: prometheus.NewGauge(prometheus.GaugeOpts{
			Name: "radar_db_up",
			Help: "1 when the backing database answered a readiness check, 0 otherwise.",
		}),
		buildInfo: prometheus.NewGaugeVec(prometheus.GaugeOpts{
			Name: "radar_build_info",
			Help: "Build information for the running RADAR daemon.",
		}, []string{"version"}),
		startedAt: time.Now(),
	}
	registry.MustRegister(m.requests, m.duration, m.inflight, m.dbUp, m.buildInfo)
	m.buildInfo.WithLabelValues(version).Set(1)
	return m
}

// setDBUp records the outcome of a database readiness probe.
func (m *metrics) setDBUp(ok bool) {
	if ok {
		m.dbUp.Set(1)
		return
	}
	m.dbUp.Set(0)
}

// observeRequest records one completed HTTP request.
func (m *metrics) observeRequest(route, method string, status int, elapsed time.Duration) {
	m.requests.WithLabelValues(route, method, strconv.Itoa(status)).Inc()
	m.duration.WithLabelValues(route, method).Observe(elapsed.Seconds())
}

// statusRecorder captures the response status and size so middleware can report them.
type statusRecorder struct {
	http.ResponseWriter
	status int
	bytes  int
}

func (s *statusRecorder) WriteHeader(code int) {
	if s.status == 0 {
		s.status = code
	}
	s.ResponseWriter.WriteHeader(code)
}

func (s *statusRecorder) Write(b []byte) (int, error) {
	if s.status == 0 {
		s.status = http.StatusOK
	}
	n, err := s.ResponseWriter.Write(b)
	s.bytes += n
	return n, err
}

// Flush keeps streaming responses working through the recorder.
func (s *statusRecorder) Flush() {
	if f, ok := s.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}

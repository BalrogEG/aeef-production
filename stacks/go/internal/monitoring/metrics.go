package monitoring

import (
	"net/http"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

var (
	// AIContributions tracks the total number of AI-assisted code contributions,
	// labelled by the tool used and the agent role that produced them.
	AIContributions = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "aeef_ai_contributions_total",
			Help: "Total AI-assisted code contributions",
		},
		[]string{"tool", "agent_role"},
	)

	// QualityGateDuration observes the time spent in each quality gate check,
	// enabling SLO monitoring on the CI pipeline stages.
	QualityGateDuration = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "aeef_quality_gate_seconds",
			Help:    "Time spent in quality gate checks",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"gate_name"},
	)
)

func init() {
	prometheus.MustRegister(AIContributions, QualityGateDuration)
}

// MetricsHandler returns an http.Handler that serves Prometheus metrics
// on the /metrics endpoint (typically bound to port 9090).
func MetricsHandler() http.Handler {
	return promhttp.Handler()
}

package prommetrics

import (
	"net/http"
	"strconv"
	"sync"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

var (
	registerOnce sync.Once
	registry     *prometheus.Registry

	relayRequestsTotal *prometheus.CounterVec
	relayLatencyMs     *prometheus.HistogramVec
	relayTtftMs        *prometheus.HistogramVec
	relayOutputTokens  *prometheus.CounterVec
	dualLedgerQuota    *prometheus.CounterVec
)

func ensureRegistered() {
	registerOnce.Do(func() {
		registry = prometheus.NewRegistry()
		registry.MustRegister(prometheus.NewGoCollector())
		registry.MustRegister(prometheus.NewProcessCollector(prometheus.ProcessCollectorOpts{}))

		relayRequestsTotal = prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "newapi_relay_requests_total",
			Help: "Total number of upstream relay requests partitioned by model, channel_id, and outcome.",
		}, []string{"model", "channel_id", "outcome"})

		relayLatencyMs = prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Name:    "newapi_relay_latency_milliseconds",
			Help:    "End-to-end upstream relay latency in milliseconds.",
			Buckets: []float64{100, 250, 500, 1000, 2500, 5000, 10000, 30000, 60000},
		}, []string{"model", "channel_id"})

		relayTtftMs = prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Name:    "newapi_relay_ttft_milliseconds",
			Help:    "Time to first streaming token in milliseconds.",
			Buckets: []float64{50, 100, 250, 500, 1000, 2000, 5000, 10000},
		}, []string{"model", "channel_id"})

		relayOutputTokens = prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "newapi_relay_output_tokens_total",
			Help: "Total generated output tokens per model and channel.",
		}, []string{"model", "channel_id"})

		dualLedgerQuota = prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "newapi_billing_quota_total",
			Help: "Accumulated billing quota partitioned by ledger (paid, bonus, upstream_cost).",
		}, []string{"ledger"})

		registry.MustRegister(relayRequestsTotal, relayLatencyMs, relayTtftMs, relayOutputTokens, dualLedgerQuota)
	})
}

func ObserveRelay(modelName string, channelId int, outcome string, latencyMs int64, ttftMs int64, hasTtft bool, outputTokens int64) {
	ensureRegistered()
	chStr := strconv.Itoa(channelId)
	relayRequestsTotal.WithLabelValues(modelName, chStr, outcome).Inc()
	if latencyMs >= 0 {
		relayLatencyMs.WithLabelValues(modelName, chStr).Observe(float64(latencyMs))
	}
	if hasTtft && ttftMs >= 0 {
		relayTtftMs.WithLabelValues(modelName, chStr).Observe(float64(ttftMs))
	}
	if outputTokens > 0 {
		relayOutputTokens.WithLabelValues(modelName, chStr).Add(float64(outputTokens))
	}
}

func ObserveDualLedger(paidQuota, bonusQuota, upstreamCostQuota int64) {
	ensureRegistered()
	if paidQuota > 0 {
		dualLedgerQuota.WithLabelValues("paid").Add(float64(paidQuota))
	}
	if bonusQuota > 0 {
		dualLedgerQuota.WithLabelValues("bonus").Add(float64(bonusQuota))
	}
	if upstreamCostQuota > 0 {
		dualLedgerQuota.WithLabelValues("upstream_cost").Add(float64(upstreamCostQuota))
	}
}

func Handler() http.Handler {
	ensureRegistered()
	return promhttp.HandlerFor(registry, promhttp.HandlerOpts{})
}

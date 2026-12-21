package observability

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var (
	EncryptionTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "fle_encryption_total",
			Help: "Total field encryption operations handled by coprocessor",
		},
		[]string{"stage", "status"},
	)

	EncryptionDuration = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "fle_encryption_duration_seconds",
			Help:    "Duration of field-level encryption per request",
			Buckets: []float64{0.0001, 0.0005, 0.001, 0.005, 0.01, 0.05, 0.1, 0.5, 1.0},
		},
		[]string{"stage"},
	)

	VaultLatency = promauto.NewHistogram(
		prometheus.HistogramOpts{
			Name:    "fle_vault_latency_seconds",
			Help:    "Latency of fetching keys from key provider",
			Buckets: []float64{0.001, 0.005, 0.01, 0.05, 0.1, 0.5, 1.0},
		},
	)

	CacheOperations = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "fle_cache_operations_total",
			Help: "Encrypted cache operations in coprocessor",
		},
		[]string{"operation", "result"},
	)

	SessionKeyDecryptions = promauto.NewCounter(
		prometheus.CounterOpts{
			Name: "fle_session_key_decryptions_total",
			Help: "Total RSA-OAEP session key decryptions performed",
		},
	)
)

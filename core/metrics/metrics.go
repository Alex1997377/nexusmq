// Placeholder: Prometheus and OpenTelemetry metrics
// Copyright 2025 Alex1997377. All rights reserved.
// Use of this source code is governed by the Apache 2.0
// license that can be found in the LICENSE file.

package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"go.opentelemetry.io/otel"
)

// TODO: High: Реализовать метрики для репликации, выборки, хранилища. Изучить server/monitor.go (NATS).
// TODO: Med: Добавить OpenTelemetry трассировку. Изучить server/monitor.go (метод Varz).

type Metrics struct {
	ReplicaOps    *prometheus.CounterVec
	FetchLatency  *prometheus.HistogramVec
	StorageOps    *prometheus.CounterVec
	Tracer        *otel.Tracer
}

func NewMetrics(reg prometheus.Registerer) *Metrics {
	return &Metrics{
		ReplicaOps: promauto.NewCounterVec(prometheus.CounterOpts{
			Name: "replica_ops_total",
			Help: "Total replica operations",
		}, []string{"operation"}),
		FetchLatency: promauto.NewHistogramVec(prometheus.HistogramOpts{
			Name: "fetch_latency_seconds",
			Help: "Fetch operation latency",
		}, []string{"topic"}),
		StorageOps: promauto.NewCounterVec(prometheus.CounterOpts{
			Name: "storage_ops_total",
			Help: "Total storage operations",
		}, []string{"operation"}),
		Tracer: otel.Tracer("broker"),
	}
}
// Copyright 2025 Alex1997377. All rights reserved.
// Use of this source code is governed by the Apache 2.0
// license that can be found in the LICENSE file.

package replication

import (
	
)

// TODO: High: Реализовать IsThrottled с динамическим bound. Изучить server/monitor.go (NATS).
// TODO: Med: Добавить метрики Prometheus для всех типов квот. Изучить server/monitor.go.

type QuotaManagers struct {
	Leader   *ReplicationQuotaManager
	Follower *ReplicationQuotaManager
	Request  *ClientRequestQuotaManager
}

type ReplicationQuotaManager struct {
	throttled sync.Map
	rate      prometheus.Gauge
	bound     int64
	mu        sync.RWMutex
}

type ClientRequestQuotaManager struct {
	// Аналогично ReplicationQuotaManager
}

func NewQuotaManagers(cfg *config.Config, reg prometheus.Registerer) *QuotaManagers {
	return &QuotaManagers{
		Leader:   NewReplicationQuotaManager(cfg, reg),
		Follower: NewReplicationQuotaManager(cfg, reg),
		Request:  NewClientRequestQuotaManager(cfg, reg),
	}
}

func NewReplicationQuotaManager(cfg *config.Config, reg prometheus.Registerer) *ReplicationQuotaManager {
	return &ReplicationQuotaManager{
		bound: int64(cfg.QuotaWindowSec * 1000),
		rate: promauto.NewGauge(prometheus.GaugeOpts{
			Name: "replica_quota_rate",
			Help: "Current replication rate",
		}),
	}
}

func (q *ReplicationQuotaManager) Record(_ context.Context, value int64) error {
	q.rate.Add(float64(value))
	return nil
}

func (q *ReplicationQuotaManager) IsThrottled(tp types.TopicPartition) bool {
	q.mu.RLock()
	defer q.mu.RUnlock()
	if val, ok := q.throttled.Load(tp); ok && val.(bool) {
		return true
	}
	return q.rate.Value() > float64(q.bound)
}
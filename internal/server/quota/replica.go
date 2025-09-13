// Copyright 2025 Alex1997377. All rights reserved.
// Use of this source code is governed by the Apache 2.0
// license that can be found in the LICENSE file.

package quota

import (
	"context"
	"sync"

	"github.com/prometheus/client_golang/prometheus"
)

type ReplicationQuotaManager struct {
    throttled sync.Map
    rate      prometheus.Gauge
    bound     int64
    mu        sync.RWMutex
}

func (q *ReplicationQuotaManager) Record(_ context.Context, value int64) error {
    q.rate.Add(float64(value))
    return nil
}

func (q *ReplicationQuotaManager) IsThrottled(tp TopicPartition) bool {
    // Lookup
    return false
}

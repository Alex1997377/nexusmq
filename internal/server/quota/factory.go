// Copyright 2025 Alex1997377. All rights reserved.
// Use of this source code is governed by the Apache 2.0
// license that can be found in the LICENSE file.

package quota

import (
    "sync"

    "github.com/prometheus/client_golang/prometheus"
)

type QuotaManagers struct {
    Leader    ReplicaQuota
    Follower  ReplicaQuota
    Request   ClientRequestQuota
    // ... 
}

type Factory struct{}

func (f *Factory) New(cfg *Config, reg prometheus.Registerer) *QuotaManagers {
    return &QuotaManagers{
        Leader:  NewReplicationQuotaManager(cfg, reg),
        // ...
    }
}

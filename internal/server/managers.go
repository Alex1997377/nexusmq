// Copyright 2025 Alex1997377. All rights reserved.
// Use of this source code is governed by the Apache 2.0
// license that can be found in the LICENSE file.

package server

import (
	"context"
	"sync"
	"time"

	"github.com/hashicorp/raft"
	"go.uber.org/zap"
)

// ReplicaManager — core replication
type ReplicaManager struct {
    cfg         *Config
    logger      *zap.Logger
    raft        *raft.Raft
    logMgr      *LogManager
    isr         sync.Map // topic -> []int32 (replicas)
    mu          sync.RWMutex
}

func (r *ReplicaManager) Start(ctx context.Context) error {
    r.mu.Lock()
    defer r.mu.Unlock()
    // Raft bootstrap...
    go r.replicateLoop(ctx) // goroutine для ISR sync
    return nil
}

func (r *ReplicaManager) Fetch(ctx context.Context, tp TopicPartition, offset int64) ([]byte, error) {
    // Stub: log fetch
    return nil, nil
}

func (r *ReplicaManager) replicateLoop(ctx context.Context) {
    ticker := time.NewTicker(time.Second)
    defer ticker.Stop()
    for {
        select {
        case <-ctx.Done(): return
        case <-ticker.C:
            // Check ISR, elect leader...
        }
    }
}

// LogManager — storage
type LogManager struct {
    dirs      []string
    retention time.Duration
    mu        sync.RWMutex
    segments  sync.Map // partition -> *Segment
}

func (l *LogManager) Append(ctx context.Context, tp TopicPartition, data []byte) error {
    // Stub: mmap append, zero-copy
    return nil
}

// SharePartitionManager — shared groups
type SharePartitionManager struct {
    cache    *SharePartitionCache
    replica  *ReplicaManager
    timer    *time.Ticker
    wg       sync.WaitGroup
}

func (s *SharePartitionManager) Start(ctx context.Context) error {
    s.wg.Add(1)
    go s.eventLoop(ctx)
    return nil
}

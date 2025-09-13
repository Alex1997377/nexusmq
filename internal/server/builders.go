// Copyright 2025 Alex1997377. All rights reserved.
// Use of this source code is governed by the Apache 2.0
// license that can be found in the LICENSE file.

package server

import (
	"context"
	"fmt"
	"sync"

	"github.com/hashicorp/raft"
	"github.com/prometheus/client_golang/prometheus"
	"go.uber.org/zap"
	"google.golang.org/grpc"
)

// Config — shared config (YAML-loadable)
type Config struct {
    LogDirs         []string
    Replication     int
    RetentionMs     int64
    QuotaWindowSec  int
    // ... from KafkaConfig
}

// ReplicaManagerBuilder
type ReplicaManagerBuilder struct {
    cfg              *Config
    metrics          *prometheus.Registry
    logger           *zap.Logger
    raft             *raft.Raft
    logMgr           *LogManager
    // ... deps from Kafka
}

func NewReplicaManagerBuilder() *ReplicaManagerBuilder {
    return &ReplicaManagerBuilder{}
}

func (b *ReplicaManagerBuilder) WithConfig(c *Config) *ReplicaManagerBuilder { b.cfg = c; return b }
func (b *ReplicaManagerBuilder) WithLogger(l *zap.Logger) *ReplicaManagerBuilder { b.logger = l; return b }
// ... WithMetrics, WithRaft, WithLogMgr

func (b *ReplicaManagerBuilder) Build(ctx context.Context) (*ReplicaManager, error) {
    if b.cfg == nil { return nil, fmt.Errorf("config required") }
    if b.logger == nil { b.logger = zap.NewNop() }
    // Validation + init
    return &ReplicaManager{
        cfg:    b.cfg,
        logger: b.logger,
        // ... raft, metrics
    }, nil
}

// Аналогично: LogManagerBuilder, KafkaApisBuilder (gRPC server)
type LogManagerBuilder struct { /* ... */ }
type KafkaApisBuilder struct { /* ... */ }

func (b *KafkaApisBuilder) Build(ctx context.Context) (*grpc.Server, error) {
    s := grpc.NewServer()
    // Register handlers...
    return s, nil
}

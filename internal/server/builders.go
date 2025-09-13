// Copyright 2025 Alex1997377. All rights reserved.
// Use of this source code is governed by the Apache 2.0
// license that can be found in the LICENSE file.

// Package server implements the core broker components: builders, managers, handlers, etc.
// This is the foundation for our "Better-Kafka" — a distributed messaging broker superior to Apache Kafka.
// We evolve Kafka's architecture: pure Go concurrency (goroutines/channels), zero-copy I/O, built-in Raft consensus,
// adaptive quotas, and DevOps-ready (hot-reload, K8s CRDs). No ZooKeeper/KRaft deps, no Scala/Java overhead.
// Lessons from Kafka: Fluent DI via builders, but Go-ified — no Option.empty(), validation with contexts.

// TODO: High Priority: Core DI и Validation (Фундамент, как в KafkaServer.startup())
// [ ] High: Определи Config struct (YAML-loadable) — fields: LogDirs []string, BrokerID int, Replication int, RetentionMs int64, QuotaWindowSec int, GRPCPort int. Добавь UnmarshalYAML для viper/fsnotify (hot-reload). *Почему?* KafkaConfig — bottleneck (properties parsing); у нас — zero-alloc. *Study:* core/src/main/scala/kafka/server/KafkaConfig.scala (properties loading, validation). *Target:* <1ms load. *DevOps:* Embed in K8s CRD (e.g., BrokerSpec.LogDirs).
// [ ] High: Impl ReplicaManagerBuilder — fields: cfg *Config, logger *zap.Logger, metrics *prometheus.Registry, raft *raft.Raft, logMgr *LogManager. Методы: WithConfig(*Config) *Builder, WithLogger(*zap.Logger), WithMetrics(*Registry), WithRaft(*raft.Raft), WithLogMgr(*LogManager). *Почему?* Kafka's ReplicaManagerBuilder — DI heart; без — no replication. *Study:* core/src/main/java/kafka/server/builders/ReplicaManagerBuilder.java (setConfig, setMetrics, build()). *Target:* Chainable <100ns (benchmark With* methods).
// [ ] High: В Build(ctx context.Context) *ReplicaManager, error: Валидация (if cfg==nil { return nil, ErrMissingConfig }), late-init metrics (promauto.NewCounterVec), return &ReplicaManager{...}. *Почему?* Kafka's build() throws RuntimeException; у нас — context-aware errors. *Study:* ReplicaManagerBuilder.build() (if logManager==null throw...). *Target:* Init <5ms (time.Since(start) in test).
// [ ] High: Аналогично: LogManagerBuilder — WithLogDirs([]string), WithRetention(time.Duration). Build() → &LogManager с mmap init (syscall.Mmap). *Почему?* LogManager — storage base; без — no append. *Study:* core/src/main/java/kafka/server/builders/LogManagerBuilder.java (setLogDirs, build() with CollectionConverters). *Target:* Dir scan <10ms (os.ReadDir on LogDirs).
// [ ] High: KafkaApisBuilder — WithReplicaMgr(*ReplicaManager), WithQuota(*QuotaManagers). Build() → *grpc.Server + Register(handlers). *Почему?* KafkaApis — API gateway; start с gRPC. *Study:* core/src/main/java/kafka/server/builders/KafkaApisBuilder.java (setReplicaManager, build() with OptionConverters). *Target:* Serve() <1s (grpc health check).

// TODO: Med Priority: Integration и Orchestration (Связь с Managers/Handlers)
// [ ] Med: В ReplicaManagerBuilder.Build(): Inject SharePartitionManager (from share/partition.go) via WithShareMgr(). *Почему?* KIP-714 integration; shared fetches без — no consumer scale. *Study:* core/src/main/java/kafka/server/share/SharePartitionManager.java (constructor with ReplicaManager). *Target:* +20% throughput в shared groups (benchmark Fetch with/without share).
// [ ] Med: Добавь WithQuota(*quota.QuotaManagers) во все builders — record metrics в init. *Почему?* Quotas из коробки (KIP-13); throttle early. *Study:* core/src/main/java/kafka/server/QuotaFactory.java (instantiate with QuotaManagers). *Target:* Quota check <50ns (atomic.AddUint64 in Record).
// [ ] Med: Hot-reload: В Build() — fsnotify.Watcher для cfg changes, channel для signals (os.Signal). *Почему?* Kafka no hot-reload; у нас — DevOps-gold. *Study:* KafkaConfig dynamic updates (KIP-133 in core/src/main/scala/kafka/server/DynamicConfig.scala). *Target:* Reload <100ms (fsnotify event → re-Build).
// [ ] Med: Validation extensions: If logDirs empty { ErrInvalidDirs }, integrate tiering check (if remoteEnabled, WithRemoteLogMgr). *Почему?* Fault-tolerance (KIP-405). *Study:* core/src/main/java/kafka/server/TierStateMachine.java (isPartitionReady). *Target:* 100% coverage в tests (go test -cover).
// [ ] Med: gRPC setup в KafkaApisBuilder: grpc.NewServer(grpc.ChainUnaryInterceptor(auth, quota, trace)). *Почему?* Async-first vs Kafka threads. *Study:* core/src/main/java/kafka/server/NetworkUtils.java (buildNetworkClient with ChannelBuilder). *Target:* 10k req/sec baseline (wrk -t12 -c400 http://localhost:8080).

// TODO: Low Priority: Observability и Polish (Масштаб и DevOps)
// [ ] Low: Embed OTel tracing: In Build() — otel.Tracer("builders"), span для init steps. *Почему?* Kafka metrics bloat; у нас — distributed tracing. *Study:* core/src/main/java/kafka/server/BrokerTopicStats.java (new BrokerTopicStats). *Target:* Span export <1ms (otel exporter).
// [ ] Low: Benchmarks: В _test.go — BenchmarkBuildReplicaManager(b *testing.B) { for i:=0; i<b.N; i++ { builder.Build(ctx) } }. *Почему?* Perf-first; Kafka hotspots. *Target:* >1M ops/sec (go test -bench=Build).
// [ ] Low: Docs: Godoc comments для всех методов (e.g., // WithConfig sets broker config, validates LogDirs). *Почему?* Clean code (Uncle Bob). *Study:* Javadoc в builders (e.g., ReplicaManagerBuilder.setConfig).
// [ ] Low: Error types: Custom ErrMissingDep, ErrInvalidConfig (errors.Is compatible). *Почему?* Typed errors vs Kafka strings. *Target:* Zero panics (go test -race).
// [ ] Low: K8s hooks: Config с env vars (os.Getenv("K8S_POD_NAME")), CRD hints в comments. *Почему?* DevOps-ready. *Study:* Kafka K8s operator (strimzi.io, CRD examples).

package server

import (
	"context"
	"fmt"
	"time"

	"github.com/Alex1997377/nexusmq/internal/server/quota"
	"github.com/hashicorp/raft"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"go.uber.org/zap"
	"google.golang.org/grpc"
)

// Config — shared config (YAML-loadable). TODO: High: Add UnmarshalYAML for viper/fsnotify.
type Config struct {
	LogDirs        []string          `yaml:"log_dirs"`      // TODO: Validate non-empty in UnmarshalYAML.
	BrokerID       int               `yaml:"broker_id"`
	Replication    int               `yaml:"replication_factor"`
	RetentionMs    int64             `yaml:"retention_ms"`
	QuotaWindowSec int               `yaml:"quota_window_sec"`
	GRPCPort       int               `yaml:"grpc_port"`
	RemoteEnabled  bool              `yaml:"remote_storage_enabled"` // For tiering.
}

// ErrMissingConfig — custom error. TODO: Low: Define more (ErrInvalidDirs, etc.).
var ErrMissingConfig = fmt.Errorf("missing config")

// ReplicaManager — core replication manager. TODO: High: Flesh out fields in Build().
type Replicamanager struct {
	cfg    *Config
	logger *zap.Logger
	// TODO: High: Add raft *raft.Raft, metrics *prometheus.Registry, isr sync.Map.
}

// LogManager — storage manager. TODO: High: Add segments sync.Map in Build().
type Logmanager struct {
	dirs      []string
	retention time.Duration
	// TODO: High: Add mmap handles (syscall.Mmap).
}

// ReplicaManagerBuilder — fluent builder for ReplicaManager.
type ReplicaManagerBuilder struct {
	cfg     *Config
	logger  *zap.Logger
	metrics *prometheus.Registry
	raft    *raft.Raft
	logMgr  *LogManager
	// TODO: High: Add more fields (e.g., shareMgr *SharePartitionManager).
}

// NewReplicaManagerBuilder creates a new builder. TODO: Med: Add default logger/metrics.
func NewReplicaManagerBuilder() *ReplicaManagerBuilder {
	return &ReplicaManagerBuilder{}
}

// WithConfig sets config. TODO: High: Validate LogDirs non-empty.
func (b *ReplicaManagerBuilder) WithConfig(c *Config) *ReplicaManagerBuilder {
	b.cfg = c
	return b
}

// WithLogger sets logger. TODO: Low: Add godoc: // WithLogger injects structured logger (zap).
func (b *ReplicaManagerBuilder) WithLogger(l *zap.Logger) *ReplicaManagerBuilder {
	b.logger = l
	return b
}

// TODO: High: Add WithMetrics(reg *prometheus.Registry) *ReplicaManagerBuilder { b.metrics = reg; return b }

// TODO: High: Add WithRaft(r *raft.Raft) *ReplicaManagerBuilder { b.raft = r; return b }

// TODO: High: Add WithLogMgr(lm *LogManager) *ReplicaManagerBuilder { b.logMgr = lm; return b }

// Build assembles ReplicaManager. TODO: High: Full validation + late-init (e.g., promauto.NewCounterVec).
func (b *ReplicaManagerBuilder) Build(ctx context.Context) (*ReplicaManager, error) {
	if b.cfg == nil {
		return nil, ErrMissingConfig
	}
	if b.logger == nil {
		b.logger = zap.NewNop() // TODO: Med: Hot-reload watcher here?
	}
	// TODO: Med: Inject quota: if qm := b.quota; qm != nil { rm.quota = qm }
	return &ReplicaManager{
		cfg:    b.cfg,
		logger: b.logger,
		// TODO: High: Assign raft, metrics, logMgr.
	}, nil
}

// LogManagerBuilder — stub for now. TODO: High: Full impl with WithLogDirs([]string).
type LogManagerBuilder struct {
	dirs      []string
	retention time.Duration
}

func NewLogManagerBuilder() *LogManagerBuilder {
	return &LogManagerBuilder{}
}

// WithLogDirs sets log directories. TODO: High: os.MkdirAll if needed.
func (b *LogManagerBuilder) WithLogDirs(dirs []string) *LogManagerBuilder {
	b.dirs = dirs
	return b
}

// WithRetention sets retention. TODO: High: Validate >0.
func (b *LogManagerBuilder) WithRetention(d time.Duration) *LogManagerBuilder {
	b.retention = d
	return b
}

// Build creates LogManager. TODO: High: syscall.Mmap init for segments.
func (b *LogManagerBuilder) Build() (*LogManager, error) {
	if len(b.dirs) == 0 {
		return nil, fmt.Errorf("log dirs required")
	}
	return &LogManager{
		dirs:      b.dirs,
		retention: b.retention,
	}, nil
}

// KafkaApisBuilder — API builder. TODO: High: WithReplicaMgr(rm *ReplicaManager).
type KafkaApisBuilder struct {
	replicaMgr *ReplicaManager
	quota      *quota.QuotaManagers // Assume imported from ../quota.
}

func NewKafkaApisBuilder() *KafkaApisBuilder {
	return &KafkaApisBuilder{}
}

// WithReplicaMgr sets ReplicaManager. TODO: High: Validate !=nil.
func (b *KafkaApisBuilder) WithReplicaMgr(rm *ReplicaManager) *KafkaApisBuilder {
	b.replicaMgr = rm
	return b
}

// WithQuota sets quotas. TODO: Med: Record init metrics.
func (b *KafkaApisBuilder) WithQuota(q *quota.QuotaManagers) *KafkaApisBuilder {
	b.quota = q
	return b
}

// Build creates gRPC server. TODO: Med: grpc.ChainUnaryInterceptor(auth, quota, trace).
func (b *KafkaApisBuilder) Build(ctx context.Context) (*grpc.Server, error) {
	if b.replicaMgr == nil {
		return nil, fmt.Errorf("replica manager required")
	}
	s := grpc.NewServer() // TODO: High: Register handlers from handlers.go.
	// TODO: Med: grpc_health_v1.RegisterHealthServer(s, health.New())
	return s, nil
}

func init() {
	fmt.Println("builders.go: Foundation loaded. Execute High TODO first!")
}
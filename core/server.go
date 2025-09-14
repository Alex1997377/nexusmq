// Placeholder: Main server initialization
// Copyright 2025 Alex1997377. All rights reserved.
// Use of this source code is governed by the Apache 2.0
// license that can be found in the LICENSE file.

package core

import (

)

// TODO: High: Реализовать Start с инициализацией всех компонентов. Изучить server/server.go (NATS).
// TODO: Med: Добавить K8s liveness/readiness probes. Изучить server/monitor.go.

type Server struct {
	cfg        *config.Config
	logger     *zap.Logger
	metrics    *metrics.Metrics
	replicaMgr *replication.ReplicaManager
	logMgr     *storage.LogManager
	grpcServer *grpc.Server
}

func NewServer(ctx context.Context, cfg *config.Config) (*Server, error) {
	logger := zap.NewNop()
	metrics := metrics.NewMetrics(prometheus.NewRegistry())

	logMgr, err := storage.NewLogManager(cfg.LogDirs, time.Duration(cfg.RetentionMs)*time.Millisecond, logger)
	if err != nil {
		return nil, fmt.Errorf("failed to create log manager: %w", err)
	}

	replicaMgr := replication.NewReplicaManager(cfg, logger, nil, logMgr, metrics.Registry)

	grpcServer, err := api.NewGrpcServer(replicaMgr, replication.NewQuotaManagers(cfg, metrics.Registry)).Build(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to create gRPC server: %w", err)
	}

	return &Server{
		cfg:        cfg,
		logger:     logger,
		metrics:    metrics,
		replicaMgr: replicaMgr,
		logMgr:     logMgr,
		grpcServer: grpcServer,
	}, nil
}

func (s *Server) Start(ctx context.Context) error {
	s.logger.Info("Starting server", zap.Int("broker_id", s.cfg.BrokerID))
	if err := s.replicaMgr.Start(ctx); err != nil {
		return fmt.Errorf("failed to start replica manager: %w", err)
	}
	// Запуск gRPC-сервера и network client
	return nil
}
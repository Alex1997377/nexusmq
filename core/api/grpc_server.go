// Placeholder: gRPC server with interceptors
// Copyright 2025 Alex1997377. All rights reserved.
// Use of this source code is governed by the Apache 2.0
// license that can be found in the LICENSE file.

package api

import (
	"context"

	"github.com/Alex1997377/nexusmq/core/replication"
	"google.golang.org/grpc"
	"google.golang.org/grpc/health/grpc_health_v1"
)

// TODO: High: Реализовать gRPC-сервер с интерсепторами. Изучить server/client.go (NATS).
// TODO: Med: Добавить health check через grpc_health_v1. Изучить server/monitor.go.

type GrpcServer struct {
	replicaMgr *replication.ReplicaManager
	quota      *replication.QuotaManagers
	server     *grpc.Server
}

func NewGrpcServer(replicaMgr *replication.ReplicaManager, quota *replication.QuotaManagers) *GrpcServer {
	server := grpc.NewServer(
		grpc.ChainUnaryInterceptor(
			authInterceptor(),
			quotaInterceptor(quota),
		),
	)
	return &GrpcServer{
		replicaMgr: replicaMgr,
		quota:      quota,
		server:     server,
	}
}

func (s *GrpcServer) Build(ctx context.Context) (*grpc.Server, error) {
	grpc_health_v1.RegisterHealthServer(s.server, health.New())
	RegisterBrokerServer(s.server, &Server{replicaMgr: s.replicaMgr, quota: s.quota})
	return s.server, nil
}

func authInterceptor() grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
		// Заглушка для аутентификации
		return handler(ctx, req)
	}
}

func quotaInterceptor(quota *replication.QuotaManagers) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
		// Заглушка для квот
		return handler(ctx, req)
	}
}
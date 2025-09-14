// Placeholder: gRPC handlers
// Copyright 2025 Alex1997377. All rights reserved.
// Use of this source code is governed by the Apache 2.0
// license that can be found in the LICENSE file.

package api

import (
	"context"

	"github.com/Alex1997377/nexusmq/core/replication"
	"github.com/Alex1997377/nexusmq/core/share"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// TODO: High: Реализовать Produce с LogManager.Append и квотами. Изучить server/client.go (NATS).
// TODO: High: Реализовать Fetch с ProcessFetchResp и zero-copy. Изучить server/consumer.go.
// TODO: Med: Добавить метрики Prometheus для латентности запросов. Изучить server/monitor.go.

type Server struct {
	replicaMgr *replication.ReplicaManager
	quota      *replication.QuotaManagers
	cache      *share.SharePartitionCache
}

func NewServer(replicaMgr *replication.ReplicaManager, quota *replication.QuotaManagers, cache *share.SharePartitionCache) *Server {
	return &Server{
		replicaMgr: replicaMgr,
		quota:      quota,
		cache:      cache,
	}
}

func (s *Server) DescribeTopicPartitions(ctx context.Context, req *pb.DescribeRequest) (*pb.DescribeResponse, error) {
	if !Authorize(ctx, "DESCRIBE", "TOPIC") {
		return nil, status.Error(codes.PermissionDenied, "Unauthorized")
	}
	topics := []*pb.Topic{}
	s.cache.Partitions.Range(func(key, value interface{}) bool {
		topics = append(topics, &pb.Topic{Name: key.(string)})
		return true
	})
	return &pb.DescribeResponse{Topics: topics}, nil
}

func (s *Server) Produce(ctx context.Context, req *pb.ProduceRequest) (*pb.ProduceResponse, error) {
	if s.quota.Request.IsThrottled(req.TopicPartition) {
		return nil, status.Error(codes.ResourceExhausted, "Quota exceeded")
	}
	err := s.replicaMgr.logMgr.Append(ctx, types.TopicPartition(req.TopicPartition), req.Data)
	return &pb.ProduceResponse{}, err
}

func (s *Server) Fetch(ctx context.Context, req *pb.FetchRequest) (*pb.FetchResponse, error) {
	// Заглушка для выборки
	return nil, nil
}
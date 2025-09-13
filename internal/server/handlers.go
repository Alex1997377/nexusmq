// Copyright 2025 Alex1997377. All rights reserved.
// Use of this source code is governed by the Apache 2.0
// license that can be found in the LICENSE file.

package server

import (
    "context"

    "google.golang.org/grpc/codes"
    "google.golang.org/grpc/status"
    pb "better-kafka/proto" // gen from .proto
)

// DescribeHandler
func (s *Server) DescribeTopicPartitions(ctx context.Context, req *pb.DescribeRequest) (*pb.DescribeResponse, error) {
    // Auth check (stub)
    if !s.auth.Authorize(ctx, "DESCRIBE", "TOPIC") {
        return nil, status.Error(codes.PermissionDenied, "Unauthorized")
    }
    // Metadata fetch (stub)
    return &pb.DescribeResponse{Topics: []*pb.Topic{}}, nil
}

// ProduceHandler, FetchHandler stubs...
func (s *Server) Produce(ctx context.Context, req *pb.ProduceRequest) (*pb.ProduceResponse, error) {
    return nil, nil
}
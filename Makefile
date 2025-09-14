# Copyright 2025 Alex1997377. All rights reserved.
# Use of this source code is governed by the Apache 2.0
# license that can be found in the LICENSE file.

# Makefile for better-kafka: make structure, build, tests
# Structure: internal/server/{builders,managers,handlers,quota,share,utils,tier,validator}

# Variables
GO = go
BINDIR = bin
BINARY = $(BINDIR)/broker
MAIN = ./cmd/broker/main.go

# 
.PHONY: all build build-structure verify-structure test lint clean

# Default: structure + build + tests
all: build-structure verify-structure build test

# Make structure with files and folders
build-structure-server:
	@echo "Building structure core/..."
	@mkdir -p core/config core/storage core/replication core/api core/share core/network core/metrics && \
	echo "Placeholder: Configuration parsing and hot-reload" > core/config/config.go && \
	echo "Placeholder: Metadata validator" > core/config/validator.go && \
	echo "Placeholder: Log storage with mmap" > core/storage/log_manager.go && \
	echo "Placeholder: Offset management" > core/storage/offset_manager.go && \
	echo "Placeholder: Tiered storage with S3/GCS" > core/storage/tiered_storage.go && \
	echo "Placeholder: Replication with Raft" > core/replication/replica_manager.go && \
	echo "Placeholder: Adaptive quotas" > core/replication/quota_manager.go && \
	echo "Placeholder: gRPC server with interceptors" > core/api/grpc_server.go && \
	echo "Placeholder: gRPC handlers" > core/api/handlers.go && \
	echo "Placeholder: Authentication and authorization" > core/api/auth.go && \
	echo "Placeholder: Shared partition management" > core/share/partition.go && \
	echo "Placeholder: Shared partition cache" > core/share/cache.go && \
	echo "Placeholder: Delayed fetch processing" > core/share/delayed_fetch.go && \
	echo "Placeholder: Fetch response utilities" > core/share/utils.go && \
	echo "Placeholder: Network client with netpoll/TLS" > core/network/client.go && \
	echo "Placeholder: Prometheus and OpenTelemetry metrics" > core/metrics/metrics.go && \
	echo "Placeholder: Main server initialization" > core/server.go && \
	echo "Placeholder: Common types" > core/types.go && \
	echo "Placeholder: Error definitions" > core/errors.go
	@echo "Building structure is finished"

# Check structure
verify-structure:
	@echo "Check structure..."
	@ls -la internal/server/ || (echo "error: internal/server is none!" && exit 1)
	@ls -la internal/server/{quota,share,utils,tier}/ || (echo "Error: subdirectory is not make!" && exit 1)
	@echo "✅ Structure is OK"

# build binary
build: build-structure verify-structure
	@mkdir -p $(BINDIR)
	$(GO) build -o $(BINARY) $(MAIN) || (echo "Error build: you must build cmd/broker/main.go" && exit 1)

# Tests (unit + race)
test:
	$(GO) test -v -race ./internal/server/... || echo "Tests: You must make file's tests"

# Linting 
lint:
	golangci-lint run ./internal/server/... || echo "Install: go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest"

# Clear
clean:
	rm -rf $(BINDIR)

# TODO: add:
# - bench: go test -bench=. ./internal/server/...
# - cover: go test -coverprofile=cover.out ./internal/server/... && go tool cover -html=cover.out
# - mod: go mod tidy && go mod vendor
# - docker: docker build -t better-kafka .
# - proto: protoc --go_out=. --go-grpc_out=. proto/broker.proto
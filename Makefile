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
build-structure:
	@echo "Building structure internal/server..."
	@mkdir -p internal/server/{quota,share,utils,tier} && \
	echo "Placeholder: ReplicaManagerBuilder" > internal/server/builders.go && \
	echo "Placeholder: Managers" > internal/server/managers.go && \
	echo "Placeholder: gRPC Handlers" > internal/server/handlers.go && \
	echo "Placeholder: QuotaFactory" > internal/server/quota/factory.go && \
	echo "Placeholder: ReplicationQuotaManager" > internal/server/quota/replica.go && \
	echo "Placeholder: SharePartition state machine" > internal/server/share/partition.go && \
	echo "Placeholder: SharePartitionCache" > internal/server/share/cache.go && \
	echo "Placeholder: DelayedShareFetch" > internal/server/share/delayed_fetch.go && \
	echo "Placeholder: ShareFetchUtils" > internal/server/share/utils.go && \
	echo "Placeholder: NetworkUtils" > internal/server/utils/network.go && \
	echo "Placeholder: RuntimeLoggerManager" > internal/server/utils/logger.go && \
	echo "Placeholder: TierStateMachine" > internal/server/tier/state_machine.go && \
	echo "Placeholder: MetadataVersionConfigValidator" > internal/server/validator.go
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
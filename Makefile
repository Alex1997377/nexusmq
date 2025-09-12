# Copyright 2025 Alex1997377. All rights reserved.
# Use of this source code is governed by the Apache 2.0
# license that can be found in the LICENSE file.

# Project variables
BINARY_NAME := kafka-go
GO_VERSION := 1.21
MODULE_NAME := github.com/your-username/your-kafka-go

# Build directories
BUILD_DIR := ./bin
CMD_DIR := ./cmd/broker

# Go related variables
GOBASE := $(shell pwd)
GOPATH := $(GOBASE)/vendor:$(GOBASE)
GOBIN := $(GOBASE)/bin
GOFILES := $(wildcard *.go)

# Use linker flags to set version information
VERSION := 0.1.0
BUILD_TIME := $(shell date +%Y-%m-%d_%T)
GIT_HASH := $(shell git rev-parse --short HEAD)

LDFLAGS=-ldflags "-X main.Version=$(VERSION) -X main.BuildTime=$(BUILD_TIME) -X main.GitHash=$(GIT_HASH)"

.PHONY: all build clean test run help

all: check test build

## build: Build the binary
build:
	@echo "Building $(BINARY_NAME)..."
	@mkdir -p $(BUILD_DIR)
	@go build $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME) $(CMD_DIR)

## clean: Remove built binaries
clean:
	@echo "Cleaning..."
	@rm -rf $(BUILD_DIR)
	@rm -rf coverage.txt

## test: Run tests with coverage
test:
	@echo "Running tests..."
	@go test -v -race -coverprofile=coverage.txt -covermode=atomic ./...

## run: Build and run the broker
run: build
	@echo "Starting $(BINARY_NAME)..."
	@./$(BUILD_DIR)/$(BINARY_NAME)

## docker-build: Build a Docker image
docker-build:
	@docker build -t $(BINARY_NAME):$(VERSION) .

## help: Display this help message
help:
	@echo "Available targets:"
	@awk '/^[a-zA-Z\-\_0-9]+:/ { \
		helpMessage = match(lastLine, /^## (.*)/); \
		if (helpMessage) { \
			helpCommand = substr($$1, 0, index($$1, ":")-1); \
			helpMessage = substr(lastLine, RSTART + 3, RLENGTH); \
			printf "  %-20s %s\n", helpCommand, helpMessage; \
		} \
	} \
	{ lastLine = $$0 }' $(MAKEFILE_LIST)
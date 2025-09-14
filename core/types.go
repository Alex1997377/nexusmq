// Placeholder: Common types
// Copyright 2025 Alex1997377. All rights reserved.
// Use of this source code is governed by the Apache 2.0
// license that can be found in the LICENSE file.

package core

import (
	
)

// TODO: High: Определить TopicPartition и OffsetMetadata. Изучить server/stream.go (NATS).
// TODO: Med: Добавить сериализацию для gRPC. Изучить server/client.go.

type TopicPartition struct {
	Topic     string
	Partition int32
}

type OffsetMetadata struct {
	Offset int64
	Data   []byte
}

type SharePartitionKey string
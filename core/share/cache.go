// Placeholder: Shared partition cache
// Copyright 2025 Alex1997377. All rights reserved.
// Use of this source code is governed by the Apache 2.0
// license that can be found in the LICENSE file.

package share

import (
	
)

// TODO: High: Реализовать ComputeIfAbsent с sync.Map.LoadOrStore. Изучить server/memstore.go (NATS).
// TODO: Med: Добавить очистку кэша с TTL. Изучить server/memstore.go (метод pruneOldMessages).

type SharePartitionCache struct {
	partitions sync.Map
	groups     sync.Map // string -> map[TopicIdPartition]struct{}
}

func NewSharePartitionCache() *SharePartitionCache {
	return &SharePartitionCache{}
}

func (c *SharePartitionCache) ComputeIfAbsent(key SharePartitionKey, fn func(SharePartitionKey) *SharePartition) *SharePartition {
	if val, ok := c.partitions.Load(key); ok {
		return val.(*SharePartition)
	}
	newPartition := fn(key)
	if actual, loaded := c.partitions.LoadOrStore(key, newPartition); !loaded {
		return newPartition
	}
	return actual.(*SharePartition)
}

func (c *SharePartitionCache) StartCleanup(ctx context.Context, ttl time.Duration) {
	ticker := time.NewTicker(ttl)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			c.partitions.Range(func(key, value interface{}) bool {
				c.partitions.Delete(key)
				return true
			})
		}
	}
}
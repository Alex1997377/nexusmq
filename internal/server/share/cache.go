// Copyright 2025 Alex1997377. All rights reserved.
// Use of this source code is governed by the Apache 2.0
// license that can be found in the LICENSE file.

package share

import "sync"

type SharePartitionCache struct {
    partitions sync.Map
    groups     sync.Map // string -> map[TopicIdPartition]struct{}
}

func (c *SharePartitionCache) ComputeIfAbsent(key SharePartitionKey, fn func(key) *SharePartition) *SharePartition {
    // Atomic load/store
    return nil
}

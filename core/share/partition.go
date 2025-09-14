// Placeholder: Shared partition management
// Copyright 2025 Alex1997377. All rights reserved.
// Use of this source code is governed by the Apache 2.0
// license that can be found in the LICENSE file.

package share

import (
	
)

// TODO: High: Добавить StoreOffset и LoadOffset. Изучить server/stream.go (NATS).
// TODO: Med: Интегрировать с replica_manager.go для синхронизации. Изучить server/cluster.go.

type SharePartition struct {
	mu        sync.RWMutex
	fetchLock uuid.UUID
	offsets   sync.Map // int64 -> *types.OffsetMetadata
}

func NewSharePartition() *SharePartition {
	return &SharePartition{offsets: sync.Map{}}
}

func (p *SharePartition) Acquire(ctx context.Context, id uuid.UUID) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.fetchLock != uuid.Nil {
		return types.ErrLocked
	}
	p.fetchLock = id
	return nil
}

func (p *SharePartition) StoreOffset(offset int64, metadata *types.OffsetMetadata) {
	p.offsets.Store(offset, metadata)
}

func (p *SharePartition) LoadOffset(offset int64) (*types.OffsetMetadata, bool) {
	val, ok := p.offsets.Load(offset)
	if !ok {
		return nil, false
	}
	return val.(*types.OffsetMetadata), true
}
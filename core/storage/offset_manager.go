// Placeholder: Offset management
// Copyright 2025 Alex1997377. All rights reserved.
// Use of this source code is governed by the Apache 2.0
// license that can be found in the LICENSE file.

package storage

import (
	
)

// TODO: High: Реализовать StoreOffset и LoadOffset. Изучить server/stream.go (NATS).
// TODO: Med: Интегрировать с Raft для синхронизации смещений. Изучить server/cluster.go.

type OffsetManager struct {
	offsets sync.Map // int64 -> *OffsetMetadata
}

func NewOffsetManager() *OffsetManager {
	return &OffsetManager{offsets: sync.Map{}}
}

func (m *OffsetManager) StoreOffset(offset int64, metadata *types.OffsetMetadata) {
	m.offsets.Store(offset, metadata)
}

func (m *OffsetManager) LoadOffset(offset int64) (*types.OffsetMetadata, bool) {
	val, ok := m.offsets.Load(offset)
	if !ok {
		return nil, false
	}
	return val.(*types.OffsetMetadata), true
}
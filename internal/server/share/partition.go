// Copyright 2025 Alex1997377. All rights reserved.
// Use of this source code is governed by the Apache 2.0
// license that can be found in the LICENSE file.

package share

import (
	"context"
	"sync"

	"github.com/google/uuid"
)

type SharePartition struct {
    mu        sync.RWMutex
    fetchLock uuid.UUID
    offsets   sync.Map // int64 -> OffsetMetadata
}

func (p *SharePartition) Acquire(ctx context.Context, id uuid.UUID) error {
    p.mu.Lock()
    defer p.mu.Unlock()
    if p.fetchLock != uuid.Nil { return ErrLocked }
    p.fetchLock = id
    return nil
}

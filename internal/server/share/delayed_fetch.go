// Copyright 2025 Alex1997377. All rights reserved.
// Use of this source code is governed by the Apache 2.0
// license that can be found in the LICENSE file.

package share

import (
	"context"
	"time"
)

type DelayedShareFetch struct {
    ctx    context.Context
    cancel context.CancelFunc
    timer  *time.Timer
}

func (d *DelayedShareFetch) Run() {
    select {
    case <-d.ctx.Done(): return
    case <-d.timer.C: d.complete()
    }
}

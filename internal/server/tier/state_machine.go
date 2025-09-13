// Copyright 2025 Alex1997377. All rights reserved.
// Use of this source code is governed by the Apache 2.0
// license that can be found in the LICENSE file.

package tier

import "context"

type TierStateMachine struct {
    rlm *RemoteLogManager // stub
}

func (t *TierStateMachine) BuildState(ctx context.Context, tp TopicPartition) error {
    // Fetch remote, truncate
    return nil
}
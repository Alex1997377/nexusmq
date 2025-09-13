// Copyright 2025 Alex1997377. All rights reserved.
// Use of this source code is governed by the Apache 2.0
// license that can be found in the LICENSE file.

package utils

import "go.uber.org/zap"

type RuntimeLoggerManager struct {
    nodeID int
    logger *zap.Logger
}

func (m *RuntimeLoggerManager) ApplyChanges(ops []Op) error {
    // SetLevel
    return nil
}
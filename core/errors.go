// Placeholder: Error definitions
// Copyright 2025 Alex1997377. All rights reserved.
// Use of this source code is governed by the Apache 2.0
// license that can be found in the LICENSE file.

package core

import (
	"errors"

	"go.uber.org/zap"
)

// TODO: High: Определить все ошибки с gRPC status codes. Изучить server/client.go (NATS).
// TODO: Med: Добавить логирование ошибок через zap.Logger. Изучить server/log.go.

var (
	ErrMissingConfig = errors.New("missing configuration")
	ErrLocked        = errors.New("partition locked")
)

func LogError(logger *zap.Logger, err error, msg string) {
	logger.Error(msg, zap.Error(err))
}
// Placeholder: Metadata validator
// Copyright 2025 Alex1997377. All rights reserved.
// Use of this source code is governed by the Apache 2.0
// license that can be found in the LICENSE file.

package config

import (
	"github.com/Alex1997377/nexusmq/core/share"
	"go.uber.org/zap"
)

// TODO: High: Реализовать OnUpdate с интеграцией SharePartitionCache (share/cache.go). Изучить server/cluster.go (NATS).
// TODO: Med: Добавить логирование через zap.Logger. Изучить server/log.go (NATS).

type MetadataVersionConfigValidator struct {
	cfg    *Config
	logger *zap.Logger
	cache  *share.SharePartitionCache
}

func NewMetadataVersionConfigValidator(cfg *Config, logger *zap.Logger, cache *share.SharePartitionCache) *MetadataVersionConfigValidator {
	return &MetadataVersionConfigValidator{
		cfg:    cfg,
		logger: logger,
		cache:  cache,
	}
}

func (v *MetadataVersionConfigValidator) OnUpdate(delta *MetadataDelta) {
	v.cache.Partitions.Range(func(key, value interface{}) bool {
		// Валидация метаданных для каждой партиции
		v.logger.Info("Validating partition metadata", zap.Any("key", key))
		return true
	})
}
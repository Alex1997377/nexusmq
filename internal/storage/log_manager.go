package storage

import (
	"sync"
	"time"
)

// Copyright 2025 Alex1997377. All rights reserved.
// Use of this source code is governed by the Apache 2.0
// license that can be found in the LICENSE file.

// TODO: 1. Определить структуру LogManager
type LogManager struct {
    logs    map[string]map[int32]*Log    // topic -> partition -> Log
    // config  LogManagerConfig
    dataDir string
    mu      sync.RWMutex
}

// TODO: 6. Реализовать конструктор NewLogManager(config LogManagerConfig) *LogManager
// TODO: 7. Добавить инициализацию мапы логов и фоновых горутин


// TODO: 8. Реализовать методы:
func (lm *LogManager) GetOrCreateLog(topic string, partition int32) (*Log, error)
func (lm *LogManager) DeleteLog(topic string, partition int32) error
func (lm *LogManager) AllLogs() []*Log
//   - Close() error

// TODO: 9. Реализовать фоновые процессы:
func (lm *LogManager) StartCleaner(interval time.Duration) // Фоновая очистка
//   - startRecovery() - восстановление логов после перезапуска

// TODO: 10. Добавить метрики и логирование операций
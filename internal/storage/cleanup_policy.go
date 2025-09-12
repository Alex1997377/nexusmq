package storage
// Copyright 2025 Alex1997377. All rights reserved.
// Use of this source code is governed by the Apache 2.0
// license that can be found in the LICENSE file.

// TODO: 1. Определить интерфейс CleanupPolicy
type CleanupPolicy interface {
    ShouldClean(segment *Segment) bool
    Clean(log *Log) error
    Type() string
}

// TODO: 2. Реализовать политику удаления по времени
// Реализации:
type DeletePolicy struct {
    retentionMs int64
    maxBytes    int64
}

// TODO: 3. Реализовать политику компактизации
type CompactPolicy struct {
    deleteRatio float64
    minCleanableRatio float64
}

// TODO: 4. Реализовать методы для DeletePolicy:
// Методы:
func (p *DeletePolicy) ShouldClean(segment *Segment) bool {
    // Проверка по времени и размеру
    return true
}
func (p *CompactPolicy) Clean(log *Log) error {
    // Удаление дубликатов по ключу
    return nil
}

func (p *CompactPolicy) Type() string {
    return ""
}

// TODO: 6. Реализовать фабрику политик NewCleanupPolicy(config CleanupConfig) CleanupPolicy

// TODO: 7. Добавить метрики для мониторинга процесса очистки
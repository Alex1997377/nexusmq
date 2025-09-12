package storage

import "os"

// Copyright 2025 Alex1997377. All rights reserved.
// Use of this source code is governed by the Apache 2.0
// license that can be found in the LICENSE file.

// TODO: 1. Определить структуры индексов
type IndexType int

const (
	OffsetIndex IndexType = iota
	TimeIndex
)

// TODO: 4. Определить основную структуру Index
type Index struct {
	file      *os.File
	indexType IndexType
	entries   []IndexEntry // Кэш в памяти для быстрого поиска
}

// TODO: 2. Определить структуру IndexEntry
type IndexEntry struct {
	// TODO: 3. Поля: Offset, Position, Timestamp, ...
	Offset    int64
	Position  int64
	Timestamp int64 // Для временного индекса
}

// TODO: 6. Реализовать методы:
//   - NewIndex(path string, indexType IndexType) (*Index, error)
func (i *Index) Find(offset int64) (position int64, err error)
func (i *Index) Append(entry IndexEntry) error

//   - FindByTimestamp(timestamp int64) (offset int64, err error)
func (i *Index) Truncate(entries int) error

//   - Sync() error
//   - Close() error

// TODO: 7. Реализовать бинарный поиск по отсортированным записям

// TODO: 8. Реализовать периодическую синхронизацию на диск

// TODO: 9. Реализовать восстановление индекса из файла при запуске

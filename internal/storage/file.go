package storage

import "os"

// Copyright 2025 Alex1997377. All rights reserved.
// Use of this source code is governed by the Apache 2.0
// license that can be found in the LICENSE file.

// TODO: 1. Определить структуру MappedFile
type MappedFile struct {
    file    *os.File
    data    []byte                   // Mapped region
    size    int64
    pos     int64                    // Текущая позиция
    //   - mu sync.RWMutex
}

// TODO: 3. Реализовать методы:
func NewMappedFile(path string, size int64) (*MappedFile, error)
func (mf *MappedFile) Append(data []byte) (position int64, err error)
func (mf *MappedFile) ReadAt(position int64, size int64) ([]byte, error)
func (mf *MappedFile) Sync() error
func (mf *MappedFile) Close() error

// TODO: 4. Реализовать mmap отображение файла

// TODO: 5. Реализовать безопасное расширение файла при необходимости

// TODO: 6. Добавить обработку ошибок ввода-вывода

// TODO: 7. Реализовать кэширование для частых операций чтения
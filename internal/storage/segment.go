package storage

// Copyright 2025 Alex1997377. All rights reserved.
// Use of this source code is governed by the Apache 2.0
// license that can be found in the LICENSE file.

import (
	"os"
	"sync"
)

// TODO: 1. Определить структуру Segment
// Segment представляет собой один сегмент лога.
type Segment struct {
	// TODO: 2. Добавить поля:
	mu         sync.RWMutex // для конкуретного доступа
	baseOffset int64        // Первое смещение в этом сегменте
	nextOffset int64        // Смещение для следующего сообщения
	indexFile  *os.File     // Файл индекса (.index)
	dataFile   *os.File     // Файл данных (.log)
	//   - logFile *MappedFile (файл данных)
	//   - offsetIndex *Index (индекс смещений)
	//   - timeIndex *Index (временной индекс)
	//   - created time.Time (время создания)
	//   - size int64 (размер в байтах)
	index []IndexEntry // Индекс в памяти (упрощенно)
}

// NewSegment создает новый сегмент.
func NewSegment(dir string, baseOffset int64) (*Segment, error) {
	// TODO: Реализовать открытие/создание файлов dataFile и indexFile
	// по пути: dir + "/" + string(baseOffset) + ".log" (и .index)
	return &Segment{
		baseOffset: baseOffset,
		nextOffset: baseOffset,
	}, nil
}

// TODO: 4. Реализовать восстановление существующего сегмента при инициализации

// TODO: 5. Реализовать основные методы:
// Append добавляет сообщение в сегмент.
func (s *Segment) Append(message *Message) (int64, error) {
	s.Lock()
	defer s.Unlock()

	// TODO: 5.1. Сериализовать сообщение в байты
	// TODO: 5.2. Записать в dataFile, получить позицию (position)
	// TODO: 5.3. Добавить запись в индекс (в память): {Offset: message.Offset, Position: position}
	// TODO: 5.4. Периодически сбрасывать индекс на диск (fsync)

	assignedOffset := s.nextOffset
	s.nextOffset++
	return assignedOffset, nil
}

// Read читает сообщение по заданному offset.
func (s *Segment) Read(offset int64) (*Message, error) {
	s.RLock()
	defer s.RUnlock()

	// TODO: 5.1. Найти в индексе позицию (position) для offset
	// TODO: 5.2. Прочитать байты из dataFile с позиции position
	// TODO: 5.3. Десериализовать байты в структуру Message
	return &Message{Offset: offset}, nil
}

//   - ReadRange(startOffset, endOffset int64) ([]*Record, error)

//   - Close() error

//   - Delete() error

// TODO: 6. Реализовать методы индексации:
//   - updateOffsetIndex(offset, position int64) error
//   - updateTimeIndex(timestamp, offset int64) error
//   - findPosition(offset int64) (int64, error) - поиск позиции по смещению

// TODO: 7. Реализовать методы для работы с временными метками:
//   - findOffsetByTimestamp(timestamp int64) (int64, error)

// TODO: 8. Реализовать валидацию:
//   - validate() error - проверка целостности сегмента
//   - recover() error - восстановление после сбоя

// TODO: 9. Добавить методы для получения метаинформации:
//   - BaseOffset() int64
//   - Size() int64
//   - IsEmpty() bool
//   - CreatedTime() time.Time

// TODO: 10. Реализовать безопасное закрытие и синхронизацию:
//   - Sync() error - принудительная синхронизация на диск
//   - isWritable() bool - проверка возможности записи

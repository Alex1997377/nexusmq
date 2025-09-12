package storage

// Copyright 2025 Alex1997377. All rights reserved.
// Use of this source code is governed by the Apache 2.0
// license that can be found in the LICENSE file.

// TODO: 1. Определить основную структуру Log
// Log управляет сегментами лога.
type Log struct {
	// TODO: 2. Добавить поля:
	dir           string
	config        *Config
	activeSegment *Segment   // Активный сегмент для записи
	segments      []*Segment // Все сегменты (включая активный)
	//   - cleanupPolicy CleanupPolicy (политика очистки)
	//   - mu sync.RWMutex (для конкурентного доступа)
	//   - nextOffset int64 (следующее смещение)
}

// TODO: 3. Реализовать конструктор NewLog(dir string, config LogConfig) (*Log, error)

// TODO: 4. Реализовать восстановление существующего лога при инициализации

// TODO: 5. Реализовать основные методы:
// Append добавляет сообщение в лог.
func (l *Log) Append(message *Message) (int64, error) {
	// TODO: 1. Проверить, не переполнен ли активный сегмент.
	// 2. Если переполнен, "ротировать" сегмент (закрыть текущий и создать новый).
	// 3. Делегировать запись в activeSegment.Append().
	return l.activeSegment.Append(message)
}

// Read читает сообщение по offset.
func (l *Log) Read(offset int64) (*Message, error) {
	// TODO: 1. Найти сегмент, который содержит данный offset.
	// 2. Делегировать чтение в segment.Read(offset).
	for _, segment := range l.segments {
		if offset >= segment.baseOffset && offset < segment.nextOffset {
			return segment.Read(offset)
		}
	}
	return nil, ErrOffsetNotFound
}

func (l *Log) Truncate(offset int64) error

//   - Delete() error

//   - Close() error

// TODO: 6. Реализовать внутренние методы:

func (l *Log) MaybeRoll() error // Создание нового сегмента при необходимости

//   - createNewSegment() error - создание нового сегмента

//   - findSegment(offset int64) (*Segment, error) - поиск сегмента по смещению

// TODO: 7. Реализовать методы для очистки:
//   - deleteOldSegments() error - удаление старых сегментов
//   - compact() error - компактизация лога

// TODO: 8. Добавить метрики:
//   - Размер лога в байтах
//   - Количество сегментов
//   - Статус очистки

// TODO: 9. Реализовать восстановление после сбоя:
//   - recover() error - восстановление целостности лога
//   - validateSegments() error - проверка целостности сегментов

// TODO: 10. Добавить логирование ключевых операций

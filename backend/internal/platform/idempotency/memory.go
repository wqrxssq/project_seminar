package idempotency

import (
	"context"
	"sync"
)

// Memory is an in-process Store for unit tests. It is not safe across gateway replicas.
type Memory struct {
	mu   sync.Mutex
	data map[string]Record
}

// NewMemory returns an empty memory store.
func NewMemory() *Memory {
	return &Memory{data: make(map[string]Record)}
}

var _ Store = (*Memory)(nil)

// Create inserts rec if key is free.
func (m *Memory) Create(_ context.Context, key string, rec Record) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.data[key]; ok {
		return ErrKeyExists
	}
	m.data[key] = cloneRecord(rec)
	return nil
}

// Get returns the stored record.
func (m *Memory) Get(_ context.Context, key string) (Record, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	rec, ok := m.data[key]
	if !ok {
		return Record{}, ErrNotFound
	}
	return cloneRecord(rec), nil
}

// Put overwrites key.
func (m *Memory) Put(_ context.Context, key string, rec Record) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.data[key] = cloneRecord(rec)
	return nil
}

// Delete removes key. Missing keys are ignored.
func (m *Memory) Delete(_ context.Context, key string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.data, key)
	return nil
}

func cloneRecord(rec Record) Record {
	rec.Body = append([]byte(nil), rec.Body...)
	return rec
}

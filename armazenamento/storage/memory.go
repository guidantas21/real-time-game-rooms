package storage

import (
	"context"
	"encoding/json"
	"sync"
	"time"
)

// MemoryStore é uma implementação in-memory de Store, útil para testes
// unitários de código que depende de storage.Store sem precisar subir
// Redis (nem miniredis). Não usar em produção — não persiste, não é
// compartilhada entre instâncias.
type MemoryStore struct {
	mu   sync.Mutex
	data map[string]entry
}

type entry struct {
	data      []byte
	expiresAt time.Time // zero value = sem expiração
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{data: make(map[string]entry)}
}

func (m *MemoryStore) Save(_ context.Context, key string, value any, ttl time.Duration) error {
	data, err := json.Marshal(value)
	if err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	e := entry{data: data}
	if ttl > 0 {
		e.expiresAt = time.Now().Add(ttl)
	}
	m.data[key] = e
	return nil
}

func (m *MemoryStore) Load(_ context.Context, key string, dest any) (bool, error) {
	m.mu.Lock()
	e, ok := m.data[key]
	if ok && !e.expiresAt.IsZero() && time.Now().After(e.expiresAt) {
		delete(m.data, key)
		ok = false
	}
	m.mu.Unlock()
	if !ok {
		return false, nil
	}
	if err := json.Unmarshal(e.data, dest); err != nil {
		return false, err
	}
	return true, nil
}

func (m *MemoryStore) Delete(_ context.Context, key string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.data, key)
	return nil
}

func (m *MemoryStore) Ping(_ context.Context) error {
	return nil
}

var _ Store = (*MemoryStore)(nil)

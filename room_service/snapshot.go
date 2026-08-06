package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

// SnapshotStore encapsula a leitura/escrita do estado da sala no Redis
// (Armazenamento de Estado — ADR-002). Isolar essa responsabilidade em seu
// próprio arquivo/tipo mantém RoomManager livre de detalhes de serialização
// e de chave, facilitando trocar o backend de persistência no futuro.
type SnapshotStore struct {
	rdb *redis.Client
	ttl time.Duration
}

func snapshotKey(roomID string) string {
	return "room:state:" + roomID
}

func newSnapshotStore(rdb *redis.Client, ttl time.Duration) *SnapshotStore {
	return &SnapshotStore{rdb: rdb, ttl: ttl}
}

// Save grava o snapshot da sala com TTL, evitando acúmulo de salas mortas.
func (s *SnapshotStore) Save(ctx context.Context, state *RoomState) error {
	data, err := json.Marshal(state)
	if err != nil {
		return fmt.Errorf("erro ao serializar snapshot da sala %s: %w", state.RoomID, err)
	}
	if err := s.rdb.Set(ctx, snapshotKey(state.RoomID), data, s.ttl).Err(); err != nil {
		return fmt.Errorf("erro ao salvar snapshot da sala %s: %w", state.RoomID, err)
	}
	return nil
}

// Load recupera o snapshot da sala. Retorna (nil, nil) quando a sala não
// existe (ainda) no Redis — isso não é um erro, apenas ausência de estado.
func (s *SnapshotStore) Load(ctx context.Context, roomID string) (*RoomState, error) {
	data, err := s.rdb.Get(ctx, snapshotKey(roomID)).Bytes()
	if errors.Is(err, redis.Nil) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("erro ao carregar snapshot da sala %s: %w", roomID, err)
	}

	var state RoomState
	if err := json.Unmarshal(data, &state); err != nil {
		return nil, fmt.Errorf("erro ao desserializar snapshot da sala %s: %w", roomID, err)
	}
	return &state, nil
}

// Delete remove o snapshot — usado quando uma sala é encerrada explicitamente.
func (s *SnapshotStore) Delete(ctx context.Context, roomID string) error {
	if err := s.rdb.Del(ctx, snapshotKey(roomID)).Err(); err != nil {
		return fmt.Errorf("erro ao remover snapshot da sala %s: %w", roomID, err)
	}
	return nil
}

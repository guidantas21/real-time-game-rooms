// Package storage implementa o container "Armazenamento" do Diagrama C4
// Nível 2 (Database: Redis) — guarda o snapshot do estado da sala/sessão,
// com TTL para expirar salas encerradas automaticamente (ADR-002).
//
// A interface Store é agnóstica ao formato do valor: qualquer struct
// serializável em JSON pode ser salva/carregada. Isso permite reusar o
// mesmo módulo tanto para o snapshot de sala (RoomState) quanto para
// qualquer outro estado que o serviço precise persistir.
package storage

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

// ErrNotFound é retornado por implementações quando a chave não existe.
// Load usa (found bool, err error) em vez de erro sentinela para deixar
// o caller explícito sobre o caso "não existe" sem precisar de errors.Is.
var ErrNotFound = errors.New("storage: chave não encontrada")

// Store é o contrato do módulo de Armazenamento. Qualquer implementação
// (Redis, in-memory para testes, etc.) deve satisfazer esta interface,
// permitindo trocar o backend sem alterar o Gateway ou o Room Service.
type Store interface {
	// Save serializa value em JSON e grava em key com o TTL informado.
	// ttl <= 0 significa "sem expiração".
	Save(ctx context.Context, key string, value any, ttl time.Duration) error

	// Load busca key e desserializa em dest (deve ser ponteiro).
	// Retorna found=false (sem erro) quando a chave não existe.
	Load(ctx context.Context, key string, dest any) (found bool, err error)

	// Delete remove a chave. Não é erro deletar uma chave inexistente.
	Delete(ctx context.Context, key string) error

	// Ping verifica a saúde da conexão com o backend (usado em /healthz).
	Ping(ctx context.Context) error
}

// RedisStore é a implementação de produção do Store, usando Redis como
// backend — o mapeamento direto do container "Armazenamento" do C4.
type RedisStore struct {
	client *redis.Client
	prefix string
}

// NewRedisStore cria um RedisStore. prefix é prependado a toda chave
// (ex.: "room:state:") para namespacing, evitando colisão com chaves de
// outros módulos (Rate Limiter, Event Bus) no mesmo Redis.
func NewRedisStore(client *redis.Client, prefix string) *RedisStore {
	return &RedisStore{client: client, prefix: prefix}
}

func (s *RedisStore) key(k string) string {
	return s.prefix + k
}

func (s *RedisStore) Save(ctx context.Context, key string, value any, ttl time.Duration) error {
	data, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("storage: erro ao serializar valor: %w", err)
	}
	if ttl <= 0 {
		ttl = 0 // redis trata 0 como "sem expiração" no SET
	}
	if err := s.client.Set(ctx, s.key(key), data, ttl).Err(); err != nil {
		return fmt.Errorf("storage: erro ao gravar no redis: %w", err)
	}
	return nil
}

func (s *RedisStore) Load(ctx context.Context, key string, dest any) (bool, error) {
	data, err := s.client.Get(ctx, s.key(key)).Bytes()
	if errors.Is(err, redis.Nil) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("storage: erro ao ler do redis: %w", err)
	}
	if err := json.Unmarshal(data, dest); err != nil {
		return false, fmt.Errorf("storage: erro ao desserializar valor: %w", err)
	}
	return true, nil
}

func (s *RedisStore) Delete(ctx context.Context, key string) error {
	if err := s.client.Del(ctx, s.key(key)).Err(); err != nil {
		return fmt.Errorf("storage: erro ao remover chave: %w", err)
	}
	return nil
}

func (s *RedisStore) Ping(ctx context.Context) error {
	return s.client.Ping(ctx).Err()
}

var _ Store = (*RedisStore)(nil)

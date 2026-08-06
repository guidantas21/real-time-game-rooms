// Package eventbus implementa o container "Event Bus" do Diagrama C4
// Nível 2 (Message Bus: Redis Pub/Sub) — distribui eventos de mudança de
// estado (join, start_challenge, challenge_start etc.) entre o Gateway e
// o Room Service, de forma assíncrona (padrão Event-Driven Architecture).
//
// A interface Bus abstrai o transporte, permitindo trocar Redis Pub/Sub
// por outro backend (ex.: NATS, Kafka) sem alterar quem publica/consome.
package eventbus

import (
	"context"
	"fmt"

	"github.com/redis/go-redis/v9"
)

// Message é um evento recebido de uma Subscription.
type Message struct {
	// Channel é o canal exato em que a mensagem foi publicada (útil
	// quando a subscription usa um pattern, ex. "room:*:in").
	Channel string
	Payload []byte
}

// Bus é o contrato do módulo Event Bus.
type Bus interface {
	// Publish envia payload para channel. Não bloqueia esperando
	// subscribers (semântica fire-and-forget do Pub/Sub).
	Publish(ctx context.Context, channel string, payload []byte) error

	// Subscribe se inscreve em um pattern (glob-style, ex. "room:*:in")
	// e retorna uma Subscription para consumir as mensagens.
	Subscribe(ctx context.Context, pattern string) (Subscription, error)
}

// Subscription representa uma inscrição ativa. Deve ser fechada com
// Close() quando não for mais necessária, para liberar a conexão.
type Subscription interface {
	// Channel retorna o canal Go em que as mensagens chegam. É fechado
	// quando a Subscription é fechada ou a conexão cai.
	Channel() <-chan Message
	Close() error
}

// RedisBus é a implementação de produção do Bus, usando Redis Pub/Sub.
type RedisBus struct {
	client *redis.Client
}

// NewRedisBus cria um RedisBus sobre um *redis.Client já configurado.
func NewRedisBus(client *redis.Client) *RedisBus {
	return &RedisBus{client: client}
}

func (b *RedisBus) Publish(ctx context.Context, channel string, payload []byte) error {
	if err := b.client.Publish(ctx, channel, payload).Err(); err != nil {
		return fmt.Errorf("eventbus: erro ao publicar em %q: %w", channel, err)
	}
	return nil
}

func (b *RedisBus) Subscribe(ctx context.Context, pattern string) (Subscription, error) {
	pubsub := b.client.PSubscribe(ctx, pattern)

	// Confirma que a subscription foi de fato aceita pelo Redis antes de
	// devolver ao caller, evitando perder mensagens publicadas logo em
	// seguida por causa de uma inscrição ainda "em voo".
	if _, err := pubsub.Receive(ctx); err != nil {
		_ = pubsub.Close()
		return nil, fmt.Errorf("eventbus: erro ao inscrever em %q: %w", pattern, err)
	}

	out := make(chan Message)
	go func() {
		defer close(out)
		for msg := range pubsub.Channel() {
			out <- Message{Channel: msg.Channel, Payload: []byte(msg.Payload)}
		}
	}()

	return &redisSubscription{pubsub: pubsub, out: out}, nil
}

type redisSubscription struct {
	pubsub *redis.PubSub
	out    chan Message
}

func (s *redisSubscription) Channel() <-chan Message { return s.out }
func (s *redisSubscription) Close() error            { return s.pubsub.Close() }

var _ Bus = (*RedisBus)(nil)

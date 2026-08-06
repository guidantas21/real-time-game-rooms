package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
)

const (
	inboundPattern    = "room:*:in"
	inboundSuffix     = ":in"
	outboundKeyPrefix = "room:"
	outboundKeySuffix = ":out"
)

// EventBus isola toda a interação com o Redis Pub/Sub (Event Bus), tanto o
// consumo de eventos publicados pelo Gateway quanto a publicação dos eventos
// gerados pelo Serviço de Sala — incluindo o disparo sincronizado do
// desafio, que é a responsabilidade do "broadcast".
type EventBus struct {
	rdb *redis.Client
}

func newEventBus(rdb *redis.Client) *EventBus {
	return &EventBus{rdb: rdb}
}

func outboundChannel(roomID string) string {
	return outboundKeyPrefix + roomID + outboundKeySuffix
}

// roomIDFromChannel extrai o ID da sala de um canal "room:<id>:in".
func roomIDFromChannel(channel string) (string, error) {
	if !strings.HasPrefix(channel, outboundKeyPrefix) || !strings.HasSuffix(channel, inboundSuffix) {
		return "", fmt.Errorf("canal inesperado: %q", channel)
	}
	roomID := strings.TrimSuffix(strings.TrimPrefix(channel, outboundKeyPrefix), inboundSuffix)
	if roomID == "" {
		return "", fmt.Errorf("canal sem room_id: %q", channel)
	}
	return roomID, nil
}

// Subscribe escuta o padrão room:*:in e invoca handler para cada mensagem
// recebida do Gateway, já decodificada em InboundEvent.
func (b *EventBus) Subscribe(ctx context.Context, handler func(ctx context.Context, roomID string, evt InboundEvent)) error {
	pubsub := b.rdb.PSubscribe(ctx, inboundPattern)
	defer pubsub.Close()

	if _, err := pubsub.Receive(ctx); err != nil {
		return fmt.Errorf("erro ao assinar %s: %w", inboundPattern, err)
	}

	ch := pubsub.Channel()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case msg, ok := <-ch:
			if !ok {
				return nil
			}
			roomID, err := roomIDFromChannel(msg.Channel)
			if err != nil {
				log.Println("evento recebido em canal inválido:", err)
				continue
			}

			var evt InboundEvent
			if err := json.Unmarshal([]byte(msg.Payload), &evt); err != nil {
				log.Printf("sala %s: mensagem inválida recebida no event bus: %v", roomID, err)
				continue
			}
			handler(ctx, roomID, evt)
		}
	}
}

func (b *EventBus) publish(ctx context.Context, roomID string, evt OutboundEvent) error {
	evt.RoomID = roomID
	evt.ServerTime = time.Now()

	data, err := json.Marshal(evt)
	if err != nil {
		return fmt.Errorf("erro ao serializar evento %s da sala %s: %w", evt.Type, roomID, err)
	}
	if err := b.rdb.Publish(ctx, outboundChannel(roomID), data).Err(); err != nil {
		return fmt.Errorf("erro ao publicar evento %s da sala %s: %w", evt.Type, roomID, err)
	}
	return nil
}

func (b *EventBus) PublishRoomUpdated(ctx context.Context, state *RoomState) error {
	return b.publish(ctx, state.RoomID, OutboundEvent{
		Type:    OutboundRoomUpdated,
		Players: state.Players,
	})
}

func (b *EventBus) PublishError(ctx context.Context, roomID, message string) error {
	return b.publish(ctx, roomID, OutboundEvent{
		Type:    OutboundError,
		Message: message,
	})
}

// PublishChallengeScheduled, PublishChallengeStart e PublishChallengeFinished
// vivem em broadcast.go — mantidas ali por serem, em conjunto, o "arquivo de
// broadcast" responsável por sincronizar o relógio e disparar o desafio.

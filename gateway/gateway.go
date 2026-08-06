package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"

	"github.com/gorilla/websocket"
	"github.com/redis/go-redis/v9"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

// Gateway implementa o contêiner "WebSocket Gateway" do C4 (item 1.2):
// mantém as conexões persistentes com os jogadores e encaminha eventos
// entre eles e o Serviço de Sala, via Event Bus. Rate Limiter e Broadcast
// (a lógica de sincronização do desafio) são responsabilidade de outros
// componentes do sistema — o Gateway só entrega, no canal room:<id>:out,
// o que o Serviço de Sala decidiu publicar.
type Gateway struct {
	rdb *redis.Client
	hub *Hub
}

func newGateway(rdb *redis.Client, hub *Hub) *Gateway {
	return &Gateway{rdb: rdb, hub: hub}
}

func inboundChannel(room string) string { return "room:" + room + ":in" }

const outboundPattern = "room:*:out"

func (g *Gateway) publishInbound(ctx context.Context, room string, evt InboundEvent) {
	data, err := json.Marshal(evt)
	if err != nil {
		log.Println("erro ao serializar evento de entrada:", err)
		return
	}
	if err := g.rdb.Publish(ctx, inboundChannel(room), data).Err(); err != nil {
		log.Println("erro ao publicar no event bus:", err)
	}
}

// wsHandler faz o upgrade da conexão HTTP para WebSocket, registra o
// cliente no Hub, publica join/leave no Event Bus e mantém o loop de
// leitura das mensagens do jogador (item 3.1/4.5).
func (g *Gateway) wsHandler(w http.ResponseWriter, r *http.Request) {
	room := r.URL.Query().Get("room")
	playerID := r.URL.Query().Get("player")
	if room == "" || playerID == "" {
		http.Error(w, "parâmetros 'room' e 'player' são obrigatórios", http.StatusBadRequest)
		return
	}

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println("erro no upgrade da conexão:", err)
		return
	}
	defer conn.Close()

	client := &Client{conn: conn, room: room, playerID: playerID}
	g.hub.join(client)
	defer func() {
		g.hub.leave(client)
		g.publishInbound(context.Background(), room, InboundEvent{Type: InboundLeave, Player: playerID})
		log.Printf("jogador %s desconectado da sala %s", playerID, room)
	}()

	g.publishInbound(r.Context(), room, InboundEvent{Type: InboundJoin, Player: playerID})
	log.Printf("jogador %s conectado na sala %s", playerID, room)

	for {
		_, msg, err := conn.ReadMessage()
		if err != nil {
			return
		}

		// Repassa a mensagem do jogador (ex.: start_challenge) para o
		// Serviço de Sala via Event Bus, sem reinterpretar o conteúdo — o
		// contrato desses eventos é definido pelo room-service.
		if err := g.rdb.Publish(r.Context(), inboundChannel(room), msg).Err(); err != nil {
			log.Println("erro ao publicar no event bus:", err)
		}
	}
}

// subscribeBroadcast escuta os eventos publicados pelo Serviço de Sala
// (canal room:<id>:out) e entrega para todos os clientes conectados na sala
// correspondente nesta instância do Gateway. Quando e o que publicar
// (sincronização do cronômetro/desafio) é decidido em outro componente —
// aqui é só a entrega ao socket.
func (g *Gateway) subscribeBroadcast(ctx context.Context) error {
	pubsub := g.rdb.PSubscribe(ctx, outboundPattern)
	defer pubsub.Close()

	if _, err := pubsub.Receive(ctx); err != nil {
		return fmt.Errorf("erro ao assinar %s: %w", outboundPattern, err)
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
			room, err := roomIDFromOutboundChannel(msg.Channel)
			if err != nil {
				log.Println("evento de broadcast em canal inválido:", err)
				continue
			}
			g.hub.broadcast(room, []byte(msg.Payload))
		}
	}
}

// roomIDFromOutboundChannel extrai o ID da sala de um canal "room:<id>:out".
func roomIDFromOutboundChannel(channel string) (string, error) {
	const prefix, suffix = "room:", ":out"
	if !strings.HasPrefix(channel, prefix) || !strings.HasSuffix(channel, suffix) {
		return "", fmt.Errorf("canal inesperado: %q", channel)
	}
	room := strings.TrimSuffix(strings.TrimPrefix(channel, prefix), suffix)
	if room == "" {
		return "", fmt.Errorf("canal sem room_id: %q", channel)
	}
	return room, nil
}

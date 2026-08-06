package main

import (
	"log"
	"sync"

	"github.com/gorilla/websocket"
)

// wsConn é a porção da API de *websocket.Conn usada pelo Hub, extraída como
// interface para permitir testar o broadcast com uma conexão falsa.
type wsConn interface {
	WriteMessage(messageType int, data []byte) error
}

// Client representa uma conexão WebSocket ativa de um jogador em uma sala.
type Client struct {
	conn     wsConn
	room     string
	playerID string
}

// Hub mantém, em memória, os clientes conectados agrupados por sala,
// permitindo o disparo sincronizado do desafio (broadcast) para todos os
// jogadores de uma mesma sala conectados a esta instância do Gateway
// (item 1.2/4.1).
type Hub struct {
	mu      sync.RWMutex
	clients map[string]map[*Client]bool
}

func newHub() *Hub {
	return &Hub{clients: make(map[string]map[*Client]bool)}
}

func (h *Hub) join(c *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.clients[c.room] == nil {
		h.clients[c.room] = make(map[*Client]bool)
	}
	h.clients[c.room][c] = true
}

// leave remove o cliente do Hub. Quando ele era o último da sala nesta
// instância, remove também a entrada da sala, evitando acumular mapas
// vazios em memória.
func (h *Hub) leave(c *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()
	delete(h.clients[c.room], c)
	if len(h.clients[c.room]) == 0 {
		delete(h.clients, c.room)
	}
}

func (h *Hub) broadcast(room string, msg []byte) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	for c := range h.clients[room] {
		if err := c.conn.WriteMessage(websocket.TextMessage, msg); err != nil {
			log.Printf("erro ao enviar broadcast para jogador %s na sala %s: %v", c.playerID, room, err)
		}
	}
}

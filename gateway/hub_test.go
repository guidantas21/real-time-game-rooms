package main

import (
	"errors"
	"sync"
	"testing"
)

// fakeConn grava as mensagens enviadas via WriteMessage, permitindo testar
// o Hub sem uma conexão WebSocket real.
type fakeConn struct {
	mu   sync.Mutex
	sent [][]byte
	fail bool
}

func (f *fakeConn) WriteMessage(_ int, data []byte) error {
	if f.fail {
		return errors.New("falha simulada de escrita")
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.sent = append(f.sent, data)
	return nil
}

func (f *fakeConn) messages() [][]byte {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.sent
}

func TestHubBroadcastReachesOnlySameRoom(t *testing.T) {
	h := newHub()
	connA := &fakeConn{}
	connB := &fakeConn{}
	a := &Client{conn: connA, room: "room-a", playerID: "alice"}
	b := &Client{conn: connB, room: "room-b", playerID: "bob"}
	h.join(a)
	h.join(b)

	h.broadcast("room-a", []byte("hello"))

	if got := connA.messages(); len(got) != 1 || string(got[0]) != "hello" {
		t.Fatalf("cliente da room-a deveria ter recebido a mensagem, got %v", got)
	}
	if got := connB.messages(); len(got) != 0 {
		t.Fatalf("cliente da room-b não deveria ter recebido nada, got %v", got)
	}
}

func TestHubLeaveRemovesClientAndEmptyRoom(t *testing.T) {
	h := newHub()
	conn := &fakeConn{}
	c := &Client{conn: conn, room: "room-a", playerID: "alice"}
	h.join(c)
	h.leave(c)

	h.broadcast("room-a", []byte("hello"))

	if got := conn.messages(); len(got) != 0 {
		t.Fatalf("cliente que saiu não deveria receber broadcast, got %v", got)
	}

	h.mu.RLock()
	_, exists := h.clients["room-a"]
	h.mu.RUnlock()
	if exists {
		t.Fatal("sala vazia deveria ter sido removida do mapa de clientes")
	}
}

func TestHubBroadcastSurvivesWriteErrors(t *testing.T) {
	h := newHub()
	failing := &fakeConn{fail: true}
	ok := &fakeConn{}
	h.join(&Client{conn: failing, room: "room-a", playerID: "alice"})
	h.join(&Client{conn: ok, room: "room-a", playerID: "bob"})

	h.broadcast("room-a", []byte("hello"))

	if got := ok.messages(); len(got) != 1 {
		t.Fatalf("cliente saudável deveria ter recebido a mensagem mesmo com falha no outro, got %v", got)
	}
}

package eventbus

import (
	"context"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
)

func newTestBus(t *testing.T) (*RedisBus, *redis.Client) {
	t.Helper()
	mr, err := miniredis.Run()
	if err != nil {
		t.Fatalf("erro ao subir miniredis: %v", err)
	}
	t.Cleanup(mr.Close)

	client := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	t.Cleanup(func() { _ = client.Close() })

	return NewRedisBus(client), client
}

func TestRedisBus_PublishSubscribe(t *testing.T) {
	bus, _ := newTestBus(t)
	ctx := context.Background()

	sub, err := bus.Subscribe(ctx, "room:*:in")
	if err != nil {
		t.Fatalf("Subscribe() erro: %v", err)
	}
	defer sub.Close()

	if err := bus.Publish(ctx, "room:room-1:in", []byte(`{"type":"join","player":"alice"}`)); err != nil {
		t.Fatalf("Publish() erro: %v", err)
	}

	select {
	case msg := <-sub.Channel():
		if msg.Channel != "room:room-1:in" {
			t.Fatalf("Channel = %q, esperava %q", msg.Channel, "room:room-1:in")
		}
		if string(msg.Payload) != `{"type":"join","player":"alice"}` {
			t.Fatalf("Payload inesperado: %s", msg.Payload)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timeout esperando mensagem no event bus")
	}
}

func TestRedisBus_SubscribeIsolatedByRoom(t *testing.T) {
	bus, _ := newTestBus(t)
	ctx := context.Background()

	subIn, err := bus.Subscribe(ctx, "room:*:in")
	if err != nil {
		t.Fatalf("Subscribe(in) erro: %v", err)
	}
	defer subIn.Close()

	subOut, err := bus.Subscribe(ctx, "room:*:out")
	if err != nil {
		t.Fatalf("Subscribe(out) erro: %v", err)
	}
	defer subOut.Close()

	// Publica só no canal "out" — o Room Service publica o disparo do
	// desafio aqui, e o Gateway (assinante de *:out) deve receber.
	if err := bus.Publish(ctx, "room:room-9:out", []byte(`{"type":"challenge_start"}`)); err != nil {
		t.Fatalf("Publish() erro: %v", err)
	}

	select {
	case msg := <-subOut.Channel():
		if msg.Channel != "room:room-9:out" {
			t.Fatalf("Channel = %q, esperava room:room-9:out", msg.Channel)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timeout: subscriber de 'out' não recebeu a mensagem")
	}

	// O subscriber de "in" não deveria ter recebido nada.
	select {
	case msg := <-subIn.Channel():
		t.Fatalf("subscriber de 'in' recebeu mensagem inesperada: %+v", msg)
	case <-time.After(200 * time.Millisecond):
		// esperado: nenhuma mensagem chega
	}
}

func TestRedisBus_MultiplePublishesOrdered(t *testing.T) {
	bus, _ := newTestBus(t)
	ctx := context.Background()

	sub, err := bus.Subscribe(ctx, "room:room-5:in")
	if err != nil {
		t.Fatalf("Subscribe() erro: %v", err)
	}
	defer sub.Close()

	events := []string{"join:alice", "join:bob", "start_challenge"}
	for _, e := range events {
		if err := bus.Publish(ctx, "room:room-5:in", []byte(e)); err != nil {
			t.Fatalf("Publish(%q) erro: %v", e, err)
		}
	}

	for _, want := range events {
		select {
		case msg := <-sub.Channel():
			if string(msg.Payload) != want {
				t.Fatalf("Payload = %q, esperava %q", msg.Payload, want)
			}
		case <-time.After(2 * time.Second):
			t.Fatalf("timeout esperando evento %q", want)
		}
	}
}

func TestRedisBus_CloseStopsChannel(t *testing.T) {
	bus, _ := newTestBus(t)
	ctx := context.Background()

	sub, err := bus.Subscribe(ctx, "room:*:in")
	if err != nil {
		t.Fatalf("Subscribe() erro: %v", err)
	}

	if err := sub.Close(); err != nil {
		t.Fatalf("Close() erro: %v", err)
	}

	select {
	case _, ok := <-sub.Channel():
		if ok {
			t.Fatal("Channel() ainda entregando mensagens após Close()")
		}
		// ok == false: canal fechado corretamente
	case <-time.After(2 * time.Second):
		t.Fatal("timeout esperando o canal fechar após Close()")
	}
}

package main

import "context"

// broadcast.go concentra a responsabilidade de sincronizar o relógio e
// disparar o desafio simultaneamente para todos os jogadores de uma sala
// (item 3.3 / 1.1 / 4.1). O agendamento em si (quando e sob quais regras um
// desafio pode começar) é decidido pelo RoomManager (room.go); aqui vive
// apenas a publicação dos eventos que materializam essa sincronização no
// Event Bus (Redis Pub/Sub), consumidos pelo container "Broadcast" do
// WebSocket Gateway e repassados a todas as conexões da sala.
//
// Duas etapas compõem a sincronização:
//
//  1. challenge_scheduled — publicado no instante em que o desafio é
//     agendado, carregando ChallengeAt (instante alvo, no relógio do
//     servidor) e ServerTime (instante atual do servidor). Os clientes usam
//     a diferença (ChallengeAt - ServerTime) para calibrar sua própria
//     contagem regressiva, compensando a latência de rede individual de
//     cada jogador — em vez de confiarem no próprio relógio local.
//
//  2. challenge_start — publicado no instante exato em que o desafio deve
//     começar (após o RoomManager aguardar o countdown), fazendo o disparo
//     de fato chegar a todos os jogadores da sala ao mesmo tempo,
//     respeitando a meta de latência p95 < 200ms do fan-out.

// PublishChallengeScheduled anuncia o agendamento do desafio, permitindo que
// os clientes sincronizem sua contagem regressiva com o relógio do servidor.
func (b *EventBus) PublishChallengeScheduled(ctx context.Context, state *RoomState) error {
	at := state.ChallengeAt
	return b.publish(ctx, state.RoomID, OutboundEvent{
		Type:        OutboundChallengeScheduled,
		Players:     state.Players,
		ChallengeAt: &at,
	})
}

// PublishChallengeStart dispara o evento síncrono do desafio em si — este é
// o evento que efetivamente inicia o desafio para todos os jogadores da sala
// ao mesmo tempo.
func (b *EventBus) PublishChallengeStart(ctx context.Context, state *RoomState) error {
	at := state.ChallengeAt
	return b.publish(ctx, state.RoomID, OutboundEvent{
		Type:        OutboundChallengeStart,
		Players:     state.Players,
		ChallengeAt: &at,
	})
}

// PublishChallengeFinished encerra a rodada para todos os jogadores da sala.
func (b *EventBus) PublishChallengeFinished(ctx context.Context, state *RoomState) error {
	return b.publish(ctx, state.RoomID, OutboundEvent{
		Type:    OutboundChallengeFinished,
		Players: state.Players,
	})
}

package main

import "time"

// Phase representa o estado do ciclo de vida de uma sala/rodada.
//
//	waiting    -> aguardando jogadores entrarem.
//	countdown  -> desafio agendado, contagem regressiva em andamento.
//	challenge  -> desafio em andamento (disparado para todos os jogadores).
//	finished   -> rodada encerrada, sala pode ser reaproveitada ou expirar.
type Phase string

const (
	PhaseWaiting   Phase = "waiting"
	PhaseCountdown Phase = "countdown"
	PhaseChallenge Phase = "challenge"
	PhaseFinished  Phase = "finished"
)

// RoomState é o snapshot da sala persistido no Redis (Armazenamento de
// Estado), usado para reconexão sem perda total de progresso (ADR-002).
type RoomState struct {
	RoomID  string   `json:"room_id"`
	Phase   Phase    `json:"phase"`
	Players []string `json:"players"`

	// ChallengeAt é o instante (relógio do servidor) em que o desafio deve
	// disparar para todos os jogadores simultaneamente — base da
	// sincronização de relógio (item 3.3).
	ChallengeAt time.Time `json:"challenge_at,omitempty"`

	// ChallengeSeq incrementa a cada novo desafio agendado na sala. Permite
	// que o disparo assíncrono (goroutine) detecte se foi superado por um
	// reset/novo agendamento antes de fazer o broadcast (evita corrida).
	ChallengeSeq int `json:"challenge_seq"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func newRoomState(roomID string) *RoomState {
	now := time.Now()
	return &RoomState{
		RoomID:    roomID,
		Phase:     PhaseWaiting,
		Players:   []string{},
		CreatedAt: now,
		UpdatedAt: now,
	}
}

func (s *RoomState) hasPlayer(playerID string) bool {
	for _, p := range s.Players {
		if p == playerID {
			return true
		}
	}
	return false
}

func (s *RoomState) addPlayer(playerID string) {
	if playerID == "" || s.hasPlayer(playerID) {
		return
	}
	s.Players = append(s.Players, playerID)
}

func (s *RoomState) removePlayer(playerID string) {
	for i, p := range s.Players {
		if p == playerID {
			s.Players = append(s.Players[:i], s.Players[i+1:]...)
			return
		}
	}
}

// --- Eventos trafegados no Event Bus (Redis Pub/Sub) ---

// InboundType enumera os tipos de mensagem aceitos no canal room:<id>:in,
// publicados pelo WebSocket Gateway.
type InboundType string

const (
	InboundJoin            InboundType = "join"
	InboundLeave           InboundType = "leave"
	InboundStartChallenge  InboundType = "start_challenge"
	InboundFinishChallenge InboundType = "finish_challenge"
)

// InboundEvent é a mensagem recebida do Gateway via canal room:<id>:in.
type InboundEvent struct {
	Type   InboundType `json:"type"`
	Player string      `json:"player,omitempty"`
}

// OutboundType enumera os tipos de evento publicados pelo Serviço de Sala no
// canal room:<id>:out, consumidos pelo Broadcast do Gateway.
type OutboundType string

const (
	// OutboundChallengeScheduled é emitido assim que o desafio é agendado,
	// carregando o instante alvo (ChallengeAt) para que os clientes
	// sincronizem sua contagem regressiva local com o relógio do servidor.
	OutboundChallengeScheduled OutboundType = "challenge_scheduled"

	// OutboundChallengeStart é o disparo sincronizado do desafio em si.
	OutboundChallengeStart OutboundType = "challenge_start"

	OutboundChallengeFinished OutboundType = "challenge_finished"
	OutboundRoomUpdated       OutboundType = "room_updated"
	OutboundError             OutboundType = "error"
)

// OutboundEvent é a mensagem publicada no canal room:<id>:out.
type OutboundEvent struct {
	Type        OutboundType `json:"type"`
	RoomID      string       `json:"room_id"`
	Players     []string     `json:"players,omitempty"`
	ChallengeAt *time.Time   `json:"challenge_at,omitempty"`
	ServerTime  time.Time    `json:"server_time"`
	Message     string       `json:"message,omitempty"`
}

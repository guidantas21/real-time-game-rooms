package main

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"
)

// RoomManager concentra o ciclo de vida das salas e as regras de
// sincronização do desafio (item 3.3): quem pode entrar/sair, quando um
// desafio pode ser agendado e como o estado transita entre fases.
//
// O estado "de verdade" (fonte da verdade) vive no Redis via SnapshotStore,
// suportando reconexão (ADR-002). O RoomManager mantém, por sala, um mutex
// em memória apenas para serializar operações concorrentes dentro desta
// mesma instância do processo (ex.: duas mensagens da mesma sala chegando
// em paralelo) — evitando condições de corrida do tipo "leitura-modificação-
// escrita" no snapshot.
type RoomManager struct {
	cfg       Config
	snapshots *SnapshotStore
	bus       *EventBus

	locksMu sync.Mutex
	locks   map[string]*sync.Mutex
}

func newRoomManager(cfg Config, snapshots *SnapshotStore, bus *EventBus) *RoomManager {
	return &RoomManager{
		cfg:       cfg,
		snapshots: snapshots,
		bus:       bus,
		locks:     make(map[string]*sync.Mutex),
	}
}

// lockFor retorna (criando se necessário) o mutex associado a uma sala.
func (m *RoomManager) lockFor(roomID string) *sync.Mutex {
	m.locksMu.Lock()
	defer m.locksMu.Unlock()
	l, ok := m.locks[roomID]
	if !ok {
		l = &sync.Mutex{}
		m.locks[roomID] = l
	}
	return l
}

// HandleInbound aplica um evento recebido do Gateway (canal room:<id>:in) ao
// estado da sala, persiste o snapshot resultante e dispara os efeitos
// colaterais (agendamento de desafio, notificações) quando aplicável.
func (m *RoomManager) HandleInbound(ctx context.Context, roomID string, evt InboundEvent) error {
	lock := m.lockFor(roomID)
	lock.Lock()
	defer lock.Unlock()

	state, err := m.loadOrCreate(ctx, roomID)
	if err != nil {
		return err
	}

	switch evt.Type {
	case InboundJoin:
		m.applyJoin(state, evt.Player)
	case InboundLeave:
		m.applyLeave(state, evt.Player)
	case InboundStartChallenge:
		return m.startChallenge(ctx, state)
	case InboundFinishChallenge:
		return m.finishChallenge(ctx, state)
	default:
		log.Printf("sala %s: evento desconhecido ignorado: %q", roomID, evt.Type)
		return nil
	}

	state.UpdatedAt = time.Now()
	if err := m.snapshots.Save(ctx, state); err != nil {
		return err
	}
	return m.bus.PublishRoomUpdated(ctx, state)
}

func (m *RoomManager) loadOrCreate(ctx context.Context, roomID string) (*RoomState, error) {
	state, err := m.snapshots.Load(ctx, roomID)
	if err != nil {
		return nil, err
	}
	if state == nil {
		state = newRoomState(roomID)
	}
	return state, nil
}

func (m *RoomManager) applyJoin(state *RoomState, playerID string) {
	state.addPlayer(playerID)
	// Uma sala finalizada volta a aceitar jogadores para uma nova rodada.
	if state.Phase == PhaseFinished {
		state.Phase = PhaseWaiting
		state.ChallengeAt = time.Time{}
	}
}

func (m *RoomManager) applyLeave(state *RoomState, playerID string) {
	state.removePlayer(playerID)
}

// startChallenge implementa as regras de sincronização (item 3.3):
//   - só agenda um novo desafio se a sala não estiver já em contagem/desafio
//     (evita reagendar/duplicar o disparo);
//   - exige o mínimo de jogadores configurado;
//   - usa o relógio do servidor como referência única (ChallengeAt), evitando
//     deriva entre os relógios dos clientes;
//   - incrementa ChallengeSeq para que o disparo assíncrono (goroutine) só
//     faça o broadcast se ainda for o agendamento vigente daquela sala.
func (m *RoomManager) startChallenge(ctx context.Context, state *RoomState) error {
	if state.Phase == PhaseCountdown || state.Phase == PhaseChallenge {
		log.Printf("sala %s: start_challenge ignorado, desafio já em andamento (fase=%s)", state.RoomID, state.Phase)
		return nil
	}
	if len(state.Players) < m.cfg.MinPlayersToStart {
		return m.bus.PublishError(ctx, state.RoomID, fmt.Sprintf(
			"jogadores insuficientes para iniciar o desafio (mínimo %d)", m.cfg.MinPlayersToStart))
	}

	state.Phase = PhaseCountdown
	state.ChallengeAt = time.Now().Add(m.cfg.ChallengeCountdown)
	state.ChallengeSeq++
	state.UpdatedAt = time.Now()

	if err := m.snapshots.Save(ctx, state); err != nil {
		return err
	}

	// Avisa desde já o instante alvo (server_time + challenge_at) para que
	// os clientes sincronizem sua contagem regressiva local (item 3.3).
	if err := m.bus.PublishChallengeScheduled(ctx, state); err != nil {
		return err
	}

	seq := state.ChallengeSeq
	go m.dispatchAt(state.RoomID, state.ChallengeAt, seq)
	return nil
}

// dispatchAt aguarda até o instante agendado e então dispara o desafio
// (broadcast.go) — desde que nenhum reagendamento mais recente tenha
// invalidado esse agendamento nesse meio tempo (checado via ChallengeSeq).
func (m *RoomManager) dispatchAt(roomID string, at time.Time, seq int) {
	timer := time.NewTimer(time.Until(at))
	defer timer.Stop()
	<-timer.C

	ctx := context.Background()
	lock := m.lockFor(roomID)
	lock.Lock()
	defer lock.Unlock()

	state, err := m.snapshots.Load(ctx, roomID)
	if err != nil {
		log.Printf("sala %s: erro ao carregar snapshot para disparo do desafio: %v", roomID, err)
		return
	}
	if state == nil || state.ChallengeSeq != seq || state.Phase != PhaseCountdown {
		// Sala expirou, foi resetada ou um novo desafio foi agendado
		// enquanto este disparo esperava — descarta este disparo obsoleto.
		return
	}

	state.Phase = PhaseChallenge
	state.UpdatedAt = time.Now()
	if err := m.snapshots.Save(ctx, state); err != nil {
		log.Printf("sala %s: erro ao salvar snapshot no disparo do desafio: %v", roomID, err)
		return
	}

	if err := m.bus.PublishChallengeStart(ctx, state); err != nil {
		log.Printf("sala %s: erro ao publicar disparo do desafio: %v", roomID, err)
	}
}

// finishChallenge encerra a rodada corrente, liberando a sala para um novo
// ciclo (novo start_challenge) ou para expirar via TTL do snapshot.
func (m *RoomManager) finishChallenge(ctx context.Context, state *RoomState) error {
	if state.Phase != PhaseChallenge {
		log.Printf("sala %s: finish_challenge ignorado, fase atual=%s", state.RoomID, state.Phase)
		return nil
	}
	state.Phase = PhaseFinished
	state.UpdatedAt = time.Now()
	if err := m.snapshots.Save(ctx, state); err != nil {
		return err
	}
	return m.bus.PublishChallengeFinished(ctx, state)
}

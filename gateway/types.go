package main

// InboundType enumera os eventos que o próprio Gateway gera e publica no
// canal room:<id>:in — contrato compartilhado com o Serviço de Sala
// (room-service). Mensagens enviadas pelo jogador (ex.: "start_challenge")
// são repassadas cruas, sem passar por este tipo.
type InboundType string

const (
	InboundJoin  InboundType = "join"
	InboundLeave InboundType = "leave"
)

// InboundEvent é a mensagem publicada pelo Gateway no canal room:<id>:in
// quando um jogador conecta ou desconecta.
type InboundEvent struct {
	Type   InboundType `json:"type"`
	Player string      `json:"player,omitempty"`
}

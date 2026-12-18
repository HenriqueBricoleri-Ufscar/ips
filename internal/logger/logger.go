// Package logger registra o ciclo de vida do IPS e as decisões em JSON Lines.
package logger

import (
	"io"
	"log/slog"

	"ips/internal/decoder"
	"ips/internal/engine"
)

func New(output io.Writer) *slog.Logger {
	return slog.New(slog.NewJSONHandler(output, nil))
}

// Packet registra um único evento por veredito aplicado, mesmo com várias regras.
func Packet(log *slog.Logger, id uint32, packet decoder.Packet, decision engine.Decision, decodeErr error) {
	event, verdict := "pacote", "ACCEPT"
	switch {
	case decision.Drop:
		event, verdict = "bloqueio", "DROP"
	case len(decision.MatchedIDs) > 0:
		event = "alerta"
	case decodeErr != nil:
		event = "erro_decodificacao"
		log = log.With("erro", decodeErr.Error())
	}

	ids := decision.MatchedIDs
	if ids == nil {
		ids = []string{}
	}
	log.Info("veredito aplicado",
		"evento", event, "pacote_id", id, "veredito", verdict, "regras", ids,
		"ip_origem", packet.SourceIP, "porta_origem", packet.SourcePort,
		"ip_destino", packet.DestinationIP, "porta_destino", packet.DestinationPort,
		"metodo", packet.Method, "uri", packet.URI)
}

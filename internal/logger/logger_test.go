package logger

import (
	"bytes"
	"encoding/json"
	"errors"
	"slices"
	"testing"
	"time"

	"ips/internal/decoder"
	"ips/internal/engine"
)

func TestPacket(t *testing.T) {
	packet := decoder.Packet{Method: "GET", URI: "/teste?x=\"\n", DestinationPort: 80}
	for _, tc := range []struct {
		event, verdict string
		decision       engine.Decision
		err            error
	}{
		{"pacote", "ACCEPT", engine.Decision{}, nil},
		{"alerta", "ACCEPT", engine.Decision{MatchedIDs: []string{"A"}}, nil},
		{"bloqueio", "DROP", engine.Decision{Drop: true, MatchedIDs: []string{"A", "B"}}, nil},
		{"erro_decodificacao", "ACCEPT", engine.Decision{}, errors.New("IPv4 truncado")},
	} {
		t.Run(tc.event, func(t *testing.T) {
			var output bytes.Buffer
			Packet(New(&output), 42, packet, tc.decision, tc.err)
			if bytes.Count(output.Bytes(), []byte("\n")) != 1 {
				t.Fatalf("esperava uma linha: %q", output.String())
			}
			var got struct {
				Time                        time.Time
				Evento, Veredito, URI, Erro string
				Regras                      []string
				ID                          uint32 `json:"pacote_id"`
			}
			if err := json.Unmarshal(output.Bytes(), &got); err != nil {
				t.Fatal(err)
			}
			if got.Time.IsZero() || got.ID != 42 || got.URI != packet.URI ||
				got.Evento != tc.event || got.Veredito != tc.verdict ||
				got.Regras == nil || !slices.Equal(got.Regras, tc.decision.MatchedIDs) ||
				(tc.err != nil && got.Erro != tc.err.Error()) {
				t.Fatalf("evento inesperado: %+v", got)
			}
		})
	}
}

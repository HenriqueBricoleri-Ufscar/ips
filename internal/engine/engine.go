package engine

import (
	"ips/internal/decoder"
	"ips/internal/rules"
)

type Engine []rules.Rule

type Decision struct {
	Drop       bool
	MatchedIDs []string
}

// Inspect mantém todas as correspondências na ordem do YAML.
// Uma regra de alerta nunca desfaz um bloqueio.
func (e Engine) Inspect(packet decoder.Packet) Decision {
	var decision Decision
	if packet.Method == "" || packet.URI == "" {
		return decision
	}

	uri := normalizeURI(packet.URI)
	for _, rule := range e {
		if rule.Protocol != "http" || rule.Port != packet.DestinationPort {
			continue
		}
		if !rule.Matches(uri) {
			continue
		}
		decision.MatchedIDs = append(decision.MatchedIDs, rule.ID)
		if rule.Action == "drop" {
			decision.Drop = true
		}
	}
	return decision
}

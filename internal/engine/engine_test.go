package engine

import (
	"slices"
	"testing"

	"ips/internal/decoder"
	"ips/internal/rules"
)

func TestInspect(t *testing.T) {
	signatures, err := rules.LoadFile("../../lab/rules.yaml")
	if err != nil {
		t.Fatal(err)
	}
	inspector := Engine(signatures)
	for _, tc := range []struct {
		name, method, uri string
		port              uint16
		drop              bool
		ids               []string
	}{
		{"sem HTTP", "", "", 80, false, nil},
		{"outra porta", "GET", "/?ips=drop", 8080, false, nil},
		{"sem correspondência", "GET", "/?ips=dropdown", 80, false, nil},
		{"alerta", "GET", "/?ips=alert", 80, false, []string{"LAB-ALERT"}},
		{"bloqueio codificado", "POST", "/?ips=%64rop", 80, true, []string{"LAB-ALERT", "LAB-DROP"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := inspector.Inspect(decoder.Packet{Method: tc.method, URI: tc.uri, DestinationPort: tc.port})
			if got.Drop != tc.drop || !slices.Equal(got.MatchedIDs, tc.ids) {
				t.Fatalf("decisão inesperada: %+v", got)
			}
		})
	}

	slices.Reverse(inspector)
	got := inspector.Inspect(decoder.Packet{Method: "GET", URI: "/?ips=drop", DestinationPort: 80})
	if !got.Drop || !slices.Equal(got.MatchedIDs, []string{"LAB-DROP", "LAB-ALERT"}) {
		t.Fatalf("alerta após bloqueio: %+v", got)
	}
}

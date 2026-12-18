package engine

import (
	"encoding/csv"
	"os"
	"slices"
	"testing"

	"ips/internal/decoder"
	"ips/internal/rules"
)

func TestPublicSignatures(t *testing.T) {
	signatures, err := rules.LoadFile("../../rules/signatures.yaml")
	if err != nil {
		t.Fatal(err)
	}
	inspector := Engine(signatures)
	file, err := os.Open("../../tests/testdata/signatures.csv")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	rows, err := csv.NewReader(file).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(signatures) < 10 || len(signatures) > 20 || len(rows) != len(signatures)+1 {
		t.Fatal("esperava entre 10 e 20 assinaturas e um par de casos por assinatura")
	}
	seen := make(map[string]bool)
	for _, row := range rows[1:] {
		id := row[0]
		if seen[id] {
			t.Fatalf("casos duplicados para %s", id)
		}
		seen[id] = true
		for i, uri := range row[1:] {
			var want []string
			if i == 0 {
				want = []string{id}
			}
			got := inspector.Inspect(decoder.Packet{Method: "GET", DestinationPort: 80, URI: uri})
			if got.Drop || !slices.Equal(got.MatchedIDs, want) {
				t.Errorf("%s %s: esperado ACCEPT com %v, obtido %+v", id, uri, want, got)
			}
		}
	}
}

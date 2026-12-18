package rules

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const validYAML = `regras:
  - id: IPS-LOCAL-001
    descricao: Detecta uma tentativa de teste
    protocolo: http
    porta: 80
    padrao: (?i)probe
    acao: alert
    origem:
      banco: regra educacional
      id_original: TEST-1
      licenca: MIT
      referencia: https://example.test/rules/1
`

func TestParseValidRules(t *testing.T) {
	rules, err := Parse([]byte(validYAML))
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	if len(rules) != 1 {
		t.Fatalf("esperava uma regra, recebi %d", len(rules))
	}
	if rules[0].ID != "IPS-LOCAL-001" || rules[0].Source.OriginalID != "TEST-1" {
		t.Fatalf("campos da regra incorretos: %+v", rules[0])
	}
	if !rules[0].Matches("GET /probe HTTP/1.1") || rules[0].Matches("GET /home HTTP/1.1") {
		t.Fatal("padrão compilado não correspondeu corretamente")
	}
}

func TestLoadFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "rules.yaml")
	if err := os.WriteFile(path, []byte(validYAML), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadFile(path); err != nil {
		t.Fatalf("LoadFile() error = %v", err)
	}
	if _, err := LoadFile(filepath.Join(t.TempDir(), "missing.yaml")); err == nil {
		t.Fatal("LoadFile() deveria retornar erro para arquivo ausente")
	}
}

func TestParseRejectsInvalidRules(t *testing.T) {
	tests := []struct {
		name string
		yaml string
	}{
		{name: "sem regras", yaml: "regras: []\n"},
		{name: "id ausente", yaml: strings.Replace(validYAML, "  - id: IPS-LOCAL-001\n", "  -\n", 1)},
		{name: "id local repetido", yaml: strings.Replace(validYAML, "  - id: IPS-LOCAL-001", "  - id: IPS-LOCAL-001\n    descricao: duplicada\n    protocolo: http\n    porta: 80\n    padrao: probe\n    acao: alert\n    origem:\n      banco: teste\n      id_original: TEST-2\n      licenca: MIT\n      referencia: https://example.test/2\n  - id: IPS-LOCAL-001", 1)},
		{name: "regex inválida", yaml: strings.Replace(validYAML, "(?i)probe", "(", 1)},
		{name: "protocolo incompatível", yaml: strings.Replace(validYAML, "protocolo: http", "protocolo: tcp", 1)},
		{name: "ação inválida", yaml: strings.Replace(validYAML, "acao: alert", "acao: accept", 1)},
		{name: "porta fora do intervalo", yaml: strings.Replace(validYAML, "porta: 80", "porta: 65536", 1)},
		{name: "origem incompleta", yaml: strings.Replace(validYAML, "      licenca: MIT\n", "", 1)},
		{name: "referência inválida", yaml: strings.Replace(validYAML, "https://example.test/rules/1", "example.test/rules/1", 1)},
		{name: "campo desconhecido", yaml: strings.Replace(validYAML, "    descricao:", "    desconhecido: valor\n    descricao:", 1)},
		{name: "chave YAML duplicada", yaml: strings.Replace(validYAML, "    descricao: Detecta uma tentativa de teste", "    id: outro-id\n    descricao: Detecta uma tentativa de teste", 1)},
		{name: "YAML malformado", yaml: "regras: [\n"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if _, err := Parse([]byte(test.yaml)); err == nil {
				t.Fatal("Parse() deveria rejeitar a configuração")
			}
		})
	}
}

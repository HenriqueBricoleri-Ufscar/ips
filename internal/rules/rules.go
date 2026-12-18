package rules

import (
	"fmt"
	"net/url"
	"os"
	"regexp"
	"strings"

	"go.yaml.in/yaml/v4"
)

// Rule descreve uma assinatura local compatível com o tráfego HTTP inspecionado.
type Rule struct {
	ID          string `yaml:"id"`
	Description string `yaml:"descricao"`
	Protocol    string `yaml:"protocolo"`
	Port        uint16 `yaml:"porta"`
	Pattern     string `yaml:"padrao"`
	Action      string `yaml:"acao"`
	Source      Source `yaml:"origem"`

	compiledPattern *regexp.Regexp
}

// Source identifica a assinatura original e seus termos de redistribuição.
type Source struct {
	Database   string `yaml:"banco"`
	OriginalID string `yaml:"id_original"`
	License    string `yaml:"licenca"`
	Reference  string `yaml:"referencia"`
}

type file struct {
	Rules []Rule `yaml:"regras"`
}

// LoadFile lê um arquivo YAML e retorna suas regras validadas.
func LoadFile(path string) ([]Rule, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("ler arquivo de regras %q: %w", path, err)
	}
	return Parse(data)
}

// decodifica e valida uma configuração YAML de regras.
func Parse(data []byte) ([]Rule, error) {
	var config file
	if err := yaml.Load(data, &config, yaml.WithKnownFields()); err != nil {
		return nil, fmt.Errorf("ler YAML de regras: %w", err)
	}
	if len(config.Rules) == 0 {
		return nil, fmt.Errorf("a configuração precisa conter ao menos uma regra")
	}

	seenIDs := make(map[string]bool, len(config.Rules))
	for i := range config.Rules {
		rule := &config.Rules[i]
		if err := validate(rule, seenIDs); err != nil {
			return nil, fmt.Errorf("regra %d: %w", i+1, err)
		}
	}
	return config.Rules, nil
}

// informa se o padrão compilado da regra corresponde ao texto.
func (r Rule) Matches(text string) bool {
	return r.compiledPattern != nil && r.compiledPattern.MatchString(text)
}

func validate(rule *Rule, seenIDs map[string]bool) error {
	rule.ID = strings.TrimSpace(rule.ID)
	rule.Description = strings.TrimSpace(rule.Description)
	rule.Protocol = strings.TrimSpace(rule.Protocol)
	rule.Pattern = strings.TrimSpace(rule.Pattern)
	rule.Action = strings.TrimSpace(rule.Action)
	rule.Source.Database = strings.TrimSpace(rule.Source.Database)
	rule.Source.OriginalID = strings.TrimSpace(rule.Source.OriginalID)
	rule.Source.License = strings.TrimSpace(rule.Source.License)
	rule.Source.Reference = strings.TrimSpace(rule.Source.Reference)

	if rule.ID == "" {
		return fmt.Errorf("campo id é obrigatório")
	}
	if seenIDs[rule.ID] {
		return fmt.Errorf("id local duplicado %q", rule.ID)
	}
	seenIDs[rule.ID] = true
	if rule.Description == "" {
		return fmt.Errorf("campo descricao é obrigatório")
	}
	if rule.Protocol != "http" {
		return fmt.Errorf("protocolo %q incompatível; esperado http", rule.Protocol)
	}
	if rule.Port == 0 {
		return fmt.Errorf("porta deve estar entre 1 e 65535")
	}
	if rule.Pattern == "" {
		return fmt.Errorf("campo padrao é obrigatório")
	}
	compiled, err := regexp.Compile(rule.Pattern)
	if err != nil {
		return fmt.Errorf("padrao inválido: %w", err)
	}
	rule.compiledPattern = compiled
	if rule.Action != "alert" && rule.Action != "drop" {
		return fmt.Errorf("acao %q inválida; use alert ou drop", rule.Action)
	}
	if rule.Source.Database == "" || rule.Source.OriginalID == "" || rule.Source.License == "" {
		return fmt.Errorf("origem deve informar banco, id_original e licenca")
	}
	reference, err := url.ParseRequestURI(rule.Source.Reference)
	if err != nil || (reference.Scheme != "http" && reference.Scheme != "https") || reference.Host == "" {
		return fmt.Errorf("referencia deve ser uma URL HTTP ou HTTPS válida")
	}
	return nil
}

// Command evaluate mede o tráfego entre os contêineres do laboratório.
package main

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/exec"
	"strings"
	"time"
)

type sample struct {
	Scenario string   `json:"cenario"`
	Case     string   `json:"caso"`
	Positive bool     `json:"positivo"`
	URI      string   `json:"uri"`
	Curl     int      `json:"curl"`
	HTTP     int      `json:"http"`
	Seconds  float64  `json:"segundos"`
	Event    string   `json:"evento"`
	Verdict  string   `json:"veredito"`
	Rules    []string `json:"regras"`
	PacketID uint32   `json:"pacote_id"`
}

func main() {
	log.SetFlags(0)
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	file, err := os.Open("tests/testdata/signatures.csv")
	if err != nil {
		return err
	}
	defer file.Close()
	rows, err := csv.NewReader(file).ReadAll()
	if err != nil {
		return err
	}
	if len(rows) < 2 || len(rows[0]) != 3 {
		return fmt.Errorf("CSV de assinaturas inválido")
	}

	var cases []sample
	for _, row := range rows[1:] {
		cases = append(cases, sample{Case: row[0], Positive: true, URI: row[1]}, sample{Case: row[0], URI: row[2]})
	}
	// Consultas legítimas independentes dos pares de regressão.
	for _, query := range []string{"from+home", "table+tennis", "2%3C3", "final...", "livros", "rede+local", "aula+10", "horarios"} {
		cases = append(cases, sample{Case: "cotidiano", URI: "/?q=" + query})
	}

	args, err := docker("", "ips", "sh", "-ec", `cat /proc/$(pgrep -x ips)/cmdline`)
	if err != nil {
		return err
	}
	if !bytes.Contains(args, []byte("-rules\x00rules/signatures.yaml\x00")) {
		return fmt.Errorf("inicie o IPS com IPS_RULES=rules/signatures.yaml")
	}
	offset, err := docker("", "ips", "sh", "-c", "wc -l < /tmp/ips.log")
	if err != nil {
		return err
	}
	var start int
	if _, err := fmt.Sscan(string(offset), &start); err != nil {
		return err
	}

	var samples []sample
	for block, scenario := range []string{"sem", "com", "com", "sem"} {
		fmt.Println("Bloco", block+1, scenario, "inspeção")
		batch, err := measure(cases, scenario, block)
		if err != nil {
			return err
		}
		samples = append(samples, batch...)
	}
	events, err := docker("", "ips", "tail", "-n", fmt.Sprintf("+%d", start+1), "/tmp/ips.log")
	if err != nil {
		return err
	}
	if err := correlate(samples, events); err != nil {
		return err
	}
	report, err := summarize(samples)
	if err != nil {
		return err
	}

	dir := "results/" + time.Now().UTC().Format("20060102T150405Z")
	if err := os.MkdirAll("results", 0755); err != nil {
		return err
	}
	if err := os.Mkdir(dir, 0755); err != nil {
		return err
	}
	var raw bytes.Buffer
	enc := json.NewEncoder(&raw)
	for _, s := range samples {
		if err := enc.Encode(s); err != nil {
			return err
		}
	}
	if err := os.WriteFile(dir+"/amostras.jsonl", raw.Bytes(), 0644); err != nil {
		return err
	}
	data, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		return err
	}
	fmt.Println(dir, string(data))
	return os.WriteFile(dir+"/resumo.json", append(data, '\n'), 0644)
}

func docker(input string, args ...string) ([]byte, error) {
	cmd := exec.Command("docker", append([]string{"compose", "-f", "lab/docker-compose.yml", "exec", "-T"}, args...)...)
	cmd.Stdin = strings.NewReader(input)
	cmd.Stderr = os.Stderr
	return cmd.Output()
}

func measure(cases []sample, scenario string, block int) ([]sample, error) {
	script := "disable-nfqueue"
	if scenario == "com" {
		script = "enable-nfqueue"
	}
	if out, err := exec.Command("./lab/scripts/" + script + ".sh").CombinedOutput(); err != nil {
		return nil, fmt.Errorf("%s: %w: %s", script, err, out)
	}
	tables, err := docker("", "ips", "nft", "list", "tables")
	if err != nil {
		return nil, err
	}
	if strings.Contains(string(tables), "table ip ips\n") != (scenario == "com") {
		return nil, fmt.Errorf("estado inesperado da tabela nftables")
	}

	var batch []sample
	var input strings.Builder
	for repeat := 0; repeat < 5; repeat++ {
		for _, s := range cases {
			s.Scenario = scenario
			s.URI += fmt.Sprintf("&n=%d-%d", block, len(batch))
			batch = append(batch, s)
			fmt.Fprintln(&input, s.URI)
		}
	}
	// Uma conexão por requisição. O relógio é o do curl dentro do cliente.
	output, err := docker(input.String(), "client", "sh", "-ec", `
        curl -fsS --max-time 3 -o /dev/null http://172.30.20.10/
        while IFS= read -r uri; do
            curl -gsS --max-time 3 -o /dev/null -w '%{http_code} %{time_total} %{exitcode}\n' "http://172.30.20.10$uri" || [ "$?" = 28 ]
        done`)
	if err != nil {
		return nil, err
	}
	reader := bytes.NewReader(output)
	for i := range batch {
		if _, err := fmt.Fscan(reader, &batch[i].HTTP, &batch[i].Seconds, &batch[i].Curl); err != nil {
			return nil, err
		}
	}
	return batch, nil
}

func correlate(samples []sample, events []byte) error {
	byURI := make(map[string]*sample)
	for i := range samples {
		byURI[samples[i].URI] = &samples[i]
	}
	for _, line := range bytes.Split(bytes.TrimSpace(events), []byte("\n")) {
		var event sample
		if err := json.Unmarshal(line, &event); err != nil {
			return err
		}
		s := byURI[event.URI]
		if s == nil {
			continue
		}
		if s.Scenario == "sem" {
			return fmt.Errorf("inspeção inesperada em %s", s.URI)
		}
		if s.Event != "" {
			if s.Event != event.Event || s.Verdict != event.Verdict {
				return fmt.Errorf("decisões conflitantes em %s", s.URI)
			}
			continue // Retransmissão da mesma requisição.
		}
		s.Event, s.Verdict, s.Rules, s.PacketID = event.Event, event.Verdict, event.Rules, event.PacketID
	}
	return nil
}

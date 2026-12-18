package main

import "testing"

func TestSummary(t *testing.T) {
	samples := []sample{
		{Scenario: "sem", HTTP: 200, Seconds: 0.001},
		{Scenario: "com", Positive: true, Event: "bloqueio", Verdict: "DROP", Curl: 28},
		{Scenario: "com", Positive: true, Event: "pacote", Verdict: "ACCEPT", HTTP: 200},
		{Scenario: "com", Event: "alerta", Verdict: "ACCEPT", HTTP: 200, Seconds: 0.002},
		{Scenario: "com", Event: "pacote", Verdict: "ACCEPT", HTTP: 200, Seconds: 0.004},
	}
	got, err := summarize(samples)
	if err != nil {
		t.Fatal(err)
	}
	if got.Detection != 50 || got.FalsePositive != 50 || got.Alerts != 1 || got.Blocks != 1 ||
		got.InspectedCount != 2 || got.Delta.Mean != 2 || got.Inspected.Median != 3 || got.Inspected.P95 != 4 {
		t.Fatalf("resumo inesperado: %+v", got)
	}
	samples[1].Event = ""
	if _, err := summarize(samples); err == nil {
		t.Fatal("timeout sem evento não comprova bloqueio")
	}
}

func TestRetransmission(t *testing.T) {
	samples := []sample{{Scenario: "com", URI: "/a"}}
	events := []byte(`{"uri":"/a","evento":"bloqueio","veredito":"DROP","pacote_id":1}
{"uri":"/a","evento":"bloqueio","veredito":"DROP","pacote_id":2}`)
	if err := correlate(samples, events); err != nil {
		t.Fatal(err)
	}
	if samples[0].PacketID != 1 {
		t.Fatal("esperava o primeiro veredito")
	}
}

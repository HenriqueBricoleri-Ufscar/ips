package main

import (
	"fmt"
	"math"
	"slices"
)

type latency struct {
	Mean   float64 `json:"media_ms"`
	Median float64 `json:"mediana_ms"`
	P95    float64 `json:"p95_ms"`
}

type report struct {
	VP, FN, FP, VN int
	Alerts         int     `json:"alertas"`
	Blocks         int     `json:"bloqueios"`
	Detection      float64 `json:"deteccao_pct"`
	FalsePositive  float64 `json:"falsos_positivos_pct"`
	BaselineCount  int     `json:"legitimas_sem_ips"`
	InspectedCount int     `json:"legitimas_com_ips"`
	Baseline       latency `json:"sem_ips"`
	Inspected      latency `json:"com_ips"`
	Delta          latency `json:"acrescimo"`
}

func summarize(samples []sample) (report, error) {
	var r report
	var baseline, inspected []float64
	for _, s := range samples {
		if s.Scenario == "sem" {
			if s.HTTP != 200 || s.Curl != 0 {
				return r, fmt.Errorf("falha sem inspeção em %s", s.URI)
			}
			if !s.Positive {
				baseline = append(baseline, s.Seconds*1000)
			}
			continue
		}

		switch {
		case s.Event == "bloqueio" && s.Verdict == "DROP" && s.HTTP == 0 && s.Curl == 28:
			r.Blocks++
		case s.Event == "alerta" && s.Verdict == "ACCEPT" && s.HTTP == 200 && s.Curl == 0:
			r.Alerts++
		case s.Event == "pacote" && s.Verdict == "ACCEPT" && s.HTTP == 200 && s.Curl == 0:
			// Requisição sem correspondência.
		default:
			return r, fmt.Errorf("resultado incompleto ou inconsistente em %s: HTTP %d, %s, %s", s.URI, s.HTTP, s.Event, s.Verdict)
		}
		detected := s.Event != "pacote"
		switch {
		case s.Positive && detected:
			r.VP++
		case s.Positive:
			r.FN++
		case detected:
			r.FP++
		default:
			r.VN++
		}
		if !s.Positive && s.HTTP == 200 {
			inspected = append(inspected, s.Seconds*1000)
		}
	}
	if r.VP+r.FN == 0 || len(baseline) == 0 || len(inspected) == 0 {
		return r, fmt.Errorf("amostras insuficientes para calcular as métricas")
	}
	r.Detection = 100 * float64(r.VP) / float64(r.VP+r.FN)
	r.FalsePositive = 100 * float64(r.FP) / float64(r.FP+r.VN)
	r.BaselineCount, r.InspectedCount = len(baseline), len(inspected)
	r.Baseline, r.Inspected = stats(baseline), stats(inspected)
	r.Delta = latency{
		Mean:   r.Inspected.Mean - r.Baseline.Mean,
		Median: r.Inspected.Median - r.Baseline.Median,
		P95:    r.Inspected.P95 - r.Baseline.P95,
	}
	return r, nil
}

func stats(values []float64) latency {
	slices.Sort(values)
	n := len(values)
	var sum float64
	for _, v := range values {
		sum += v
	}
	return latency{
		Mean:   sum / float64(n),
		Median: (values[(n-1)/2] + values[n/2]) / 2,
		P95:    values[int(math.Ceil(0.95*float64(n)))-1],
	}
}

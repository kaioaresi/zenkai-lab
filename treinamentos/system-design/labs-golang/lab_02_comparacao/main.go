package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sort"
	"time"
)

func main() {
	fmt.Println("\n============================================================")
	fmt.Println("  BATALHA: STRONG vs EVENTUAL CONSISTENCY (Go)")
	fmt.Println("============================================================")

	testarVersaoConsistency("STRONG CONSISTENCY (espera quorum)", "http://localhost:8001", 200, 50)
	testarVersaoConsistency("EVENTUAL CONSISTENCY (replica assincrona)", "http://localhost:8002", 200, 50)

	fmt.Println("\n============================================================")
	fmt.Println("  RESUMO: O QUE VOCE DEVERIA TER OBSERVADO")
	fmt.Println("============================================================")
	fmt.Println(`
  STRONG CONSISTENCY:
    - Latencia de escrita maior
    - Throughput menor
    - Read-after-write correto

  EVENTUAL CONSISTENCY:
    - Latencia de escrita menor
    - Throughput maior
    - Read-after-write pode ficar stale
`)
}

func testarVersaoConsistency(nome, baseURL string, escritas, raw int) {
	client := &http.Client{Timeout: 10 * time.Second}
	fmt.Printf("\n============================================================\n")
	fmt.Printf("  TESTANDO: %s\n", nome)
	fmt.Printf("============================================================\n")

	var writeLats []float64
	erros := 0
	start := time.Now()
	for i := 0; i < escritas; i++ {
		key := fmt.Sprintf("user_%d", i%20)
		value := fmt.Sprintf("saldo_%d", 1000+i)
		t0 := time.Now()
		req, _ := http.NewRequest(http.MethodPost, baseURL+"/set/"+key+"/"+value, nil)
		resp, err := client.Do(req)
		lat := time.Since(t0).Seconds() * 1000
		writeLats = append(writeLats, lat)
		if err != nil || resp.StatusCode != http.StatusOK {
			erros++
		}
		if resp != nil {
			resp.Body.Close()
		}
	}
	duracao := time.Since(start)
	sort.Float64s(writeLats)

	fmt.Printf("\n  [1/2] Teste de escrita (%d operacoes)...\n", escritas)
	fmt.Printf("    Duracao:         %.2fs\n", duracao.Seconds())
	fmt.Printf("    Throughput:      %.1f writes/s\n", float64(escritas)/duracao.Seconds())
	fmt.Printf("    Latencia media:  %.1fms\n", mediaFloat(writeLats))
	fmt.Printf("    Latencia p50:    %.1fms\n", writeLats[len(writeLats)/2])
	fmt.Printf("    Latencia p99:    %.1fms\n", writeLats[int(float64(len(writeLats)-1)*0.99)])
	fmt.Printf("    Erros:           %d\n", erros)

	corretos := 0
	stale := 0
	fmt.Printf("\n  [2/2] Teste read-after-write (%d operacoes)...\n", raw)
	for i := 0; i < raw; i++ {
		key := fmt.Sprintf("raw_test_%d", i)
		value := fmt.Sprintf("novo_%d", 1000+i)
		req, _ := http.NewRequest(http.MethodPost, baseURL+"/set/"+key+"/"+value, nil)
		resp, err := client.Do(req)
		if err == nil && resp != nil {
			resp.Body.Close()
		}
		getResp, err := client.Get(baseURL + "/get/" + key)
		if err != nil || getResp == nil {
			continue
		}
		var body map[string]any
		_ = json.NewDecoder(getResp.Body).Decode(&body)
		getResp.Body.Close()
		if v, ok := body["value"].(string); ok && v == value {
			corretos++
		} else {
			stale++
		}
	}
	total := corretos + stale
	fmt.Printf("    Leituras corretas: %d/%d\n", corretos, total)
	fmt.Printf("    Leituras stale:    %d/%d\n", stale, total)
	if total > 0 {
		fmt.Printf("    Taxa de stale:     %.1f%%\n", float64(stale)/float64(total)*100)
	}

	metricsResp, err := client.Get(baseURL + "/metricas")
	if err == nil && metricsResp != nil {
		var body map[string]any
		_ = json.NewDecoder(metricsResp.Body).Decode(&body)
		metricsResp.Body.Close()
		fmt.Printf("\n    --- Metricas do servidor ---\n")
		for k, v := range body {
			fmt.Printf("    %s: %v\n", k, v)
		}
	}
}

func mediaFloat(vals []float64) float64 {
	var soma float64
	for _, v := range vals {
		soma += v
	}
	if len(vals) == 0 {
		return 0
	}
	return soma / float64(len(vals))
}

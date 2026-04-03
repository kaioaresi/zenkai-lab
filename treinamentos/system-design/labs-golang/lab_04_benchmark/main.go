package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"sort"
	"strconv"
	"sync"
	"time"
)

type benchResult struct {
	success  bool
	latency  time.Duration
	instance string
}

func main() {
	requests := 100
	concurrency := 20
	baseURL := "http://localhost:8080"

	if len(os.Args) > 1 {
		if v, err := strconv.Atoi(os.Args[1]); err == nil {
			requests = v
		}
	}
	if len(os.Args) > 2 {
		if v, err := strconv.Atoi(os.Args[2]); err == nil {
			concurrency = v
		}
	}
	if len(os.Args) > 3 {
		baseURL = os.Args[3]
	}

	fmt.Println("\n============================================================")
	fmt.Println("  TESTE DE ESCALABILIDADE HORIZONTAL (Go)")
	fmt.Println("============================================================")

	benchmark(baseURL, requests, concurrency)
}

func benchmark(baseURL string, requests, concurrency int) {
	client := &http.Client{Timeout: 30 * time.Second}
	semaforo := make(chan struct{}, concurrency)
	results := make(chan benchResult, requests)
	var wg sync.WaitGroup
	start := time.Now()

	for i := 0; i < requests; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			semaforo <- struct{}{}
			defer func() { <-semaforo }()

			t0 := time.Now()
			resp, err := client.Post(fmt.Sprintf("%s/processar/dado-%d", baseURL, id), "application/json", nil)
			lat := time.Since(t0)
			if err != nil {
				results <- benchResult{success: false, latency: lat}
				return
			}
			defer resp.Body.Close()

			bodyBytes, _ := io.ReadAll(resp.Body)
			var body map[string]any
			_ = json.Unmarshal(bodyBytes, &body)
			instance, _ := body["instance"].(string)
			results <- benchResult{success: resp.StatusCode == http.StatusOK, latency: lat, instance: instance}
		}(i)
	}

	wg.Wait()
	close(results)

	duracao := time.Since(start)
	success := 0
	fail := 0
	instancias := map[string]int{}
	var lats []float64
	for result := range results {
		if result.success {
			success++
		} else {
			fail++
		}
		lats = append(lats, result.latency.Seconds()*1000)
		if result.instance != "" {
			instancias[result.instance]++
		}
	}
	sort.Float64s(lats)

	total := success + fail
	fmt.Printf("\n============================================================\n")
	fmt.Printf("  BENCHMARK: %s\n", baseURL)
	fmt.Printf("============================================================\n")
	fmt.Printf("  Requests totais:   %d\n", total)
	fmt.Printf("  Concorrencia:      %d\n", concurrency)
	fmt.Printf("  Sucesso:           %d\n", success)
	fmt.Printf("  Falha:             %d\n", fail)
	fmt.Printf("  Duracao total:     %.2fs\n", duracao.Seconds())
	fmt.Printf("  Throughput:        %.1f req/s\n", float64(total)/duracao.Seconds())
	if len(lats) > 0 {
		fmt.Printf("  Latencia media:    %.0fms\n", mediaFloat(lats))
		fmt.Printf("  Latencia p50:      %.0fms\n", lats[len(lats)/2])
		fmt.Printf("  Latencia p95:      %.0fms\n", lats[int(float64(len(lats)-1)*0.95)])
		fmt.Printf("  Latencia p99:      %.0fms\n", lats[int(float64(len(lats)-1)*0.99)])
	}

	if len(instancias) > 0 {
		fmt.Printf("\n  Distribuicao por instancia:\n")
		max := 0
		for _, count := range instancias {
			if count > max {
				max = count
			}
		}
		for name, count := range instancias {
			barra := ""
			if max > 0 {
				for i := 0; i < count*30/max; i++ {
					barra += "#"
				}
			}
			fmt.Printf("    %-12s: %4d requests  %s\n", name, count, barra)
		}
	}
	fmt.Printf("============================================================\n")
}

func mediaFloat(vals []float64) float64 {
	if len(vals) == 0 {
		return 0
	}
	var soma float64
	for _, v := range vals {
		soma += v
	}
	return soma / float64(len(vals))
}

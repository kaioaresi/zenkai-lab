package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sort"
	"sync"
	"time"
)

type metricas struct {
	success   int
	fail      int
	latencias []time.Duration
}

func main() {
	fmt.Println("\n==================================================")
	fmt.Println("  BATALHA: SINCRONO vs ASSINCRONO (Go)")
	fmt.Println("==================================================")

	testarVersao("SINCRONO (1 pizzaiolo bloqueante)", "http://localhost:8001", 100)
	testarVersao("ASSINCRONO (fila + 3 workers)", "http://localhost:8002", 100)
}

func testarVersao(nome, baseURL string, pedidos int) {
	pizzas := []string{"Margherita", "Calabresa", "Quatro%20Queijos"}
	client := &http.Client{Timeout: 15 * time.Second}
	results := make(chan time.Duration, pedidos)
	failures := make(chan struct{}, pedidos)
	start := time.Now()
	var wg sync.WaitGroup

	for i := 0; i < pedidos; i++ {
		wg.Add(1)
		pizza := pizzas[i%len(pizzas)]
		go func(p string) {
			defer wg.Done()
			t0 := time.Now()
			resp, err := client.Post(baseURL+"/pedido/"+p, "application/json", nil)
			lat := time.Since(t0)
			if err != nil {
				failures <- struct{}{}
				results <- lat
				return
			}
			io.Copy(io.Discard, resp.Body)
			resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				results <- lat
				return
			}
			failures <- struct{}{}
			results <- lat
		}(pizza)
	}

	wg.Wait()
	close(results)
	close(failures)

	var lats []time.Duration
	fail := 0
	for range failures {
		fail++
	}
	for lat := range results {
		lats = append(lats, lat)
	}
	sort.Slice(lats, func(i, j int) bool { return lats[i] < lats[j] })

	success := pedidos - fail
	duracao := time.Since(start)
	fmt.Printf("\n==================================================\n")
	fmt.Printf("  %s\n", nome)
	fmt.Printf("==================================================\n")
	fmt.Printf("  Pedidos:      %d\n", pedidos)
	fmt.Printf("  Sucesso:      %d\n", success)
	fmt.Printf("  Falha:        %d\n", fail)
	fmt.Printf("  Duracao:      %.2fs\n", duracao.Seconds())
	fmt.Printf("  Throughput:   %.1f req/s\n", float64(pedidos)/duracao.Seconds())
	if len(lats) > 0 {
		fmt.Printf("  Latencia p50: %.0fms\n", lats[len(lats)/2].Seconds()*1000)
		fmt.Printf("  Latencia p99: %.0fms\n", lats[int(float64(len(lats))*0.99)].Seconds()*1000)
	}
	fmt.Printf("==================================================\n")
}

func _unused(v any) {
	_, _ = json.Marshal(v)
}

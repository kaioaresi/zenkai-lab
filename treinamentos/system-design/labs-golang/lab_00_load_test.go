package main

import (
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"os"
	"strconv"
	"sync"
	"time"
)

type resultado struct {
	success bool
	latency time.Duration
}

func main() {
	rand.Seed(time.Now().UnixNano())

	clientes := 10
	pedidos := 5
	if len(os.Args) > 1 {
		if v, err := strconv.Atoi(os.Args[1]); err == nil {
			clientes = v
		}
	}
	if len(os.Args) > 2 {
		if v, err := strconv.Atoi(os.Args[2]); err == nil {
			pedidos = v
		}
	}

	total := clientes * pedidos
	pizzas := []string{"Margherita", "Calabresa", "Quatro%20Queijos", "Portuguesa"}

	fmt.Printf("\n============================================================\n")
	fmt.Printf("  LOAD TEST: Pizzaria Monolito (Go)\n")
	fmt.Printf("  %d clientes x %d pedidos cada\n", clientes, pedidos)
	fmt.Printf("  Total: %d pedidos simultaneos\n", total)
	fmt.Printf("============================================================\n\n")

	start := time.Now()
	results := make(chan resultado, total)
	var wg sync.WaitGroup
	client := &http.Client{Timeout: 10 * time.Second}

	for i := 0; i < total; i++ {
		wg.Add(1)
		pizza := pizzas[i%len(pizzas)]
		go func(p string) {
			defer wg.Done()
			t0 := time.Now()
			resp, err := client.Post("http://localhost:8000/pedido/"+p, "application/json", nil)
			lat := time.Since(t0)
			if err != nil {
				results <- resultado{success: false, latency: lat}
				return
			}
			io.Copy(io.Discard, resp.Body)
			resp.Body.Close()
			results <- resultado{success: resp.StatusCode == http.StatusOK, latency: lat}
		}(pizza)
	}

	wg.Wait()
	close(results)
	duracaoTotal := time.Since(start)

	success := 0
	fail := 0
	var soma, min, max time.Duration
	min = 1<<63 - 1

	for r := range results {
		if r.success {
			success++
		} else {
			fail++
		}
		soma += r.latency
		if r.latency < min {
			min = r.latency
		}
		if r.latency > max {
			max = r.latency
		}
	}

	fmt.Printf("============================================================\n")
	fmt.Printf("  RESULTADO DO LOAD TEST\n")
	fmt.Printf("============================================================\n")
	fmt.Printf("  Total de requests:     %d\n", total)
	fmt.Printf("  Sucesso:               %d\n", success)
	fmt.Printf("  Falha:                 %d\n", fail)
	fmt.Printf("  Taxa de erro:          %.1f%%\n", float64(fail)/float64(total)*100)
	fmt.Printf("  Duracao total:         %.2fs\n", duracaoTotal.Seconds())
	fmt.Printf("  Throughput:            %.1f req/s\n", float64(total)/duracaoTotal.Seconds())
	fmt.Printf("  Latencia media:        %.0fms\n", soma.Seconds()/float64(total)*1000)
	fmt.Printf("  Latencia minima:       %.0fms\n", min.Seconds()*1000)
	fmt.Printf("  Latencia maxima:       %.0fms\n", max.Seconds()*1000)
	fmt.Printf("============================================================\n")
}

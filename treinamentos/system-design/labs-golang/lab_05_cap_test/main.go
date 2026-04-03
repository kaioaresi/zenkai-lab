package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

var baseURLs = map[int]string{
	1: "http://localhost:8001",
	2: "http://localhost:8002",
	3: "http://localhost:8003",
}

func main() {
	fmt.Println("\n============================================================")
	fmt.Println("  LAB 5: TEOREMA CAP NA PRATICA (Go)")
	fmt.Println("  Certifique-se que o cluster esta rodando:")
	fmt.Println("  go run lab_05_cap_theorem.go CP")
	fmt.Println("============================================================")

	testScenario1HealthyCluster()
	time.Sleep(time.Second)
	testScenario2CPMode()
	time.Sleep(time.Second)
	testScenario3APMode()
	time.Sleep(time.Second)
	testScenario4LatencyPercentiles()

	printSeparatorCAP("RESUMO FINAL")
	fmt.Println(`
    O que voce viu:

    1. Cluster saudavel: C + A + P funciona junto
    2. Modo CP + particao: rejeita escritas para manter consistencia
    3. Modo AP + particao: aceita escritas mas fica inconsistente
    4. Latencia muda dependendo do modo e do estado da rede
`)
}

func testScenario1HealthyCluster() {
	printSeparatorCAP("CENARIO 1: Cluster Saudavel (sem particao)")

	fmt.Println("\n[1] Escrevendo 'usuario:1' = 'Alice' no No 1...")
	result := writeCAP(1, "usuario:1", "Alice")
	printJSON(result)

	fmt.Println("\n[2] Lendo 'usuario:1' de TODOS os nos...")
	for _, nodeID := range []int{1, 2, 3} {
		result = readCAP(nodeID, "usuario:1")
		fmt.Printf("    No %d: %v (versao %v)\n", nodeID, result["value"], result["version"])
	}

	fmt.Println("\n    RESULTADO: Todos os nos tem o mesmo dado. C + A + P!")
}

func testScenario2CPMode() {
	printSeparatorCAP("CENARIO 2: Modo CP - Particao de Rede")
	for _, nodeID := range []int{1, 2, 3} {
		changeModeCAP(nodeID, "CP")
	}

	fmt.Println("\n[1] Criando particao: No 1 ISOLADO dos nos 2 e 3")
	postEmpty(baseURLs[1] + "/partition/block/2")
	postEmpty(baseURLs[1] + "/partition/block/3")

	fmt.Println("\n[2] Tentando escrever 'usuario:2' = 'Bob' no No 1 (isolado)...")
	result := writeCAP(1, "usuario:2", "Bob")
	printJSON(result)

	fmt.Println("\n[3] Escrevendo no No 2 (conectado ao No 3)...")
	result = writeCAP(2, "usuario:2", "Bob_via_no2")
	printJSON(result)

	fmt.Println("\n[4] Restaurando rede...")
	for _, nodeID := range []int{1, 2, 3} {
		postEmpty(baseURLs[nodeID] + "/partition/unblock-all")
	}
}

func testScenario3APMode() {
	printSeparatorCAP("CENARIO 3: Modo AP - Particao de Rede")
	for _, nodeID := range []int{1, 2, 3} {
		changeModeCAP(nodeID, "AP")
	}

	fmt.Println("\n[1] Criando particao: No 1 ISOLADO dos nos 2 e 3")
	postEmpty(baseURLs[1] + "/partition/block/2")
	postEmpty(baseURLs[1] + "/partition/block/3")

	fmt.Println("\n[2] Escrevendo 'config:tema' = 'escuro' no No 1 (isolado)...")
	result := writeCAP(1, "config:tema", "escuro")
	printJSON(result)

	fmt.Println("\n[3] Escrevendo 'config:tema' = 'claro' no No 2...")
	result = writeCAP(2, "config:tema", "claro")
	printJSON(result)

	fmt.Println("\n[4] Lendo 'config:tema' de todos os nos...")
	for _, nodeID := range []int{1, 2, 3} {
		result = readCAP(nodeID, "config:tema")
		fmt.Printf("    No %d: valor=%v versao=%v\n", nodeID, result["value"], result["version"])
	}

	fmt.Println("\n    MODO AP: INCONSISTENCIA! No 1 tem 'escuro', Nos 2 e 3 tem 'claro'.")
	fmt.Println("    O sistema esta DISPONIVEL, mas os dados estao DIVERGENTES.")

	fmt.Println("\n[5] Restaurando rede...")
	for _, nodeID := range []int{1, 2, 3} {
		postEmpty(baseURLs[nodeID] + "/partition/unblock-all")
	}
}

func testScenario4LatencyPercentiles() {
	printSeparatorCAP("CENARIO 4: Percentis de Latencia")
	for _, nodeID := range []int{1, 2, 3} {
		changeModeCAP(nodeID, "AP")
		postEmpty(baseURLs[nodeID] + "/partition/unblock-all")
	}

	numWrites := 100
	fmt.Printf("\n[1] Fazendo %d escritas no cluster saudavel...\n", numWrites)
	for i := 0; i < numWrites; i++ {
		nodeID := (i % 3) + 1
		writeCAP(nodeID, fmt.Sprintf("bench:key%d", i), fmt.Sprintf("value_%d", i))
	}

	fmt.Println("\n[2] Percentis de latencia por no:")
	for _, nodeID := range []int{1, 2, 3} {
		metrics := getJSON(baseURLs[nodeID] + "/metrics")
		percs, _ := metrics["latency_percentiles_ms"].(map[string]any)
		fmt.Printf("\n    No %d:\n", nodeID)
		for _, key := range []string{"p50", "p90", "p95", "p99", "min", "max"} {
			fmt.Printf("      %s: %v ms\n", key, percs[key])
		}
	}

	fmt.Printf("\n[3] Criando particao e repetindo o teste...\n")
	postEmpty(baseURLs[1] + "/partition/block/2")
	postEmpty(baseURLs[1] + "/partition/block/3")
	for i := 0; i < numWrites; i++ {
		writeCAP(1, fmt.Sprintf("bench:part%d", i), fmt.Sprintf("value_partitioned_%d", i))
	}
	metrics := getJSON(baseURLs[1] + "/metrics")
	percs, _ := metrics["latency_percentiles_ms"].(map[string]any)
	fmt.Printf("\n    No 1 (ISOLADO) apos mais %d escritas:\n", numWrites)
	for _, key := range []string{"p50", "p90", "p95", "p99"} {
		fmt.Printf("      %s: %v ms\n", key, percs[key])
	}

	for _, nodeID := range []int{1, 2, 3} {
		postEmpty(baseURLs[nodeID] + "/partition/unblock-all")
	}
}

func writeCAP(node int, key, value string) map[string]any {
	body, _ := json.Marshal(map[string]string{"value": value})
	resp, err := http.Post(baseURLs[node]+"/kv/"+key, "application/json", bytes.NewReader(body))
	if err != nil {
		return map[string]any{"status": "error", "detail": err.Error()}
	}
	defer resp.Body.Close()
	var out map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&out)
	return out
}

func readCAP(node int, key string) map[string]any {
	return getJSON(baseURLs[node] + "/kv/" + key)
}

func changeModeCAP(node int, mode string) {
	postEmpty(baseURLs[node] + "/mode/" + mode)
}

func getJSON(url string) map[string]any {
	resp, err := http.Get(url)
	if err != nil {
		return map[string]any{"status": "error", "detail": err.Error()}
	}
	defer resp.Body.Close()
	var out map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&out)
	return out
}

func postEmpty(url string) {
	resp, err := http.Post(url, "application/json", bytes.NewReader(nil))
	if err == nil && resp != nil {
		io.Copy(io.Discard, resp.Body)
		resp.Body.Close()
	}
}

func printSeparatorCAP(title string) {
	fmt.Printf("\n============================================================\n")
	fmt.Printf("  %s\n", title)
	fmt.Printf("============================================================\n")
}

func printJSON(v any) {
	body, _ := json.MarshalIndent(v, "    ", "  ")
	fmt.Printf("    %s\n", string(body))
}

package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"strings"
	"sync"
	"time"
)

type asyncPedido struct {
	ID    string
	Pizza string
}

var (
	queue       = make(chan asyncPedido, 1024)
	statusMu    sync.RWMutex
	pedidoState = map[string]string{}
)

func main() {
	rand.Seed(time.Now().UnixNano())
	for i := 0; i < 3; i++ {
		go worker(i + 1)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/pedido/", fazerPedidoAsync)
	mux.HandleFunc("/status/", consultarStatus)
	mux.HandleFunc("/fila", verFila)

	log.Println("Lab 1B assincrono em :8002")
	log.Fatal(http.ListenAndServe(":8002", mux))
}

func worker(id int) {
	for pedido := range queue {
		fmt.Printf("[WORKER-%d] Preparando: %s (ID: %s)\n", id, pedido.Pizza, pedido.ID)
		setStatus(pedido.ID, "preparando")
		tempo := time.Duration(1000+rand.Intn(2000)) * time.Millisecond
		time.Sleep(tempo)
		setStatus(pedido.ID, "pronta")
		fmt.Printf("[WORKER-%d] Pronta: %s (ID: %s) em %.1fs\n", id, pedido.Pizza, pedido.ID, tempo.Seconds())
	}
}

func fazerPedidoAsync(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSONAsync(w, http.StatusMethodNotAllowed, map[string]string{"error": "metodo nao permitido"})
		return
	}

	pizza := strings.TrimPrefix(r.URL.Path, "/pedido/")
	pedidoID := fmt.Sprintf("%d", time.Now().UnixNano())
	queue <- asyncPedido{ID: pedidoID, Pizza: pizza}
	setStatus(pedidoID, "na_fila")

	writeJSONAsync(w, http.StatusOK, map[string]string{
		"modo":      "assincrono",
		"pedido_id": pedidoID,
		"pizza":     pizza,
		"status":    "na_fila",
		"mensagem":  "Acompanhe em /status/{pedido_id}",
	})
}

func consultarStatus(w http.ResponseWriter, r *http.Request) {
	pedidoID := strings.TrimPrefix(r.URL.Path, "/status/")
	statusMu.RLock()
	status := pedidoState[pedidoID]
	statusMu.RUnlock()
	if status == "" {
		status = "nao_encontrado"
	}
	writeJSONAsync(w, http.StatusOK, map[string]string{"pedido_id": pedidoID, "status": status})
}

func verFila(w http.ResponseWriter, r *http.Request) {
	statusMu.RLock()
	total := len(pedidoState)
	statusMu.RUnlock()
	writeJSONAsync(w, http.StatusOK, map[string]int{
		"pedidos_na_fila":   len(queue),
		"total_processados": total,
	})
}

func setStatus(pedidoID, status string) {
	statusMu.Lock()
	defer statusMu.Unlock()
	pedidoState[pedidoID] = status
}

func writeJSONAsync(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"strings"
	"time"
)

var syncPizzaiolo = make(chan struct{}, 1)

func main() {
	rand.Seed(time.Now().UnixNano())
	syncPizzaiolo <- struct{}{}

	mux := http.NewServeMux()
	mux.HandleFunc("/pedido/", fazerPedidoSync)

	log.Println("Lab 1A sincron o em :8001")
	log.Fatal(http.ListenAndServe(":8001", mux))
}

func fazerPedidoSync(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSONSync(w, http.StatusMethodNotAllowed, map[string]string{"error": "metodo nao permitido"})
		return
	}

	pizza := strings.TrimPrefix(r.URL.Path, "/pedido/")
	<-syncPizzaiolo
	defer func() { syncPizzaiolo <- struct{}{} }()

	fmt.Printf("[SYNC] Pedido recebido: %s\n", pizza)
	tempo := time.Duration(1000+rand.Intn(2000)) * time.Millisecond
	time.Sleep(tempo)
	fmt.Printf("[SYNC] Pizza pronta: %s\n", pizza)

	writeJSONSync(w, http.StatusOK, map[string]string{
		"modo":          "sincrono",
		"pizza":         pizza,
		"tempo_preparo": fmt.Sprintf("%.1fs", tempo.Seconds()),
		"status":        "pronta",
	})
}

func writeJSONSync(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

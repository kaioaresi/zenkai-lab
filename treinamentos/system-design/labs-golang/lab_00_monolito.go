package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"
)

type pizza struct {
	Nome            string  `json:"nome"`
	Preco           float64 `json:"preco"`
	TempoPreparoMin int     `json:"tempo_preparo_min"`
}

type pedido struct {
	ID            int       `json:"pedido_id"`
	Pizza         string    `json:"pizza"`
	Status        string    `json:"status"`
	CriadoEm      time.Time `json:"criado_em"`
	TempoEstimado string    `json:"tempo_estimado"`
}

var (
	cardapio = []pizza{
		{Nome: "Margherita", Preco: 35.90, TempoPreparoMin: 15},
		{Nome: "Calabresa", Preco: 39.90, TempoPreparoMin: 18},
		{Nome: "Quatro Queijos", Preco: 42.90, TempoPreparoMin: 20},
		{Nome: "Portuguesa", Preco: 44.90, TempoPreparoMin: 22},
		{Nome: "Frango com Catupiry", Preco: 41.90, TempoPreparoMin: 19},
	}
	pedidos   []pedido
	nextID    = 1
	mu        sync.Mutex
	pizzaiolo = make(chan struct{}, 1)
)

func main() {
	rand.Seed(time.Now().UnixNano())
	pizzaiolo <- struct{}{}

	mux := http.NewServeMux()
	mux.HandleFunc("/cardapio", listarCardapio)
	mux.HandleFunc("/pedido/", fazerPedido)
	mux.HandleFunc("/pedidos", listarPedidos)
	mux.HandleFunc("/health", health)

	addr := ":8000"
	log.Printf("Lab 0 monolito em %s\n", addr)
	log.Fatal(http.ListenAndServe(addr, mux))
}

func listarCardapio(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"cardapio": cardapio})
}

func fazerPedido(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "metodo nao permitido"})
		return
	}

	pizzaNome := strings.TrimPrefix(r.URL.Path, "/pedido/")
	if pizzaNome == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "pizza obrigatoria"})
		return
	}

	<-pizzaiolo
	defer func() { pizzaiolo <- struct{}{} }()

	tempo := 500*time.Millisecond + time.Duration(rand.Intn(1500))*time.Millisecond
	time.Sleep(tempo)

	mu.Lock()
	p := pedido{
		ID:            nextID,
		Pizza:         pizzaNome,
		Status:        "preparando",
		CriadoEm:      time.Now(),
		TempoEstimado: fmt.Sprintf("%.1fs", tempo.Seconds()),
	}
	nextID++
	pedidos = append(pedidos, p)
	mu.Unlock()

	writeJSON(w, http.StatusOK, map[string]any{
		"pedido_id":      p.ID,
		"pizza":          p.Pizza,
		"status":         p.Status,
		"tempo_estimado": p.TempoEstimado,
	})
}

func listarPedidos(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	defer mu.Unlock()
	writeJSON(w, http.StatusOK, map[string]any{
		"total":   len(pedidos),
		"pedidos": pedidos,
	})
}

func health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{
		"status": "ok",
		"versao": "monolito-go-v1",
		"host":   hostname(),
	})
}

func hostname() string {
	name, err := os.Hostname()
	if err != nil {
		return "unknown"
	}
	return name
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

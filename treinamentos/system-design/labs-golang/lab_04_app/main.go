package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"strings"
	"time"
)

var instanceID = getenv("INSTANCE_ID", "solo-go")

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/health", health)
	mux.HandleFunc("/processar/", processar)
	mux.HandleFunc("/info", info)

	log.Println("Lab 4 app Go em :8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}

func health(w http.ResponseWriter, r *http.Request) {
	writeJSONApp(w, http.StatusOK, map[string]string{
		"status":   "ok",
		"instance": instanceID,
	})
}

func processar(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSONApp(w, http.StatusMethodNotAllowed, map[string]string{"error": "metodo nao permitido"})
		return
	}

	dados := strings.TrimPrefix(r.URL.Path, "/processar/")
	start := time.Now()
	resultado := trabalhoPesado(dados)
	duracao := time.Since(start)

	writeJSONApp(w, http.StatusOK, map[string]string{
		"instance":            instanceID,
		"dados":               dados,
		"hash":                resultado[:16],
		"tempo_processamento": duracao.String(),
	})
}

func info(w http.ResponseWriter, r *http.Request) {
	host, _ := os.Hostname()
	writeJSONApp(w, http.StatusOK, map[string]any{
		"instance_id": instanceID,
		"pid":         os.Getpid(),
		"hostname":    host,
	})
}

func trabalhoPesado(dados string) string {
	resultado := []byte(dados)
	for i := 0; i < 50000; i++ {
		sum := sha256.Sum256(resultado)
		resultado = []byte(hex.EncodeToString(sum[:]))
	}
	return string(resultado)
}

func writeJSONApp(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func getenv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

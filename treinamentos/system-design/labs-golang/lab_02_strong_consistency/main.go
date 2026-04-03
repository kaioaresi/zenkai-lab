package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"
)

type registro struct {
	Value     string  `json:"value"`
	Version   int64   `json:"version"`
	Timestamp float64 `json:"timestamp"`
}

var (
	strongReplicas = map[string]map[string]registro{
		"replica_a": {},
		"replica_b": {},
		"replica_c": {},
	}
	writeLock      sync.Mutex
	strongMu       sync.RWMutex
	metricasStrong = struct {
		TotalWrites     int
		TotalReads      int
		WriteErrors     int
		Inconsistencies int
		WriteLatencies  []float64
		ReadLatencies   []float64
	}{}
)

func main() {
	rand.Seed(time.Now().UnixNano())
	mux := http.NewServeMux()
	mux.HandleFunc("/set/", setStrong)
	mux.HandleFunc("/get/", getStrong)
	mux.HandleFunc("/metricas", metricasStrongHandler)

	log.Println("Lab 2A strong consistency em :8001")
	log.Fatal(http.ListenAndServe(":8001", mux))
}

func setStrong(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSONStrong(w, http.StatusMethodNotAllowed, map[string]string{"error": "metodo nao permitido"})
		return
	}

	parts := strings.Split(strings.TrimPrefix(r.URL.Path, "/set/"), "/")
	if len(parts) != 2 {
		writeJSONStrong(w, http.StatusBadRequest, map[string]string{"error": "use /set/{key}/{value}"})
		return
	}
	key, value := parts[0], parts[1]
	start := time.Now()

	writeLock.Lock()
	defer writeLock.Unlock()

	version := time.Now().UnixMilli()
	ok := replicarSincrono(key, value, version)
	lat := time.Since(start).Seconds() * 1000

	metricasStrong.TotalWrites++
	metricasStrong.WriteLatencies = append(metricasStrong.WriteLatencies, lat)
	if !ok {
		metricasStrong.WriteErrors++
		writeJSONStrong(w, http.StatusServiceUnavailable, map[string]any{
			"detail": "Falha no quorum",
			"acks":   "abaixo da maioria",
		})
		return
	}

	writeJSONStrong(w, http.StatusOK, map[string]any{
		"modo":                 "strong_consistency",
		"key":                  key,
		"value":                value,
		"version":              version,
		"latencia_ms":          fmt.Sprintf("%.1f", lat),
		"replicas_confirmadas": "quorum atingido",
	})
}

func getStrong(w http.ResponseWriter, r *http.Request) {
	key := strings.TrimPrefix(r.URL.Path, "/get/")
	start := time.Now()

	strongMu.RLock()
	valores := map[string]registro{}
	for nome, replica := range strongReplicas {
		if dado, ok := replica[key]; ok {
			valores[nome] = dado
		}
	}
	strongMu.RUnlock()

	lat := time.Since(start).Seconds() * 1000
	metricasStrong.TotalReads++
	metricasStrong.ReadLatencies = append(metricasStrong.ReadLatencies, lat)

	if len(valores) == 0 {
		writeJSONStrong(w, http.StatusNotFound, map[string]string{"detail": "chave nao encontrada"})
		return
	}

	versoes := map[int64]struct{}{}
	maisRecente := registro{}
	for _, dado := range valores {
		versoes[dado.Version] = struct{}{}
		if dado.Version > maisRecente.Version {
			maisRecente = dado
		}
	}
	if len(versoes) > 1 {
		metricasStrong.Inconsistencies++
	}

	writeJSONStrong(w, http.StatusOK, map[string]any{
		"modo":                 "strong_consistency",
		"key":                  key,
		"value":                maisRecente.Value,
		"version":              maisRecente.Version,
		"replicas_consultadas": len(valores),
		"consistente":          len(versoes) <= 1,
		"latencia_ms":          fmt.Sprintf("%.1f", lat),
	})
}

func replicarSincrono(key, value string, version int64) bool {
	confirmacoes := 0
	strongMu.Lock()
	defer strongMu.Unlock()

	for nome, replica := range strongReplicas {
		time.Sleep(time.Duration(10+rand.Intn(40)) * time.Millisecond)
		if rand.Float64() < 0.05 {
			fmt.Printf("  [FALHA] %s nao respondeu!\n", nome)
			continue
		}
		replica[key] = registro{
			Value:     value,
			Version:   version,
			Timestamp: float64(time.Now().UnixNano()) / float64(time.Second),
		}
		confirmacoes++
		fmt.Printf("  [OK] %s confirmou: %s=%s (v%d)\n", nome, key, value, version)
	}

	return confirmacoes >= 2
}

func metricasStrongHandler(w http.ResponseWriter, r *http.Request) {
	writeJSONStrong(w, http.StatusOK, map[string]any{
		"modo":                 "strong_consistency",
		"total_writes":         metricasStrong.TotalWrites,
		"total_reads":          metricasStrong.TotalReads,
		"write_errors":         metricasStrong.WriteErrors,
		"inconsistencies":      metricasStrong.Inconsistencies,
		"avg_write_latency_ms": media(metricasStrong.WriteLatencies),
		"avg_read_latency_ms":  media(metricasStrong.ReadLatencies),
		"p99_write_latency_ms": p(metricasStrong.WriteLatencies, 0.99),
	})
}

func media(vals []float64) string {
	if len(vals) == 0 {
		return "N/A"
	}
	var soma float64
	for _, v := range vals {
		soma += v
	}
	return fmt.Sprintf("%.1f", soma/float64(len(vals)))
}

func p(vals []float64, q float64) string {
	if len(vals) == 0 {
		return "N/A"
	}
	cp := append([]float64(nil), vals...)
	sort.Float64s(cp)
	idx := int(float64(len(cp)-1) * q)
	return fmt.Sprintf("%.1f", cp[idx])
}

func writeJSONStrong(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

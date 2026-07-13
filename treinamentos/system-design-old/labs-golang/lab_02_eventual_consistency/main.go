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

type registro struct {
	Value     string  `json:"value"`
	Version   int64   `json:"version"`
	Timestamp float64 `json:"timestamp"`
}

type replicationOp struct {
	Key       string
	Value     string
	Version   int64
	Timestamp time.Time
}

var (
	eventualReplicas = map[string]map[string]registro{
		"replica_a": {},
		"replica_b": {},
		"replica_c": {},
	}
	filaReplicacao   = make(chan replicationOp, 2048)
	eventualMu       sync.RWMutex
	metricasEventual = struct {
		TotalWrites      int
		TotalReads       int
		StaleReads       int
		WriteLatencies   []float64
		ReadLatencies    []float64
		ReplicationLagMs []float64
	}{}
)

func main() {
	go workerReplicacao()

	mux := http.NewServeMux()
	mux.HandleFunc("/set/", setEventual)
	mux.HandleFunc("/get/", getEventual)
	mux.HandleFunc("/metricas", metricasEventualHandler)

	log.Println("Lab 2B eventual consistency em :8002")
	log.Fatal(http.ListenAndServe(":8002", mux))
}

func workerReplicacao() {
	for op := range filaReplicacao {
		for _, nome := range []string{"replica_b", "replica_c"} {
			time.Sleep(time.Duration(50+rand.Intn(150)) * time.Millisecond)
			eventualMu.Lock()
			eventualReplicas[nome][op.Key] = registro{
				Value:     op.Value,
				Version:   op.Version,
				Timestamp: float64(time.Now().UnixNano()) / float64(time.Second),
			}
			eventualMu.Unlock()

			lag := time.Since(op.Timestamp).Seconds() * 1000
			metricasEventual.ReplicationLagMs = append(metricasEventual.ReplicationLagMs, lag)
			fmt.Printf("  [REPL] %s atualizado: %s=%s (lag: %.0fms)\n", nome, op.Key, op.Value, lag)
		}
	}
}

func setEventual(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSONEventual(w, http.StatusMethodNotAllowed, map[string]string{"error": "metodo nao permitido"})
		return
	}

	parts := strings.Split(strings.TrimPrefix(r.URL.Path, "/set/"), "/")
	if len(parts) != 2 {
		writeJSONEventual(w, http.StatusBadRequest, map[string]string{"error": "use /set/{key}/{value}"})
		return
	}
	key, value := parts[0], parts[1]
	start := time.Now()
	version := time.Now().UnixMilli()

	eventualMu.Lock()
	eventualReplicas["replica_a"][key] = registro{
		Value:     value,
		Version:   version,
		Timestamp: float64(time.Now().UnixNano()) / float64(time.Second),
	}
	eventualMu.Unlock()

	filaReplicacao <- replicationOp{
		Key:       key,
		Value:     value,
		Version:   version,
		Timestamp: time.Now(),
	}

	lat := time.Since(start).Seconds() * 1000
	metricasEventual.TotalWrites++
	metricasEventual.WriteLatencies = append(metricasEventual.WriteLatencies, lat)

	writeJSONEventual(w, http.StatusOK, map[string]any{
		"modo":        "eventual_consistency",
		"key":         key,
		"value":       value,
		"version":     version,
		"latencia_ms": fmt.Sprintf("%.1f", lat),
		"aviso":       "Replicacao em andamento (assincrona)",
	})
}

func getEventual(w http.ResponseWriter, r *http.Request) {
	key := strings.TrimPrefix(r.URL.Path, "/get/")
	start := time.Now()

	replicas := []string{"replica_a", "replica_b", "replica_c"}
	nomeReplica := replicas[rand.Intn(len(replicas))]

	eventualMu.RLock()
	store := eventualReplicas[nomeReplica]
	leader := eventualReplicas["replica_a"]
	lat := time.Since(start).Seconds() * 1000
	metricasEventual.TotalReads++
	metricasEventual.ReadLatencies = append(metricasEventual.ReadLatencies, lat)

	if dado, ok := store[key]; ok {
		leaderVersion := leader[key].Version
		stale := dado.Version < leaderVersion
		if stale {
			metricasEventual.StaleReads++
		}
		eventualMu.RUnlock()
		writeJSONEventual(w, http.StatusOK, map[string]any{
			"modo":        "eventual_consistency",
			"key":         key,
			"value":       dado.Value,
			"version":     dado.Version,
			"fonte":       nomeReplica,
			"stale":       stale,
			"latencia_ms": fmt.Sprintf("%.1f", lat),
		})
		return
	}

	if fallback, ok := leader[key]; ok {
		metricasEventual.StaleReads++
		eventualMu.RUnlock()
		writeJSONEventual(w, http.StatusOK, map[string]any{
			"modo":        "eventual_consistency",
			"key":         key,
			"value":       fallback.Value,
			"fonte":       "replica_a (fallback - outras replicas ainda nao tem)",
			"stale":       true,
			"latencia_ms": fmt.Sprintf("%.1f", lat),
		})
		return
	}
	eventualMu.RUnlock()

	writeJSONEventual(w, http.StatusNotFound, map[string]string{"detail": "chave nao encontrada"})
}

func metricasEventualHandler(w http.ResponseWriter, r *http.Request) {
	stalePct := 0.0
	if metricasEventual.TotalReads > 0 {
		stalePct = float64(metricasEventual.StaleReads) / float64(metricasEventual.TotalReads) * 100
	}
	writeJSONEventual(w, http.StatusOK, map[string]any{
		"modo":                   "eventual_consistency",
		"total_writes":           metricasEventual.TotalWrites,
		"total_reads":            metricasEventual.TotalReads,
		"stale_reads":            metricasEventual.StaleReads,
		"stale_read_pct":         fmt.Sprintf("%.1f%%", stalePct),
		"avg_write_latency_ms":   media(metricasEventual.WriteLatencies),
		"avg_read_latency_ms":    media(metricasEventual.ReadLatencies),
		"avg_replication_lag_ms": media(metricasEventual.ReplicationLagMs),
		"max_replication_lag_ms": maxFloat(metricasEventual.ReplicationLagMs),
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

func maxFloat(vals []float64) string {
	if len(vals) == 0 {
		return "N/A"
	}
	max := vals[0]
	for _, v := range vals[1:] {
		if v > max {
			max = v
		}
	}
	return fmt.Sprintf("%.0f", max)
}

func writeJSONEventual(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

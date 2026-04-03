package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

type nodeConfig struct {
	NodeID int
	Port   int
	Peers  map[int]int
}

type capEntry struct {
	Value      string  `json:"value"`
	Version    int     `json:"version"`
	Timestamp  float64 `json:"timestamp"`
	OriginNode int     `json:"origin_node"`
}

type distributedKVStore struct {
	config       nodeConfig
	mode         string
	data         map[string]capEntry
	versionClock map[string]int
	blockedPeers map[int]struct{}
	metrics      struct {
		WritesTotal        int       `json:"writes_total"`
		WritesSuccess      int       `json:"writes_success"`
		WritesFailed       int       `json:"writes_failed"`
		ReadsTotal         int       `json:"reads_total"`
		ReadsConsistent    int       `json:"reads_consistent"`
		ReadsStale         int       `json:"reads_stale"`
		ReplicationSuccess int       `json:"replication_success"`
		ReplicationFailed  int       `json:"replication_failed"`
		Latencies          []float64 `json:"-"`
	}
	mu sync.RWMutex
}

type replicateRequest struct {
	Key   string   `json:"key"`
	Entry capEntry `json:"entry"`
}

type putRequest struct {
	Value string `json:"value"`
}

func main() {
	mode := "CP"
	if len(os.Args) > 1 {
		mode = strings.ToUpper(os.Args[1])
	}

	fmt.Printf("\n============================================================\n")
	fmt.Printf("  CLUSTER KEY-VALUE STORE - MODO %s (Go)\n", mode)
	fmt.Printf("  3 nos: http://localhost:8001, :8002, :8003\n")
	fmt.Printf("============================================================\n\n")

	startCluster(mode)
	select {}
}

func startCluster(mode string) {
	nodes := []nodeConfig{
		{NodeID: 1, Port: 8001, Peers: map[int]int{2: 8002, 3: 8003}},
		{NodeID: 2, Port: 8002, Peers: map[int]int{1: 8001, 3: 8003}},
		{NodeID: 3, Port: 8003, Peers: map[int]int{1: 8001, 2: 8002}},
	}

	for _, cfg := range nodes {
		store := &distributedKVStore{
			config:       cfg,
			mode:         mode,
			data:         map[string]capEntry{},
			versionClock: map[string]int{},
			blockedPeers: map[int]struct{}{},
		}
		server := &http.Server{
			Addr:    fmt.Sprintf(":%d", cfg.Port),
			Handler: createNodeMux(store),
		}
		go func(c nodeConfig, srv *http.Server) {
			fmt.Printf("[CLUSTER] No %d iniciado na porta %d (modo %s)\n", c.NodeID, c.Port, mode)
			if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
				log.Printf("erro no no %d: %v\n", c.NodeID, err)
			}
		}(cfg, server)
	}
}

func createNodeMux(store *distributedKVStore) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("/kv", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			writeJSONCAP(w, http.StatusMethodNotAllowed, map[string]string{"error": "metodo nao permitido"})
			return
		}
		store.mu.RLock()
		defer store.mu.RUnlock()
		data := map[string]any{}
		for k, v := range store.data {
			data[k] = map[string]any{"value": v.Value, "version": v.Version}
		}
		writeJSONCAP(w, http.StatusOK, map[string]any{
			"node_id": store.config.NodeID,
			"mode":    store.mode,
			"data":    data,
		})
	})

	mux.HandleFunc("/kv/", func(w http.ResponseWriter, r *http.Request) {
		key := strings.TrimPrefix(r.URL.Path, "/kv/")
		switch r.Method {
		case http.MethodPost:
			var req putRequest
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				writeJSONCAP(w, http.StatusBadRequest, map[string]string{"error": "json invalido"})
				return
			}
			resp, status := store.put(key, req.Value)
			writeJSONCAP(w, status, resp)
		case http.MethodGet:
			resp, status := store.get(key)
			writeJSONCAP(w, status, resp)
		default:
			writeJSONCAP(w, http.StatusMethodNotAllowed, map[string]string{"error": "metodo nao permitido"})
		}
	})

	mux.HandleFunc("/internal/replicate", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSONCAP(w, http.StatusMethodNotAllowed, map[string]string{"error": "metodo nao permitido"})
			return
		}
		var req replicateRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSONCAP(w, http.StatusBadRequest, map[string]string{"error": "json invalido"})
			return
		}
		writeJSONCAP(w, http.StatusOK, map[string]bool{"replicated": store.replicate(req.Key, req.Entry)})
	})

	mux.HandleFunc("/partition/block/", func(w http.ResponseWriter, r *http.Request) {
		peerID, _ := strconv.Atoi(strings.TrimPrefix(r.URL.Path, "/partition/block/"))
		store.blockPeer(peerID)
		writeJSONCAP(w, http.StatusOK, map[string]string{"status": fmt.Sprintf("No %d BLOQUEADO para No %d", peerID, store.config.NodeID)})
	})

	mux.HandleFunc("/partition/unblock-all", func(w http.ResponseWriter, r *http.Request) {
		store.unblockAll()
		writeJSONCAP(w, http.StatusOK, map[string]string{"status": "Todas as particoes removidas"})
	})

	mux.HandleFunc("/metrics", func(w http.ResponseWriter, r *http.Request) {
		writeJSONCAP(w, http.StatusOK, map[string]any{
			"node_id": store.config.NodeID,
			"mode":    store.mode,
			"metrics": map[string]int{
				"writes_total":        store.metrics.WritesTotal,
				"writes_success":      store.metrics.WritesSuccess,
				"writes_failed":       store.metrics.WritesFailed,
				"reads_total":         store.metrics.ReadsTotal,
				"replication_success": store.metrics.ReplicationSuccess,
				"replication_failed":  store.metrics.ReplicationFailed,
			},
			"latency_percentiles_ms": store.percentiles(),
		})
	})

	mux.HandleFunc("/mode/", func(w http.ResponseWriter, r *http.Request) {
		mode := strings.ToUpper(strings.TrimPrefix(r.URL.Path, "/mode/"))
		if mode != "CP" && mode != "AP" {
			writeJSONCAP(w, http.StatusBadRequest, map[string]string{"detail": "Modo deve ser CP ou AP"})
			return
		}
		store.mu.Lock()
		store.mode = mode
		store.mu.Unlock()
		writeJSONCAP(w, http.StatusOK, map[string]any{"status": "Modo alterado", "node_id": store.config.NodeID, "mode": mode})
	})

	return mux
}

func (s *distributedKVStore) put(key, value string) (map[string]any, int) {
	start := time.Now()
	s.mu.Lock()
	s.versionClock[key]++
	version := s.versionClock[key]
	entry := capEntry{
		Value:      value,
		Version:    version,
		Timestamp:  float64(time.Now().UnixNano()) / float64(time.Second),
		OriginNode: s.config.NodeID,
	}
	s.mu.Unlock()

	var resp map[string]any
	var status int
	if strings.ToUpper(s.mode) == "CP" {
		resp, status = s.putCP(key, entry)
	} else {
		resp, status = s.putAP(key, entry)
	}

	s.mu.Lock()
	s.metrics.WritesTotal++
	s.metrics.Latencies = append(s.metrics.Latencies, time.Since(start).Seconds()*1000)
	s.mu.Unlock()

	return resp, status
}

func (s *distributedKVStore) putCP(key string, entry capEntry) (map[string]any, int) {
	s.mu.Lock()
	s.data[key] = entry
	s.mu.Unlock()

	totalNodes := len(s.config.Peers) + 1
	quorum := totalNodes/2 + 1
	acks := 1

	for peerID, port := range s.config.Peers {
		if s.isBlocked(peerID) {
			fmt.Printf("[NO %d] CP: No %d BLOQUEADO (particao)\n", s.config.NodeID, peerID)
			s.mu.Lock()
			s.metrics.ReplicationFailed++
			s.mu.Unlock()
			continue
		}
		if s.replicateRemote(port, key, entry) {
			acks++
			s.mu.Lock()
			s.metrics.ReplicationSuccess++
			s.mu.Unlock()
		} else {
			s.mu.Lock()
			s.metrics.ReplicationFailed++
			s.mu.Unlock()
		}
	}

	if acks >= quorum {
		s.mu.Lock()
		s.metrics.WritesSuccess++
		s.mu.Unlock()
		return map[string]any{
			"status":  "ok",
			"mode":    "CP",
			"key":     key,
			"version": entry.Version,
			"acks":    acks,
			"quorum":  quorum,
			"message": fmt.Sprintf("Escrita confirmada por %d/%d nos (quorum=%d)", acks, totalNodes, quorum),
		}, http.StatusOK
	}

	s.mu.Lock()
	delete(s.data, key)
	s.versionClock[key]--
	s.metrics.WritesFailed++
	s.mu.Unlock()

	return map[string]any{
		"status":  "error",
		"mode":    "CP",
		"key":     key,
		"acks":    acks,
		"quorum":  quorum,
		"message": fmt.Sprintf("ESCRITA REJEITADA: apenas %d/%d nos confirmaram (necessario %d). Consistencia > Disponibilidade.", acks, totalNodes, quorum),
	}, http.StatusServiceUnavailable
}

func (s *distributedKVStore) putAP(key string, entry capEntry) (map[string]any, int) {
	s.mu.Lock()
	s.data[key] = entry
	s.metrics.WritesSuccess++
	s.mu.Unlock()

	replicatedTo := []int{}
	for peerID, port := range s.config.Peers {
		if s.isBlocked(peerID) {
			fmt.Printf("[NO %d] AP: No %d BLOQUEADO, dado ficara INCONSISTENTE\n", s.config.NodeID, peerID)
			s.mu.Lock()
			s.metrics.ReplicationFailed++
			s.mu.Unlock()
			continue
		}
		if s.replicateRemote(port, key, entry) {
			replicatedTo = append(replicatedTo, peerID)
			s.mu.Lock()
			s.metrics.ReplicationSuccess++
			s.mu.Unlock()
		} else {
			s.mu.Lock()
			s.metrics.ReplicationFailed++
			s.mu.Unlock()
		}
	}

	var warning any
	if len(replicatedTo) < len(s.config.Peers) {
		warning = "Dado aceito localmente. Pode estar INCONSISTENTE em outros nos."
	}
	return map[string]any{
		"status":        "ok",
		"mode":          "AP",
		"key":           key,
		"version":       entry.Version,
		"replicated_to": replicatedTo,
		"warning":       warning,
		"message":       fmt.Sprintf("Escrita aceita! Replicada para %d/%d peers.", len(replicatedTo), len(s.config.Peers)),
	}, http.StatusOK
}

func (s *distributedKVStore) get(key string) (map[string]any, int) {
	s.mu.RLock()
	entry, ok := s.data[key]
	s.mu.RUnlock()
	if !ok {
		return map[string]any{"detail": "Chave nao encontrada"}, http.StatusNotFound
	}

	s.mu.Lock()
	s.metrics.ReadsTotal++
	s.metrics.ReadsConsistent++
	s.mu.Unlock()
	return map[string]any{
		"key":         key,
		"value":       entry.Value,
		"version":     entry.Version,
		"origin_node": entry.OriginNode,
		"served_by":   s.config.NodeID,
		"mode":        s.mode,
	}, http.StatusOK
}

func (s *distributedKVStore) replicate(key string, entry capEntry) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	current, ok := s.data[key]
	if !ok || entry.Version >= current.Version {
		s.data[key] = entry
		return true
	}
	return false
}

func (s *distributedKVStore) percentiles() map[string]any {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if len(s.metrics.Latencies) == 0 {
		return map[string]any{"p50": 0.0, "p90": 0.0, "p95": 0.0, "p99": 0.0, "min": 0.0, "max": 0.0}
	}
	lats := append([]float64(nil), s.metrics.Latencies...)
	sort.Float64s(lats)
	return map[string]any{
		"p50":   percentile(lats, 0.50),
		"p90":   percentile(lats, 0.90),
		"p95":   percentile(lats, 0.95),
		"p99":   percentile(lats, 0.99),
		"min":   lats[0],
		"max":   lats[len(lats)-1],
		"count": len(lats),
	}
}

func (s *distributedKVStore) blockPeer(peerID int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.blockedPeers[peerID] = struct{}{}
	fmt.Printf("[NO %d] PARTICAO: comunicacao com No %d BLOQUEADA\n", s.config.NodeID, peerID)
}

func (s *distributedKVStore) unblockAll() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.blockedPeers = map[int]struct{}{}
	fmt.Printf("[NO %d] TODAS as particoes removidas\n", s.config.NodeID)
}

func (s *distributedKVStore) isBlocked(peerID int) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	_, ok := s.blockedPeers[peerID]
	return ok
}

func (s *distributedKVStore) replicateRemote(port int, key string, entry capEntry) bool {
	body, _ := json.Marshal(replicateRequest{Key: key, Entry: entry})
	client := &http.Client{Timeout: 2 * time.Second}
	resp, err := client.Post(fmt.Sprintf("http://localhost:%d/internal/replicate", port), "application/json", bytes.NewReader(body))
	if err != nil {
		fmt.Printf("[NO %d] Falha ao replicar para :%d: %v\n", s.config.NodeID, port, err)
		return false
	}
	defer resp.Body.Close()
	return resp.StatusCode == http.StatusOK
}

func percentile(vals []float64, q float64) float64 {
	if len(vals) == 0 {
		return 0
	}
	idx := int(float64(len(vals)-1) * q)
	return vals[idx]
}

func writeJSONCAP(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

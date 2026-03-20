// Lab 05 — Chaos Engineering
// Objetivo: Implementar padroes de resiliência — circuit breaker, retry com backoff,
// fault injection e health checks.
//
// Pré-requisitos:
//   - go get github.com/sony/gobreaker
//
// Execute: go run lab_05_chaos.go

package main

import (
	"context"
	"encoding/json"
	"fmt"
	"math/rand"
	"net/http"
	"sync"
	"time"

	"github.com/sony/gobreaker"
)

// ============================================================
// PASSO 1: Circuit Breaker com gobreaker
// ============================================================
// O circuit breaker tem 3 estados:
//   Closed  → tudo normal, requests passam
//   Open    → muitas falhas, requests sao bloqueados
//   HalfOpen → testando se o serviço voltou

func createCircuitBreaker(name string) *gobreaker.CircuitBreaker {
	settings := gobreaker.Settings{
		Name:        name,
		MaxRequests: 3,                // Requests permitidos no estado half-open
		Interval:    10 * time.Second, // Intervalo para resetar contadores (no estado closed)
		Timeout:     15 * time.Second, // Tempo no estado open antes de tentar half-open

		// ReadyToTrip decide quando abrir o circuito
		ReadyToTrip: func(counts gobreaker.Counts) bool {
			// Abrir se mais de 50% das requests falharam (mínimo 5 requests)
			if counts.Requests < 5 {
				return false
			}
			failureRatio := float64(counts.TotalFailures) / float64(counts.Requests)
			return failureRatio >= 0.5
		},

		// Callback quando o estado muda
		OnStateChange: func(name string, from, to gobreaker.State) {
			fmt.Printf("[CircuitBreaker] %s: %s → %s\n", name, from, to)
		},
	}

	return gobreaker.NewCircuitBreaker(settings)
}

// callWithCircuitBreaker envolve uma chamada HTTP com circuit breaker
func callWithCircuitBreaker(cb *gobreaker.CircuitBreaker, url string) (string, error) {
	result, err := cb.Execute(func() (interface{}, error) {
		resp, err := http.Get(url)
		if err != nil {
			return nil, err
		}
		defer resp.Body.Close()

		if resp.StatusCode >= 500 {
			return nil, fmt.Errorf("servidor retornou %d", resp.StatusCode)
		}
		return fmt.Sprintf("Status: %d", resp.StatusCode), nil
	})

	if err != nil {
		return "", err
	}
	return result.(string), nil
}

// ============================================================
// PASSO 2: Retry com Exponential Backoff + Jitter
// ============================================================
// Retry sem backoff = DDoS no serviço que já esta com problema.
// Jitter evita que todos os clientes retentem ao mesmo tempo.

func retryWithBackoff(ctx context.Context, maxRetries int, operation string, fn func() error) error {
	baseDelay := 100 * time.Millisecond
	maxDelay := 10 * time.Second

	for attempt := 0; attempt <= maxRetries; attempt++ {
		err := fn()
		if err == nil {
			if attempt > 0 {
				fmt.Printf("[Retry] %s: sucesso na tentativa %d\n", operation, attempt+1)
			}
			return nil
		}

		if attempt == maxRetries {
			return fmt.Errorf("[Retry] %s: falhou após %d tentativas: %w", operation, maxRetries+1, err)
		}

		// Calcular delay com exponential backoff
		delay := baseDelay * time.Duration(1<<uint(attempt)) // 100ms, 200ms, 400ms, 800ms...
		if delay > maxDelay {
			delay = maxDelay
		}

		// Adicionar jitter (0-50% do delay)
		jitter := time.Duration(rand.Int63n(int64(delay / 2)))
		delay += jitter

		fmt.Printf("[Retry] %s: tentativa %d falhou (%v), retry em %v\n",
			operation, attempt+1, err, delay)

		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(delay):
		}
	}
	return nil
}

// ============================================================
// PASSO 3: Bulkhead (isolamento)
// ============================================================
// Bulkhead limita a concorrência para evitar que um serviço
// lento consuma todos os recursos.

type Bulkhead struct {
	name     string
	semaforo chan struct{}
	timeout  time.Duration
}

func NewBulkhead(name string, maxConcurrent int, timeout time.Duration) *Bulkhead {
	return &Bulkhead{
		name:     name,
		semaforo: make(chan struct{}, maxConcurrent),
		timeout:  timeout,
	}
}

func (b *Bulkhead) Execute(fn func() error) error {
	select {
	case b.semaforo <- struct{}{}:
		defer func() { <-b.semaforo }()
		return fn()
	case <-time.After(b.timeout):
		return fmt.Errorf("[Bulkhead] %s: timeout — todas as %d vagas ocupadas", b.name, cap(b.semaforo))
	}
}

// ============================================================
// PASSO 4: Fault Injector
// ============================================================
// Middleware HTTP que injeta falhas controladas para testes.

type FaultInjector struct {
	mu              sync.RWMutex
	enabled         bool
	latencyPercent  float64       // 0.0 a 1.0 — % de requests com latência
	latencyDuration time.Duration // duração da latência injetada
	errorPercent    float64       // 0.0 a 1.0 — % de requests com erro 500
}

func NewFaultInjector() *FaultInjector {
	return &FaultInjector{
		enabled:         false,
		latencyPercent:  0.3,           // 30% dos requests
		latencyDuration: 2 * time.Second,
		errorPercent:    0.2,           // 20% dos requests
	}
}

func (fi *FaultInjector) Enable()  { fi.mu.Lock(); fi.enabled = true; fi.mu.Unlock() }
func (fi *FaultInjector) Disable() { fi.mu.Lock(); fi.enabled = false; fi.mu.Unlock() }

func (fi *FaultInjector) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fi.mu.RLock()
		enabled := fi.enabled
		fi.mu.RUnlock()

		if !enabled {
			next.ServeHTTP(w, r)
			return
		}

		// Injetar latência
		if rand.Float64() < fi.latencyPercent {
			fmt.Printf("[Chaos] Injetando latência de %v em %s\n", fi.latencyDuration, r.URL.Path)
			time.Sleep(fi.latencyDuration)
		}

		// Injetar erro
		if rand.Float64() < fi.errorPercent {
			fmt.Printf("[Chaos] Injetando erro 500 em %s\n", r.URL.Path)
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(map[string]string{
				"error": "falha injetada pelo chaos engineering",
			})
			return
		}

		next.ServeHTTP(w, r)
	})
}

// ============================================================
// PASSO 5: Health Check Agregado
// ============================================================

type HealthStatus struct {
	Status  string            `json:"status"`
	Checks  map[string]string `json:"checks"`
	Uptime  string            `json:"uptime"`
}

type HealthChecker struct {
	startTime time.Time
	checks    map[string]func() error
}

func NewHealthChecker() *HealthChecker {
	return &HealthChecker{
		startTime: time.Now(),
		checks:    make(map[string]func() error),
	}
}

func (hc *HealthChecker) AddCheck(name string, check func() error) {
	hc.checks[name] = check
}

func (hc *HealthChecker) Handler(w http.ResponseWriter, r *http.Request) {
	status := HealthStatus{
		Status: "healthy",
		Checks: make(map[string]string),
		Uptime: time.Since(hc.startTime).String(),
	}
	httpStatus := http.StatusOK

	for name, check := range hc.checks {
		if err := check(); err != nil {
			status.Checks[name] = "unhealthy: " + err.Error()
			status.Status = "degraded"
			httpStatus = http.StatusServiceUnavailable
		} else {
			status.Checks[name] = "healthy"
		}
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(httpStatus)
	json.NewEncoder(w).Encode(status)
}

// ============================================================
// PASSO 6: Demonstração completa
// ============================================================

func main() {
	fmt.Println("=== Lab 05: Chaos Engineering ===\n")

	// --- Circuit Breaker ---
	fmt.Println("--- 1. Circuit Breaker ---")
	cb := createCircuitBreaker("api-externa")

	// Simular chamadas com falhas crescentes
	for i := 0; i < 10; i++ {
		_, err := cb.Execute(func() (interface{}, error) {
			// Simular: 70% das chamadas falham
			if rand.Float64() < 0.7 {
				return nil, fmt.Errorf("serviço indisponível")
			}
			return "ok", nil
		})
		if err != nil {
			fmt.Printf("  Chamada %d: ERRO — %v\n", i+1, err)
		} else {
			fmt.Printf("  Chamada %d: OK\n", i+1)
		}
	}

	// --- Retry com Backoff ---
	fmt.Println("\n--- 2. Retry com Exponential Backoff ---")
	ctx := context.Background()
	attempt := 0
	err := retryWithBackoff(ctx, 3, "consulta-banco", func() error {
		attempt++
		if attempt < 3 {
			return fmt.Errorf("conexão recusada")
		}
		return nil // Sucesso na terceira tentativa
	})
	if err != nil {
		fmt.Printf("Resultado: %v\n", err)
	}

	// --- Bulkhead ---
	fmt.Println("\n--- 3. Bulkhead ---")
	bulkhead := NewBulkhead("api-pagamento", 3, 2*time.Second)

	var wg sync.WaitGroup
	for i := 0; i < 6; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			err := bulkhead.Execute(func() error {
				fmt.Printf("  [Bulkhead] Worker %d executando...\n", id)
				time.Sleep(500 * time.Millisecond) // Simular trabalho
				return nil
			})
			if err != nil {
				fmt.Printf("  [Bulkhead] Worker %d: %v\n", id, err)
			}
		}(i)
	}
	wg.Wait()

	// --- Health Check ---
	fmt.Println("\n--- 4. Health Check ---")
	hc := NewHealthChecker()
	hc.AddCheck("database", func() error {
		return nil // Simular banco saudável
	})
	hc.AddCheck("cache", func() error {
		return nil // Simular cache saudável
	})
	hc.AddCheck("api-externa", func() error {
		return fmt.Errorf("timeout após 5s") // Simular API fora
	})

	// Simular request de health check
	fmt.Println("  Resultado do health check:")
	for name, check := range hc.checks {
		if err := check(); err != nil {
			fmt.Printf("    %s: UNHEALTHY — %v\n", name, err)
		} else {
			fmt.Printf("    %s: HEALTHY\n", name)
		}
	}

	// --- Fault Injector ---
	fmt.Println("\n--- 5. Fault Injector ---")
	fi := NewFaultInjector()
	fmt.Println("  Fault injection DESABILITADO (para testes controlados)")
	fmt.Println("  Use fi.Enable() para ativar")
	fmt.Println("  Configuração: 30% latência (2s) + 20% erros 500")
	_ = fi

	fmt.Println("\n=== Lab 05 concluído! ===")
	fmt.Println("Princípios do Chaos Engineering:")
	fmt.Println("  1. Defina o estado estável (métricas normais)")
	fmt.Println("  2. Hipotetize ('o sistema sobrevive se X falhar')")
	fmt.Println("  3. Introduza falhas reais (kill, latência, rede)")
	fmt.Println("  4. Observe a diferença")
	fmt.Println("  5. Minimize o raio de explosão (comece pequeno)")
}

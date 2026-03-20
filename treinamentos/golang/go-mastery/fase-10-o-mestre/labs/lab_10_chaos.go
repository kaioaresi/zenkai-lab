// =============================================================================
// Lab 10 — Chaos Engineering: Resiliência e Tolerância a Falhas em Go
// =============================================================================
//
// Neste lab guiado você aprenderá padrões essenciais de resiliência:
//   1. Circuit Breaker com sony/gobreaker
//   2. Retry com backoff exponencial
//   3. Health check endpoint com múltiplos checkers
//
// Conceitos-chave:
//   - Circuit Breaker: previne chamadas a serviços que estão falhando,
//     dando tempo para recuperação e evitando efeito cascata.
//   - Retry com Backoff: repete operações falhadas com intervalos crescentes,
//     evitando sobrecarga do serviço de destino.
//   - Health Check: permite que orquestradores (Kubernetes, load balancers)
//     verifiquem se a aplicação está saudável.
//
// Dependências:
//   go get github.com/sony/gobreaker
//
// Execução:
//   go run lab_10_chaos.go
//
// Endpoints:
//   GET /health          — Health check completo
//   GET /api/resilient   — Endpoint com circuit breaker + retry
//   GET /api/status      — Status do circuit breaker
//
// =============================================================================

package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"math"
	"math/rand"
	"net/http"
	"sync"
	"time"

	// gobreaker implementa o padrão Circuit Breaker.
	// Estados do circuit breaker:
	//   - Closed:    funcionamento normal, requisições passam
	//   - Open:      serviço falhou, requisições são rejeitadas imediatamente
	//   - Half-Open: permite algumas requisições para testar recuperação
	"github.com/sony/gobreaker"
)

// =============================================================================
// Seção 1: Circuit Breaker
// =============================================================================

// CircuitBreakerClient encapsula um http.Client com circuit breaker.
// O circuit breaker monitora falhas e abre o circuito quando o limiar
// de falhas é atingido, evitando chamadas desnecessárias.
type CircuitBreakerClient struct {
	client  *http.Client
	breaker *gobreaker.CircuitBreaker
}

// NewCircuitBreakerClient cria um novo cliente HTTP com circuit breaker.
func NewCircuitBreakerClient() *CircuitBreakerClient {
	// Configuração do circuit breaker.
	settings := gobreaker.Settings{
		// Nome identificador do circuit breaker (para logs e métricas).
		Name: "http-client",

		// MaxRequests define o número máximo de requisições permitidas
		// no estado Half-Open. Essas requisições servem como "sondagem"
		// para verificar se o serviço se recuperou.
		MaxRequests: 3,

		// Interval é o intervalo de tempo do ciclo de contagem no estado Closed.
		// Após esse intervalo, os contadores são resetados.
		// Se 0, os contadores nunca são resetados no estado Closed.
		Interval: 30 * time.Second,

		// Timeout define quanto tempo o circuit breaker permanece no estado
		// Open antes de transitar para Half-Open.
		// Após esse período, ele permite algumas requisições de teste.
		Timeout: 10 * time.Second,

		// ReadyToTrip é chamado com uma cópia dos contadores sempre que
		// uma requisição falha no estado Closed.
		// Retorne true para abrir o circuito (transitar para Open).
		ReadyToTrip: func(counts gobreaker.Counts) bool {
			// Abre o circuito se:
			// - Houve pelo menos 5 requisições, E
			// - A taxa de falha é >= 60%
			failureRatio := float64(counts.TotalFailures) / float64(counts.Requests)
			shouldTrip := counts.Requests >= 5 && failureRatio >= 0.6

			if shouldTrip {
				fmt.Printf("[CIRCUIT BREAKER] Circuito ABERTO! "+
					"Requisições: %d, Falhas: %d, Taxa: %.1f%%\n",
					counts.Requests, counts.TotalFailures, failureRatio*100)
			}
			return shouldTrip
		},

		// OnStateChange é chamado quando o estado do circuit breaker muda.
		// Útil para logging, métricas e alertas.
		OnStateChange: func(name string, from gobreaker.State, to gobreaker.State) {
			fmt.Printf("[CIRCUIT BREAKER] '%s' mudou de %s para %s\n",
				name, from.String(), to.String())
		},
	}

	return &CircuitBreakerClient{
		client: &http.Client{
			Timeout: 5 * time.Second,
		},
		breaker: gobreaker.NewCircuitBreaker(settings),
	}
}

// Do executa uma requisição HTTP protegida pelo circuit breaker.
// Se o circuito estiver aberto, retorna erro imediatamente sem fazer
// a requisição, economizando recursos e tempo.
func (cbc *CircuitBreakerClient) Do(req *http.Request) (*http.Response, error) {
	// breaker.Execute encapsula a chamada com o circuit breaker.
	// Se o circuito estiver Open, retorna gobreaker.ErrOpenState imediatamente.
	// Se estiver Closed ou Half-Open, executa a função.
	result, err := cbc.breaker.Execute(func() (interface{}, error) {
		resp, err := cbc.client.Do(req)
		if err != nil {
			return nil, err
		}

		// Tratamos respostas 5xx como falhas do ponto de vista do
		// circuit breaker. Isso é importante porque o servidor pode
		// estar retornando erros mesmo que a conexão TCP funcione.
		if resp.StatusCode >= 500 {
			// Lemos e descartamos o body para liberar a conexão.
			io.Copy(io.Discard, resp.Body)
			resp.Body.Close()
			return nil, fmt.Errorf("servidor retornou status %d", resp.StatusCode)
		}

		return resp, nil
	})

	if err != nil {
		return nil, err
	}

	return result.(*http.Response), nil
}

// State retorna o estado atual do circuit breaker.
func (cbc *CircuitBreakerClient) State() gobreaker.State {
	return cbc.breaker.State()
}

// Counts retorna os contadores atuais do circuit breaker.
func (cbc *CircuitBreakerClient) Counts() gobreaker.Counts {
	return cbc.breaker.Counts()
}

// =============================================================================
// Seção 2: Retry com Backoff Exponencial
// =============================================================================

// RetryConfig configura o comportamento de retry.
type RetryConfig struct {
	// MaxRetries é o número máximo de tentativas (sem contar a primeira).
	MaxRetries int

	// InitialDelay é o atraso antes da primeira retentativa.
	InitialDelay time.Duration

	// MaxDelay é o atraso máximo entre retentativas.
	// O backoff exponencial é limitado a este valor.
	MaxDelay time.Duration

	// Multiplier é o fator de multiplicação do delay a cada tentativa.
	// Valor típico: 2.0 (duplica a cada tentativa).
	Multiplier float64

	// Jitter adiciona variação aleatória ao delay para evitar o
	// "thundering herd" (muitos clientes retentando ao mesmo tempo).
	// Valor entre 0.0 (sem jitter) e 1.0 (jitter máximo).
	Jitter float64
}

// DefaultRetryConfig retorna uma configuração padrão razoável.
func DefaultRetryConfig() RetryConfig {
	return RetryConfig{
		MaxRetries:   3,
		InitialDelay: 100 * time.Millisecond,
		MaxDelay:     5 * time.Second,
		Multiplier:   2.0,
		Jitter:       0.3,
	}
}

// RetryableFunc é uma função que pode ser retentada.
// Recebe o contexto e o número da tentativa (0 = primeira).
type RetryableFunc func(ctx context.Context, attempt int) error

// Retry executa uma função com retentativas e backoff exponencial.
// Respeita o contexto: se for cancelado, para imediatamente.
func Retry(ctx context.Context, config RetryConfig, operation RetryableFunc) error {
	var lastErr error

	for attempt := 0; attempt <= config.MaxRetries; attempt++ {
		// Verifica se o contexto foi cancelado antes de cada tentativa.
		select {
		case <-ctx.Done():
			return fmt.Errorf("retry cancelado: %w", ctx.Err())
		default:
		}

		// Executa a operação.
		err := operation(ctx, attempt)
		if err == nil {
			// Sucesso!
			if attempt > 0 {
				fmt.Printf("[RETRY] Sucesso na tentativa %d/%d\n", attempt+1, config.MaxRetries+1)
			}
			return nil
		}

		lastErr = err
		fmt.Printf("[RETRY] Tentativa %d/%d falhou: %v\n",
			attempt+1, config.MaxRetries+1, err)

		// Se foi a última tentativa, não esperamos.
		if attempt == config.MaxRetries {
			break
		}

		// Calcula o delay com backoff exponencial.
		// delay = initialDelay * (multiplier ^ attempt)
		delay := float64(config.InitialDelay) * math.Pow(config.Multiplier, float64(attempt))

		// Limita ao MaxDelay.
		if delay > float64(config.MaxDelay) {
			delay = float64(config.MaxDelay)
		}

		// Adiciona jitter (variação aleatória).
		// Jitter = delay * random(-jitter, +jitter)
		if config.Jitter > 0 {
			jitterRange := delay * config.Jitter
			delay = delay + (rand.Float64()*2-1)*jitterRange
		}

		sleepDuration := time.Duration(delay)
		fmt.Printf("[RETRY] Aguardando %v antes da próxima tentativa...\n", sleepDuration)

		// Espera com respeito ao contexto.
		select {
		case <-ctx.Done():
			return fmt.Errorf("retry cancelado durante espera: %w", ctx.Err())
		case <-time.After(sleepDuration):
		}
	}

	return fmt.Errorf("todas as %d tentativas falharam, último erro: %w",
		config.MaxRetries+1, lastErr)
}

// =============================================================================
// Seção 3: Health Check com Múltiplos Checkers
// =============================================================================

// HealthStatus representa o estado de saúde de um componente.
type HealthStatus string

const (
	HealthStatusUp       HealthStatus = "UP"
	HealthStatusDown     HealthStatus = "DOWN"
	HealthStatusDegraded HealthStatus = "DEGRADED"
)

// HealthCheckResult é o resultado de um health check individual.
type HealthCheckResult struct {
	Status  HealthStatus   `json:"status"`
	Details map[string]any `json:"details,omitempty"`
}

// HealthChecker é a interface que cada checker deve implementar.
type HealthChecker interface {
	// Name retorna o nome do checker (ex: "database", "redis").
	Name() string
	// Check verifica a saúde do componente.
	Check(ctx context.Context) HealthCheckResult
}

// HealthCheckResponse é a resposta completa do endpoint /health.
type HealthCheckResponse struct {
	Status     HealthStatus                  `json:"status"`
	Timestamp  string                        `json:"timestamp"`
	Components map[string]HealthCheckResult  `json:"components"`
}

// HealthCheckManager gerencia múltiplos checkers e agrega resultados.
type HealthCheckManager struct {
	checkers []HealthChecker
	mu       sync.RWMutex
}

// NewHealthCheckManager cria um novo gerenciador de health checks.
func NewHealthCheckManager() *HealthCheckManager {
	return &HealthCheckManager{
		checkers: make([]HealthChecker, 0),
	}
}

// Register adiciona um checker ao gerenciador.
func (hcm *HealthCheckManager) Register(checker HealthChecker) {
	hcm.mu.Lock()
	defer hcm.mu.Unlock()
	hcm.checkers = append(hcm.checkers, checker)
	fmt.Printf("[HEALTH] Checker registrado: %s\n", checker.Name())
}

// Check executa todos os checkers em paralelo e agrega os resultados.
// Timeout de 5 segundos por checker para não bloquear a resposta.
func (hcm *HealthCheckManager) Check() HealthCheckResponse {
	hcm.mu.RLock()
	checkers := make([]HealthChecker, len(hcm.checkers))
	copy(checkers, hcm.checkers)
	hcm.mu.RUnlock()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Executa todos os checkers em paralelo.
	type result struct {
		name   string
		result HealthCheckResult
	}

	resultCh := make(chan result, len(checkers))

	for _, checker := range checkers {
		go func(c HealthChecker) {
			r := c.Check(ctx)
			resultCh <- result{name: c.Name(), result: r}
		}(checker)
	}

	// Coleta todos os resultados.
	components := make(map[string]HealthCheckResult)
	for i := 0; i < len(checkers); i++ {
		r := <-resultCh
		components[r.name] = r.result
	}

	// Determina o status geral:
	// - Se TODOS estão UP → UP
	// - Se ALGUM está DOWN → DOWN
	// - Se ALGUM está DEGRADED (mas nenhum DOWN) → DEGRADED
	overallStatus := HealthStatusUp
	for _, comp := range components {
		switch comp.Status {
		case HealthStatusDown:
			overallStatus = HealthStatusDown
		case HealthStatusDegraded:
			if overallStatus != HealthStatusDown {
				overallStatus = HealthStatusDegraded
			}
		}
	}

	return HealthCheckResponse{
		Status:     overallStatus,
		Timestamp:  time.Now().Format(time.RFC3339),
		Components: components,
	}
}

// --- Implementações de Checkers ---

// CircuitBreakerChecker verifica o estado do circuit breaker.
type CircuitBreakerChecker struct {
	cbClient *CircuitBreakerClient
}

func (c *CircuitBreakerChecker) Name() string { return "circuit_breaker" }

func (c *CircuitBreakerChecker) Check(_ context.Context) HealthCheckResult {
	state := c.cbClient.State()
	counts := c.cbClient.Counts()

	details := map[string]any{
		"state":          state.String(),
		"total_requests": counts.Requests,
		"total_failures": counts.TotalFailures,
		"total_successes": counts.TotalSuccesses,
	}

	switch state {
	case gobreaker.StateOpen:
		return HealthCheckResult{Status: HealthStatusDown, Details: details}
	case gobreaker.StateHalfOpen:
		return HealthCheckResult{Status: HealthStatusDegraded, Details: details}
	default:
		return HealthCheckResult{Status: HealthStatusUp, Details: details}
	}
}

// MemoryChecker verifica o uso de memória.
type MemoryChecker struct {
	// MaxAllocBytes é o limiar de memória alocada para considerar degradado.
	MaxAllocBytes uint64
}

func (c *MemoryChecker) Name() string { return "memory" }

func (c *MemoryChecker) Check(_ context.Context) HealthCheckResult {
	var memStats runtime.MemStats
	runtime.ReadMemStats(&memStats)

	details := map[string]any{
		"alloc_bytes":       memStats.Alloc,
		"alloc_mb":          memStats.Alloc / 1024 / 1024,
		"sys_bytes":         memStats.Sys,
		"sys_mb":            memStats.Sys / 1024 / 1024,
		"num_gc":            memStats.NumGC,
		"goroutines":        runtime.NumGoroutine(),
		"threshold_alloc_mb": c.MaxAllocBytes / 1024 / 1024,
	}

	if memStats.Alloc > c.MaxAllocBytes {
		return HealthCheckResult{Status: HealthStatusDegraded, Details: details}
	}

	return HealthCheckResult{Status: HealthStatusUp, Details: details}
}

// ExternalServiceChecker verifica a disponibilidade de um serviço externo.
type ExternalServiceChecker struct {
	ServiceName string
	URL         string
	client      *http.Client
}

func (c *ExternalServiceChecker) Name() string { return c.ServiceName }

func (c *ExternalServiceChecker) Check(ctx context.Context) HealthCheckResult {
	if c.client == nil {
		c.client = &http.Client{Timeout: 3 * time.Second}
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.URL, nil)
	if err != nil {
		return HealthCheckResult{
			Status:  HealthStatusDown,
			Details: map[string]any{"error": err.Error()},
		}
	}

	startTime := time.Now()
	resp, err := c.client.Do(req)
	latency := time.Since(startTime)

	if err != nil {
		return HealthCheckResult{
			Status: HealthStatusDown,
			Details: map[string]any{
				"error":      err.Error(),
				"latency_ms": latency.Milliseconds(),
			},
		}
	}
	defer resp.Body.Close()

	details := map[string]any{
		"status_code": resp.StatusCode,
		"latency_ms":  latency.Milliseconds(),
	}

	if resp.StatusCode >= 500 {
		return HealthCheckResult{Status: HealthStatusDown, Details: details}
	}
	if resp.StatusCode >= 400 || latency > 2*time.Second {
		return HealthCheckResult{Status: HealthStatusDegraded, Details: details}
	}

	return HealthCheckResult{Status: HealthStatusUp, Details: details}
}

// =============================================================================
// Seção 4: Servidor HTTP com Tudo Integrado
// =============================================================================

// Variáveis globais da aplicação.
var (
	cbClient     *CircuitBreakerClient
	healthMgr    *HealthCheckManager
	retryConfig  RetryConfig
)

// simulatedBackend simula um backend instável para demonstração.
// Retorna erro em ~40% das requisições.
var simulatedBackend = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
	// Simula latência.
	time.Sleep(time.Duration(50+rand.Intn(200)) * time.Millisecond)

	// 40% de chance de erro para demonstrar o circuit breaker.
	if rand.Float64() < 0.4 {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"message": "Resposta do backend simulado",
		"time":    time.Now().Format(time.RFC3339),
	})
})

// resilientHandler demonstra o uso combinado de circuit breaker + retry.
func resilientHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var responseBody []byte

	// Usa retry com backoff para chamar o backend via circuit breaker.
	err := Retry(ctx, retryConfig, func(ctx context.Context, attempt int) error {
		// Em um cenário real, esta URL apontaria para outro serviço.
		// Aqui simulamos diretamente para demonstração.
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://localhost:9999/backend", nil)
		if err != nil {
			return fmt.Errorf("erro ao criar requisição: %w", err)
		}

		resp, err := cbClient.Do(req)
		if err != nil {
			// Verifica se é erro do circuit breaker (circuito aberto).
			if errors.Is(err, gobreaker.ErrOpenState) {
				return fmt.Errorf("circuit breaker aberto: %w", err)
			}
			return fmt.Errorf("erro na requisição: %w", err)
		}
		defer resp.Body.Close()

		responseBody, err = io.ReadAll(resp.Body)
		if err != nil {
			return fmt.Errorf("erro ao ler resposta: %w", err)
		}

		return nil
	})

	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusServiceUnavailable)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"error":          err.Error(),
			"circuit_state":  cbClient.State().String(),
			"message":        "Serviço indisponível após múltiplas tentativas",
		})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write(responseBody)
}

// healthHandler retorna o health check completo.
func healthHandler(w http.ResponseWriter, r *http.Request) {
	result := healthMgr.Check()

	w.Header().Set("Content-Type", "application/json")

	// Retorna status HTTP adequado baseado na saúde.
	switch result.Status {
	case HealthStatusDown:
		w.WriteHeader(http.StatusServiceUnavailable)
	case HealthStatusDegraded:
		w.WriteHeader(http.StatusOK) // 200, mas o body indica degradação.
	default:
		w.WriteHeader(http.StatusOK)
	}

	json.NewEncoder(w).Encode(result)
}

// statusHandler retorna o status detalhado do circuit breaker.
func statusHandler(w http.ResponseWriter, r *http.Request) {
	counts := cbClient.Counts()

	response := map[string]interface{}{
		"circuit_breaker": map[string]interface{}{
			"state":            cbClient.State().String(),
			"total_requests":   counts.Requests,
			"total_successes":  counts.TotalSuccesses,
			"total_failures":   counts.TotalFailures,
			"consecutive_successes": counts.ConsecutiveSuccesses,
			"consecutive_failures":  counts.ConsecutiveFailures,
		},
		"retry_config": map[string]interface{}{
			"max_retries":   retryConfig.MaxRetries,
			"initial_delay": retryConfig.InitialDelay.String(),
			"max_delay":     retryConfig.MaxDelay.String(),
			"multiplier":    retryConfig.Multiplier,
			"jitter":        retryConfig.Jitter,
		},
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func main() {
	// Inicializa os componentes.
	cbClient = NewCircuitBreakerClient()
	retryConfig = DefaultRetryConfig()
	healthMgr = NewHealthCheckManager()

	// Registra os health checkers.
	healthMgr.Register(&CircuitBreakerChecker{cbClient: cbClient})
	healthMgr.Register(&MemoryChecker{MaxAllocBytes: 100 * 1024 * 1024}) // 100MB
	healthMgr.Register(&ExternalServiceChecker{
		ServiceName: "backend_simulado",
		URL:         "http://localhost:9999/backend",
	})

	// Inicia o backend simulado em uma porta separada.
	go func() {
		backendMux := http.NewServeMux()
		backendMux.Handle("/backend", simulatedBackend)
		fmt.Println("[INFO] Backend simulado iniciado na porta 9999")
		log.Fatal(http.ListenAndServe(":9999", backendMux))
	}()

	// Aguarda o backend subir.
	time.Sleep(100 * time.Millisecond)

	// Configura o servidor principal.
	mux := http.NewServeMux()
	mux.HandleFunc("/health", healthHandler)
	mux.HandleFunc("/api/resilient", resilientHandler)
	mux.HandleFunc("/api/status", statusHandler)

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"service": "lab-10-chaos-engineering",
			"endpoints": []string{
				"/health         — Health check completo",
				"/api/resilient  — Endpoint com circuit breaker + retry",
				"/api/status     — Status do circuit breaker",
			},
		})
	})

	addr := ":8080"
	fmt.Println("\n=== Lab 10: Chaos Engineering ===")
	fmt.Printf("[INFO] Servidor principal iniciado em http://localhost%s\n", addr)
	fmt.Println("[INFO] Endpoints disponíveis:")
	fmt.Println("  GET /health         — Health check completo")
	fmt.Println("  GET /api/resilient  — Endpoint com circuit breaker + retry")
	fmt.Println("  GET /api/status     — Status do circuit breaker")
	fmt.Println()
	fmt.Println("[DICA] Execute várias vezes: curl http://localhost:8080/api/resilient")
	fmt.Println("[DICA] Observe o circuit breaker abrindo e fechando nos logs")

	log.Fatal(http.ListenAndServe(addr, mux))
}

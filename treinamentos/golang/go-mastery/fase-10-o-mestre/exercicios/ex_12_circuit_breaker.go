// =============================================================================
// Exercício 12 — HTTP Client com Circuit Breaker e Retry com Backoff
// =============================================================================
//
// Dificuldade: Difícil ⭐⭐⭐
//
// Objetivo:
//   Construir um wrapper de HTTP client que combina circuit breaker com
//   retry + backoff exponencial para chamadas resilientes a serviços externos.
//
// Comportamento esperado:
//   $ go run ex_12_circuit_breaker.go
//   [INFO] Servidor de teste iniciado na porta 9999 (simula falhas)
//   [INFO] Cliente resiliente iniciado
//
//   [TESTE 1] Chamada normal...
//   [OK] Status: 200, Body: {"message":"ok"}
//
//   [TESTE 2] Chamada com serviço instável...
//   [RETRY] Tentativa 1/4 falhou: status 500
//   [RETRY] Aguardando 200ms...
//   [RETRY] Tentativa 2/4 falhou: status 500
//   [RETRY] Aguardando 400ms...
//   [OK] Status: 200, Body: {"message":"ok"}
//
//   [TESTE 3] Chamada com circuit breaker aberto...
//   [CIRCUIT BREAKER] Estado: open — requisição bloqueada
//   [ERRO] Serviço indisponível (circuit breaker aberto)
//
// O client deve tratar os seguintes cenários de falha:
//   - Timeout de conexão/leitura
//   - Connection refused (serviço fora do ar)
//   - Respostas HTTP 5xx (erro do servidor)
//   - NÃO deve fazer retry em erros 4xx (erro do cliente)
//
// Dicas:
//   1. Use github.com/sony/gobreaker para o circuit breaker
//   2. O circuit breaker deve abrir após 5 falhas consecutivas
//   3. O retry deve usar backoff exponencial: delay * 2^attempt
//   4. Adicione jitter ao backoff para evitar thundering herd
//   5. Respeite o contexto (context.Context) para cancelamento
//   6. Erros 4xx devem ser retornados imediatamente (sem retry)
//
// Dependências:
//   go get github.com/sony/gobreaker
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
	"time"

	"github.com/sony/gobreaker"
)

// =============================================================================
// Seção 1: Tipos e Configuração
// =============================================================================

// ResilientClientConfig configura o comportamento do client resiliente.
type ResilientClientConfig struct {
	// Circuit Breaker
	CBMaxRequests uint32        // Máximo de requisições em half-open (padrão: 3)
	CBInterval    time.Duration // Intervalo de reset dos contadores (padrão: 30s)
	CBTimeout     time.Duration // Tempo no estado open antes de half-open (padrão: 10s)

	// Retry
	MaxRetries   int           // Máximo de retentativas (padrão: 3)
	InitialDelay time.Duration // Delay inicial do backoff (padrão: 200ms)
	MaxDelay     time.Duration // Delay máximo do backoff (padrão: 5s)
	Multiplier   float64       // Fator de multiplicação (padrão: 2.0)
	JitterFactor float64       // Fator de jitter 0.0-1.0 (padrão: 0.2)

	// HTTP Client
	RequestTimeout time.Duration // Timeout por requisição (padrão: 5s)
}

// DefaultConfig retorna uma configuração padrão razoável.
func DefaultConfig() ResilientClientConfig {
	return ResilientClientConfig{
		CBMaxRequests:  3,
		CBInterval:     30 * time.Second,
		CBTimeout:      10 * time.Second,
		MaxRetries:     3,
		InitialDelay:   200 * time.Millisecond,
		MaxDelay:       5 * time.Second,
		Multiplier:     2.0,
		JitterFactor:   0.2,
		RequestTimeout: 5 * time.Second,
	}
}

// ResilientClient é o wrapper HTTP com circuit breaker + retry.
type ResilientClient struct {
	httpClient *http.Client
	breaker    *gobreaker.CircuitBreaker
	config     ResilientClientConfig
}

// =============================================================================
// Seção 2: Construtor do Client Resiliente
// =============================================================================

// TODO: Implemente NewResilientClient que cria um client com circuit breaker.
//
// Passos:
// 1. Crie o http.Client com o timeout da config
// 2. Configure o gobreaker.Settings:
//    - Name: "resilient-http-client"
//    - MaxRequests: config.CBMaxRequests
//    - Interval: config.CBInterval
//    - Timeout: config.CBTimeout
//    - ReadyToTrip: abrir o circuito após 5 falhas consecutivas
//    - OnStateChange: logar a mudança de estado
// 3. Crie o CircuitBreaker com gobreaker.NewCircuitBreaker(settings)
// 4. Retorne o ResilientClient
//
// func NewResilientClient(config ResilientClientConfig) *ResilientClient {
//     // TODO: Implementar
// }

// =============================================================================
// Seção 3: Lógica de Retry com Backoff
// =============================================================================

// TODO: Implemente calculateDelay que calcula o delay para a tentativa atual.
//
// Fórmula: delay = initialDelay * (multiplier ^ attempt)
// Limitar ao maxDelay.
// Adicionar jitter: delay ± (delay * jitterFactor * random)
//
// func (rc *ResilientClient) calculateDelay(attempt int) time.Duration {
//     // TODO: Implementar
//     // base := float64(rc.config.InitialDelay) * math.Pow(rc.config.Multiplier, float64(attempt))
//     // if base > float64(rc.config.MaxDelay) { base = float64(rc.config.MaxDelay) }
//     // jitter := base * rc.config.JitterFactor * (rand.Float64()*2 - 1)
//     // return time.Duration(base + jitter)
// }

// TODO: Implemente isRetryable que determina se um erro/status merece retry.
//
// Regras:
// - Erros de rede (timeout, connection refused) → retry
// - Status 5xx → retry
// - Status 4xx → NÃO retry (erro do cliente)
// - Circuit breaker aberto → NÃO retry (aguardar reset)
//
// func isRetryable(err error, statusCode int) bool {
//     // TODO: Implementar
// }

// =============================================================================
// Seção 4: Método Principal — Do
// =============================================================================

// TODO: Implemente o método Do que executa a requisição com resiliência.
//
// Fluxo:
// 1. Loop de retry (0 até MaxRetries):
//    a. Verificar se o contexto foi cancelado
//    b. Usar breaker.Execute() para proteger a chamada
//    c. Dentro do Execute:
//       - Fazer a requisição HTTP
//       - Se status >= 500: retornar erro (conta como falha no circuit breaker)
//       - Se status >= 400: retornar a resposta (NÃO é falha do circuit breaker)
//       - Se sucesso: retornar a resposta
//    d. Se erro e isRetryable: calcular delay, aguardar, continuar
//    e. Se erro e não retryable: retornar imediatamente
// 2. Se todas as tentativas falharam: retornar último erro
//
// func (rc *ResilientClient) Do(ctx context.Context, method, url string) (*http.Response, error) {
//     // TODO: Implementar
// }

// =============================================================================
// Seção 5: Métodos Auxiliares
// =============================================================================

// TODO: Implemente State que retorna o estado atual do circuit breaker.
// func (rc *ResilientClient) State() gobreaker.State {
//     return rc.breaker.State()
// }

// TODO: Implemente Get como atalho para Do com método GET.
// func (rc *ResilientClient) Get(ctx context.Context, url string) (*http.Response, error) {
//     return rc.Do(ctx, http.MethodGet, url)
// }

// =============================================================================
// Seção 6: Servidor de Teste (Simula Serviço Instável)
// =============================================================================

// unstableServer simula um serviço que falha aleatoriamente.
// Usado para testar o circuit breaker e retry.
type unstableServer struct {
	failRate    float64 // Taxa de falha (0.0 a 1.0)
	slowRate    float64 // Taxa de respostas lentas
	slowDelay   time.Duration
	mu          sync.Mutex
	requestCount int
}

func newUnstableServer(failRate, slowRate float64) *unstableServer {
	return &unstableServer{
		failRate:  failRate,
		slowRate:  slowRate,
		slowDelay: 3 * time.Second,
	}
}

func (s *unstableServer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	s.requestCount++
	count := s.requestCount
	s.mu.Unlock()

	roll := rand.Float64()

	// Simula resposta lenta.
	if roll < s.slowRate {
		fmt.Printf("[BACKEND] Req #%d — simulando resposta lenta (%v)\n", count, s.slowDelay)
		time.Sleep(s.slowDelay)
	}

	// Simula erro 500.
	if roll < s.failRate {
		fmt.Printf("[BACKEND] Req #%d — retornando 500\n", count)
		http.Error(w, `{"error":"internal server error"}`, http.StatusInternalServerError)
		return
	}

	fmt.Printf("[BACKEND] Req #%d — retornando 200\n", count)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"message":       "ok",
		"request_count": count,
	})
}

// =============================================================================
// Importações necessárias para o servidor de teste
// =============================================================================

import "sync"

// =============================================================================
// Função Principal — Testes
// =============================================================================

func main() {
	// Inicia o servidor instável para testes.
	backend := newUnstableServer(0.5, 0.1) // 50% falha, 10% lento
	go func() {
		mux := http.NewServeMux()
		mux.Handle("/api/data", backend)
		fmt.Println("[INFO] Backend instável iniciado na porta 9999")
		log.Fatal(http.ListenAndServe(":9999", mux))
	}()
	time.Sleep(100 * time.Millisecond)

	// TODO: Crie o ResilientClient com a configuração padrão.
	// client := NewResilientClient(DefaultConfig())
	_ = DefaultConfig()

	// TODO: Execute os testes abaixo descomentando e completando o código.

	// --- Teste 1: Chamada simples ---
	fmt.Println("\n=== TESTE 1: Chamada simples ===")
	// ctx := context.Background()
	// resp, err := client.Get(ctx, "http://localhost:9999/api/data")
	// if err != nil {
	//     fmt.Printf("[ERRO] %v\n", err)
	// } else {
	//     body, _ := io.ReadAll(resp.Body)
	//     resp.Body.Close()
	//     fmt.Printf("[OK] Status: %d, Body: %s\n", resp.StatusCode, string(body))
	// }

	// --- Teste 2: Múltiplas chamadas para observar circuit breaker ---
	fmt.Println("\n=== TESTE 2: Múltiplas chamadas ===")
	// for i := 0; i < 15; i++ {
	//     ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	//     resp, err := client.Get(ctx, "http://localhost:9999/api/data")
	//     if err != nil {
	//         fmt.Printf("  [%2d] ERRO: %v (estado: %s)\n", i+1, err, client.State())
	//     } else {
	//         body, _ := io.ReadAll(resp.Body)
	//         resp.Body.Close()
	//         fmt.Printf("  [%2d] OK: %d (estado: %s)\n", i+1, resp.StatusCode, client.State())
	//         _ = body
	//     }
	//     cancel()
	//     time.Sleep(500 * time.Millisecond)
	// }

	// --- Teste 3: Chamada com timeout ---
	fmt.Println("\n=== TESTE 3: Chamada com timeout ===")
	// ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
	// defer cancel()
	// resp, err := client.Get(ctx, "http://localhost:9999/api/data")
	// if err != nil {
	//     fmt.Printf("[ERRO] %v\n", err)
	// } else {
	//     resp.Body.Close()
	//     fmt.Printf("[OK] Status: %d\n", resp.StatusCode)
	// }

	fmt.Println("\n[INFO] Testes concluídos.")

	// Variáveis usadas nos imports para evitar erro de compilação.
	_ = context.Background
	_ = errors.Is
	_ = io.ReadAll
	_ = math.Pow
	_ = rand.Float64
	_ = gobreaker.Settings{}
	_ = fmt.Println
}

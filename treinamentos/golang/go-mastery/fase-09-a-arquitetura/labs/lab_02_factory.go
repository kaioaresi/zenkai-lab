// Lab 02 — Factory Pattern com Cache Thread-Safe
// Objetivo: Implementar o pattern ServiceFactory do infra-vision-analyzer
// com double-check locking e GetOrCreate pattern.
//
// Execute: go run lab_02_factory.go

package main

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"
)

// ============================================================
// 1. INTERFACES — Definir contratos
// ============================================================

// Connection simula uma conexao com servico externo (banco, cache, API)
type Connection interface {
	Name() string
	Ping(ctx context.Context) error
	Close() error
}

// ConnectionConfig define configuracao para criar conexao
type ConnectionConfig struct {
	Type     string // "database", "cache", "api"
	Host     string
	Port     int
	Database string
}

// CacheKey gera chave unica para cache
func (c ConnectionConfig) CacheKey() string {
	return fmt.Sprintf("%s://%s:%d/%s", c.Type, c.Host, c.Port, c.Database)
}

// ServiceFactory define o contrato da factory
// Mesmo padrao do infra-vision-analyzer: GetOrCreateVectorStore, GetOrCreateLLM
type ServiceFactory interface {
	GetOrCreate(ctx context.Context, config ConnectionConfig) (Connection, error)
	Close() error
}

// ============================================================
// 2. IMPLEMENTACAO DE CONNECTION (simulada)
// ============================================================

// simulatedConnection simula uma conexao real
type simulatedConnection struct {
	name      string
	config    ConnectionConfig
	createdAt time.Time
}

func newSimulatedConnection(config ConnectionConfig) *simulatedConnection {
	fmt.Printf("    [FACTORY] Criando nova conexao: %s\n", config.CacheKey())
	// Simula tempo de conexao
	time.Sleep(100 * time.Millisecond)

	return &simulatedConnection{
		name:      config.CacheKey(),
		config:    config,
		createdAt: time.Now(),
	}
}

func (c *simulatedConnection) Name() string { return c.name }

func (c *simulatedConnection) Ping(_ context.Context) error {
	fmt.Printf("    [PING] %s — OK (criada ha %v)\n", c.name, time.Since(c.createdAt).Round(time.Millisecond))
	return nil
}

func (c *simulatedConnection) Close() error {
	fmt.Printf("    [CLOSE] %s\n", c.name)
	return nil
}

// ============================================================
// 3. FACTORY COM DOUBLE-CHECK LOCKING
// ============================================================

// defaultFactory implementa ServiceFactory com cache thread-safe
type defaultFactory struct {
	connections   map[string]Connection
	connectionsMu sync.RWMutex
}

func NewServiceFactory() ServiceFactory {
	return &defaultFactory{
		connections: make(map[string]Connection),
	}
}

func (f *defaultFactory) GetOrCreate(ctx context.Context, config ConnectionConfig) (Connection, error) {
	key := config.CacheKey()

	// PASSO 1: Tentar ler do cache (read lock — rapido, multiplos leitores)
	f.connectionsMu.RLock()
	if conn, ok := f.connections[key]; ok {
		f.connectionsMu.RUnlock()
		fmt.Printf("    [CACHE HIT] Reutilizando: %s\n", key)
		return conn, nil
	}
	f.connectionsMu.RUnlock()

	// PASSO 2: Nao encontrou — adquirir write lock
	f.connectionsMu.Lock()
	defer f.connectionsMu.Unlock()

	// PASSO 3: DOUBLE-CHECK — outra goroutine pode ter criado enquanto esperavamos o lock
	if conn, ok := f.connections[key]; ok {
		fmt.Printf("    [CACHE HIT] Reutilizando (double-check): %s\n", key)
		return conn, nil
	}

	// PASSO 4: Criar nova conexao
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}

	conn := newSimulatedConnection(config)
	f.connections[key] = conn
	return conn, nil
}

func (f *defaultFactory) Close() error {
	f.connectionsMu.Lock()
	defer f.connectionsMu.Unlock()

	var errs []error
	for key, conn := range f.connections {
		if err := conn.Close(); err != nil {
			errs = append(errs, fmt.Errorf("close %s: %w", key, err))
		}
		delete(f.connections, key)
	}

	if len(errs) > 0 {
		return errors.Join(errs...)
	}
	return nil
}

// ============================================================
// 4. DEMONSTRACAO
// ============================================================

func main() {
	fmt.Println("=== Factory Pattern com Cache Thread-Safe ===\n")

	factory := NewServiceFactory()
	defer factory.Close()

	ctx := context.Background()

	// Configs diferentes
	dbConfig := ConnectionConfig{Type: "postgres", Host: "localhost", Port: 5432, Database: "mydb"}
	cacheConfig := ConnectionConfig{Type: "redis", Host: "localhost", Port: 6379, Database: "0"}

	// --- Primeira chamada: cria conexao ---
	fmt.Println("--- Primeira chamada (deve CRIAR) ---")
	db1, err := factory.GetOrCreate(ctx, dbConfig)
	if err != nil {
		fmt.Printf("ERRO: %v\n", err)
		return
	}
	db1.Ping(ctx)

	// --- Segunda chamada: reutiliza do cache ---
	fmt.Println("\n--- Segunda chamada (deve REUTILIZAR do cache) ---")
	db2, err := factory.GetOrCreate(ctx, dbConfig)
	if err != nil {
		fmt.Printf("ERRO: %v\n", err)
		return
	}
	db2.Ping(ctx)

	// --- Config diferente: cria nova conexao ---
	fmt.Println("\n--- Config diferente (deve CRIAR nova) ---")
	cache, err := factory.GetOrCreate(ctx, cacheConfig)
	if err != nil {
		fmt.Printf("ERRO: %v\n", err)
		return
	}
	cache.Ping(ctx)

	// --- Acesso concorrente: double-check locking em acao ---
	fmt.Println("\n--- Acesso concorrente (10 goroutines, mesma config) ---")
	var wg sync.WaitGroup
	apiConfig := ConnectionConfig{Type: "api", Host: "api.example.com", Port: 443, Database: "v1"}

	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			conn, err := factory.GetOrCreate(ctx, apiConfig)
			if err != nil {
				fmt.Printf("    Goroutine %d: ERRO: %v\n", id, err)
				return
			}
			_ = conn // Todas recebem a mesma instancia
		}(i)
	}
	wg.Wait()
	fmt.Println("    Todas as goroutines terminaram (apenas 1 conexao criada)")

	// --- Cleanup ---
	fmt.Println("\n--- Cleanup (fechar tudo) ---")
	if err := factory.Close(); err != nil {
		fmt.Printf("ERRO no cleanup: %v\n", err)
	}

	fmt.Println("\n" + "---------------------------------------------")
	fmt.Println("PONTO CHAVE — Factory Pattern:")
	fmt.Println("  1. GetOrCreate: cria na primeira vez, reutiliza depois")
	fmt.Println("  2. Double-check locking: RLock -> RUnlock -> Lock -> check again")
	fmt.Println("  3. Close(): limpa todos os recursos ao encerrar")
	fmt.Println("  4. Thread-safe: sync.RWMutex permite leituras concorrentes")
}

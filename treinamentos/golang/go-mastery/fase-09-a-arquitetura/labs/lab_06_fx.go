// =============================================================================
// Lab 06 — Uber FX: DI com Runtime e Lifecycle
// =============================================================================
//
// Neste lab você vai entender como Uber FX funciona.
// FX resolve dependências em runtime e gerencia o lifecycle da aplicação.
//
// Instalação:
//   go get go.uber.org/fx
//
// Nota: Este lab demonstra o PADRÃO e simula o comportamento do FX
// sem a dependência real, para rodar standalone.
//
// Execute: go run lab_06_fx.go
// =============================================================================

package main

import (
	"context"
	"fmt"
)

// =============================================================================
// Simulação do FX Lifecycle
// =============================================================================

// Hook simula fx.Hook
type Hook struct {
	OnStart func(ctx context.Context) error
	OnStop  func(ctx context.Context) error
}

// Lifecycle simula fx.Lifecycle
type Lifecycle struct {
	hooks []Hook
}

func NewLifecycle() *Lifecycle {
	return &Lifecycle{}
}

func (lc *Lifecycle) Append(hook Hook) {
	lc.hooks = append(lc.hooks, hook)
}

func (lc *Lifecycle) Start(ctx context.Context) error {
	for _, h := range lc.hooks {
		if h.OnStart != nil {
			if err := h.OnStart(ctx); err != nil {
				return err
			}
		}
	}
	return nil
}

func (lc *Lifecycle) Stop(ctx context.Context) error {
	// Stop em ordem reversa (LIFO)
	for i := len(lc.hooks) - 1; i >= 0; i-- {
		if lc.hooks[i].OnStop != nil {
			if err := lc.hooks[i].OnStop(ctx); err != nil {
				fmt.Printf("  [FX] Erro no stop: %v\n", err)
			}
		}
	}
	return nil
}

// =============================================================================
// Providers com Lifecycle Hooks
// =============================================================================

type FXConfig struct {
	DatabaseDSN string
	ServerPort  string
}

type FXDatabase struct {
	dsn       string
	connected bool
}

// Provider com lifecycle: abre conexão no Start, fecha no Stop
func NewFXDatabase(lc *Lifecycle, cfg FXConfig) *FXDatabase {
	db := &FXDatabase{dsn: cfg.DatabaseDSN}

	lc.Append(Hook{
		OnStart: func(ctx context.Context) error {
			fmt.Printf("  [FX] 🟢 Database: conectando a %s\n", db.dsn)
			db.connected = true
			return nil
		},
		OnStop: func(ctx context.Context) error {
			fmt.Printf("  [FX] 🔴 Database: fechando conexão\n")
			db.connected = false
			return nil
		},
	})

	return db
}

type FXCache struct {
	size int
}

func NewFXCache(lc *Lifecycle) *FXCache {
	cache := &FXCache{}

	lc.Append(Hook{
		OnStart: func(ctx context.Context) error {
			fmt.Println("  [FX] 🟢 Cache: inicializando")
			cache.size = 1000
			return nil
		},
		OnStop: func(ctx context.Context) error {
			fmt.Println("  [FX] 🔴 Cache: limpando")
			cache.size = 0
			return nil
		},
	})

	return cache
}

type FXServer struct {
	port string
	db   *FXDatabase
	cache *FXCache
}

func NewFXServer(lc *Lifecycle, cfg FXConfig, db *FXDatabase, cache *FXCache) *FXServer {
	srv := &FXServer{port: cfg.ServerPort, db: db, cache: cache}

	lc.Append(Hook{
		OnStart: func(ctx context.Context) error {
			fmt.Printf("  [FX] 🟢 Server: ouvindo na porta %s\n", srv.port)
			return nil
		},
		OnStop: func(ctx context.Context) error {
			fmt.Printf("  [FX] 🔴 Server: shutdown graceful\n")
			return nil
		},
	})

	return srv
}

// =============================================================================
// Demonstração
// =============================================================================

func main() {
	fmt.Println("=== Uber FX: DI com Runtime e Lifecycle ===")
	fmt.Println()

	// Em FX real, seria:
	//
	// fx.New(
	//     fx.Provide(NewFXDatabase, NewFXCache, NewFXServer),
	//     fx.Invoke(func(srv *FXServer) { /* app started */ }),
	// ).Run()
	//
	// FX resolve o grafo e gerencia Start/Stop automaticamente.

	// Simulação manual do que FX faz:
	lc := NewLifecycle()
	cfg := FXConfig{
		DatabaseDSN: "postgres://localhost:5432/myapp",
		ServerPort:  ":8080",
	}

	// FX resolve providers (ordem determinada pelo grafo de dependências)
	fmt.Println("1. Resolvendo providers (FX faz isso automaticamente):")
	db := NewFXDatabase(lc, cfg)
	cache := NewFXCache(lc)
	_ = NewFXServer(lc, cfg, db, cache)
	fmt.Println()

	// FX executa Start hooks em ordem
	fmt.Println("2. Iniciando (fx.Lifecycle.OnStart em ordem):")
	ctx := context.Background()
	if err := lc.Start(ctx); err != nil {
		fmt.Printf("Erro ao iniciar: %v\n", err)
		return
	}
	fmt.Println()

	// Simular app rodando...
	fmt.Println("3. Aplicação rodando... (Ctrl+C para parar)")
	fmt.Println()

	// FX executa Stop hooks em ordem REVERSA (LIFO)
	fmt.Println("4. Parando (fx.Lifecycle.OnStop em ordem reversa):")
	if err := lc.Stop(ctx); err != nil {
		fmt.Printf("Erro ao parar: %v\n", err)
	}

	fmt.Println()
	fmt.Println("Vantagens do FX:")
	fmt.Println("  - Lifecycle management automático (Start/Stop)")
	fmt.Println("  - Stop em ordem reversa (recursos dependentes fecham primeiro)")
	fmt.Println("  - Detecção de dependências circulares em runtime")
	fmt.Println("  - Usado em projetos grandes (Uber, Cadence/Temporal)")
	fmt.Println()
	fmt.Println("Quando usar FX em vez de Wire ou DI manual:")
	fmt.Println("  - Muitas dependências com lifecycle (conexões, servers, workers)")
	fmt.Println("  - Precisa de graceful shutdown coordenado")
	fmt.Println("  - Projetos com 50+ providers")
}

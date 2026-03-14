// Lab 04 — Dependency Injection sem Framework
// Objetivo: Compor todas as dependencias bottom-up, sem framework de DI.
// Demonstrar como trocar implementacoes facilmente.
//
// Execute: go run lab_04_di.go

package main

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"
)

// ============================================================
// 1. PORTS (Interfaces)
// ============================================================

// Logger define o contrato de logging
type Logger interface {
	Info(msg string, args ...any)
	Error(msg string, args ...any)
}

// Store define o contrato de persistencia
type Store interface {
	Save(ctx context.Context, key string, value any) error
	Get(ctx context.Context, key string) (any, error)
	List(ctx context.Context) (map[string]any, error)
}

// Notifier define o contrato de notificacao
type Notifier interface {
	Send(ctx context.Context, to, subject, body string) error
}

// ============================================================
// 2. ADAPTERS — Implementacoes concretas
// ============================================================

// --- Logger: Console ---
type consoleLogger struct {
	prefix string
}

func NewConsoleLogger(prefix string) Logger {
	return &consoleLogger{prefix: prefix}
}

func (l *consoleLogger) Info(msg string, args ...any) {
	fmt.Printf("[%s] INFO: %s %v\n", l.prefix, msg, args)
}

func (l *consoleLogger) Error(msg string, args ...any) {
	fmt.Printf("[%s] ERROR: %s %v\n", l.prefix, msg, args)
}

// --- Store: In-Memory ---
type memoryStore struct {
	mu   sync.RWMutex
	data map[string]any
}

func NewMemoryStore() Store {
	return &memoryStore{data: make(map[string]any)}
}

func (s *memoryStore) Save(_ context.Context, key string, value any) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data[key] = value
	return nil
}

func (s *memoryStore) Get(_ context.Context, key string) (any, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	v, ok := s.data[key]
	if !ok {
		return nil, fmt.Errorf("key not found: %s", key)
	}
	return v, nil
}

func (s *memoryStore) List(_ context.Context) (map[string]any, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make(map[string]any, len(s.data))
	for k, v := range s.data {
		result[k] = v
	}
	return result, nil
}

// --- Notifier: Console (simula envio) ---
type consoleNotifier struct {
	logger Logger
}

func NewConsoleNotifier(logger Logger) Notifier {
	return &consoleNotifier{logger: logger}
}

func (n *consoleNotifier) Send(_ context.Context, to, subject, body string) error {
	n.logger.Info(fmt.Sprintf("Enviando para %s: [%s] %s", to, subject, body))
	return nil
}

// --- Notifier: Slack (outra implementacao) ---
type slackNotifier struct {
	logger  Logger
	webhook string
}

func NewSlackNotifier(logger Logger, webhook string) Notifier {
	return &slackNotifier{logger: logger, webhook: webhook}
}

func (n *slackNotifier) Send(_ context.Context, to, subject, body string) error {
	n.logger.Info(fmt.Sprintf("Slack [%s] -> #%s: %s — %s", n.webhook, to, subject, body))
	return nil
}

// ============================================================
// 3. SERVICO DE DOMINIO — Depende das interfaces
// ============================================================

// OrderService processa pedidos usando as dependencias injetadas
type OrderService struct {
	logger   Logger
	store    Store
	notifier Notifier
}

// NewOrderService recebe todas as dependencias por construtor
func NewOrderService(logger Logger, store Store, notifier Notifier) *OrderService {
	return &OrderService{
		logger:   logger,
		store:    store,
		notifier: notifier,
	}
}

func (s *OrderService) CreateOrder(ctx context.Context, customerEmail, product string, qty int) error {
	orderID := fmt.Sprintf("order-%d", time.Now().UnixNano())
	s.logger.Info("Criando pedido", "id", orderID, "product", product)

	// Salvar no store
	order := map[string]any{
		"id":       orderID,
		"customer": customerEmail,
		"product":  product,
		"qty":      qty,
		"status":   "created",
	}

	if err := s.store.Save(ctx, orderID, order); err != nil {
		s.logger.Error("Falha ao salvar", "error", err)
		return err
	}

	// Notificar cliente
	subject := fmt.Sprintf("Pedido %s confirmado", orderID)
	body := fmt.Sprintf("Seu pedido de %dx %s foi confirmado!", qty, product)

	if err := s.notifier.Send(ctx, customerEmail, subject, body); err != nil {
		s.logger.Error("Falha ao notificar", "error", err)
		// Nao retorna erro — pedido ja foi salvo
	}

	s.logger.Info("Pedido criado com sucesso", "id", orderID)
	return nil
}

func (s *OrderService) ListOrders(ctx context.Context) {
	orders, err := s.store.List(ctx)
	if err != nil {
		s.logger.Error("Falha ao listar", "error", err)
		return
	}

	s.logger.Info(fmt.Sprintf("Total de pedidos: %d", len(orders)))
	for id := range orders {
		s.logger.Info(fmt.Sprintf("  - %s", id))
	}
}

// ============================================================
// 4. COMPOSICAO — A "main" monta tudo (DI manual)
// ============================================================

func main() {
	fmt.Println("=== Dependency Injection sem Framework ===\n")
	ctx := context.Background()

	// ---- Config 1: Ambiente de DESENVOLVIMENTO ----
	fmt.Println("--- Configuracao: Desenvolvimento ---")
	fmt.Println(strings.Repeat("-", 50))
	{
		// Criar dependencias bottom-up
		logger := NewConsoleLogger("DEV")
		store := NewMemoryStore()
		notifier := NewConsoleNotifier(logger) // Console notifier para dev

		// Injetar no servico
		service := NewOrderService(logger, store, notifier)

		// Usar
		service.CreateOrder(ctx, "dev@test.com", "Go Book", 1)
		service.ListOrders(ctx)
	}

	fmt.Println()

	// ---- Config 2: Ambiente de PRODUCAO (trocar notifier) ----
	fmt.Println("--- Configuracao: Producao (Slack) ---")
	fmt.Println(strings.Repeat("-", 50))
	{
		// MESMOS tipos, implementacao DIFERENTE
		logger := NewConsoleLogger("PROD")
		store := NewMemoryStore() // Em prod seria PostgreSQL
		notifier := NewSlackNotifier(logger, "https://hooks.slack.com/xxx")

		// MESMO servico, comportamento DIFERENTE
		service := NewOrderService(logger, store, notifier)

		service.CreateOrder(ctx, "cliente@empresa.com", "Go Mastery", 5)
		service.ListOrders(ctx)
	}

	fmt.Println("\n" + "---------------------------------------------")
	fmt.Println("PONTO CHAVE — Dependency Injection:")
	fmt.Println("  1. Dependencias sao INTERFACES, nao structs concretas")
	fmt.Println("  2. Injecao por CONSTRUTOR: NewOrderService(logger, store, notifier)")
	fmt.Println("  3. Composicao na RAIZ (main): monta tudo de baixo para cima")
	fmt.Println("  4. Para trocar implementacao: mude APENAS a composicao")
	fmt.Println("  5. Para testes: injete mocks/stubs das interfaces")
	fmt.Println("  6. NENHUM framework necessario — Go idiomatico!")
}

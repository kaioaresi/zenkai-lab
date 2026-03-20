// =============================================================================
// Exercício 07 — DI Frameworks: Convertendo DI Manual para Wire ou FX
// =============================================================================
//
// Dificuldade: Difícil
//
// Você tem uma aplicação com DI manual (composition root). Sua missão:
// converter para usar Google Wire OU Uber FX (escolha um).
//
// A aplicação é um mini serviço de notificações com:
// - Config (configuração)
// - NotificationStore (persistência)
// - EmailSender (envio de email)
// - SlackSender (envio para Slack)
// - NotificationService (lógica de negócio)
// - NotificationHandler (HTTP)
// - Server (HTTP server)
//
// Tarefas:
// 1. Analise o grafo de dependências abaixo
// 2. Escolha Wire ou FX
// 3. Converta o composition root para usar o framework escolhido
// 4. Adicione lifecycle hooks onde fizer sentido (para FX)
// 5. Teste que a aplicação funciona da mesma forma
//
// Grafo de dependências:
//   Config ─┬─> NotificationStore ──> NotificationService ──> NotificationHandler ──> Server
//           ├─> EmailSender ─────────────────┘
//           └─> SlackSender ─────────────────┘
//
// Dicas:
// - Wire: crie wire.go com //go:build wireinject, rode wire ./...
// - FX: use fx.Provide para cada provider, fx.Invoke para o server
// - Para FX, adicione OnStart/OnStop no Store (simula conexão com banco)
// - Para FX, adicione OnStart/OnStop no Server (graceful shutdown)
//
// Execute: go run ex_07_di_frameworks.go
// =============================================================================

package main

import (
	"context"
	"fmt"
	"net/http"
)

// =============================================================================
// Config
// =============================================================================

type NotifConfig struct {
	StoreType   string // "memory" ou "postgres"
	SMTPHost    string
	SlackWebhook string
	ServerPort  string
}

func NewNotifConfig() NotifConfig {
	return NotifConfig{
		StoreType:   "memory",
		SMTPHost:    "smtp.example.com",
		SlackWebhook: "https://hooks.slack.com/xxx",
		ServerPort:  ":8080",
	}
}

// =============================================================================
// Store
// =============================================================================

type Notification struct {
	ID      string
	Channel string // "email" ou "slack"
	To      string
	Message string
	Sent    bool
}

type NotificationStore interface {
	Save(ctx context.Context, n *Notification) error
	List(ctx context.Context) ([]Notification, error)
}

type memoryNotifStore struct {
	notifications []Notification
}

func NewMemoryNotifStore() NotificationStore {
	fmt.Println("  [DI] Criando MemoryNotifStore")
	return &memoryNotifStore{}
}

func (s *memoryNotifStore) Save(ctx context.Context, n *Notification) error {
	s.notifications = append(s.notifications, *n)
	return nil
}

func (s *memoryNotifStore) List(ctx context.Context) ([]Notification, error) {
	return s.notifications, nil
}

// =============================================================================
// Senders
// =============================================================================

type Sender interface {
	Send(ctx context.Context, to, message string) error
}

type EmailSender struct {
	host string
}

func NewEmailSender(cfg NotifConfig) *EmailSender {
	fmt.Printf("  [DI] Criando EmailSender (SMTP: %s)\n", cfg.SMTPHost)
	return &EmailSender{host: cfg.SMTPHost}
}

func (s *EmailSender) Send(ctx context.Context, to, message string) error {
	fmt.Printf("  📧 Email para %s: %s\n", to, message)
	return nil
}

type SlackSender struct {
	webhook string
}

func NewSlackSender(cfg NotifConfig) *SlackSender {
	fmt.Printf("  [DI] Criando SlackSender (webhook: %s)\n", cfg.SlackWebhook)
	return &SlackSender{webhook: cfg.SlackWebhook}
}

func (s *SlackSender) Send(ctx context.Context, to, message string) error {
	fmt.Printf("  💬 Slack para %s: %s\n", to, message)
	return nil
}

// =============================================================================
// Service
// =============================================================================

type NotificationService struct {
	store NotificationStore
	email *EmailSender
	slack *SlackSender
}

func NewNotificationService(store NotificationStore, email *EmailSender, slack *SlackSender) *NotificationService {
	fmt.Println("  [DI] Criando NotificationService")
	return &NotificationService{store: store, email: email, slack: slack}
}

func (s *NotificationService) Notify(ctx context.Context, channel, to, message string) error {
	n := &Notification{
		ID:      fmt.Sprintf("n-%d", len(channel)),
		Channel: channel,
		To:      to,
		Message: message,
	}

	if err := s.store.Save(ctx, n); err != nil {
		return err
	}

	switch channel {
	case "email":
		return s.email.Send(ctx, to, message)
	case "slack":
		return s.slack.Send(ctx, to, message)
	default:
		return fmt.Errorf("canal desconhecido: %s", channel)
	}
}

// =============================================================================
// Handler
// =============================================================================

type NotificationHandler struct {
	svc *NotificationService
}

func NewNotificationHandler(svc *NotificationService) *NotificationHandler {
	fmt.Println("  [DI] Criando NotificationHandler")
	return &NotificationHandler{svc: svc}
}

func (h *NotificationHandler) HandleNotify(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	err := h.svc.Notify(ctx, "email", "user@example.com", "Hello from handler!")
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	w.WriteHeader(200)
	fmt.Fprint(w, "OK")
}

// =============================================================================
// DI Manual (Composition Root) — CONVERTA ISSO
// =============================================================================

func setupApp() *NotificationHandler {
	fmt.Println("=== DI Manual (Composition Root) ===")

	// TODO: Converta este bloco para usar Wire OU FX
	cfg := NewNotifConfig()
	store := NewMemoryNotifStore()
	email := NewEmailSender(cfg)
	slack := NewSlackSender(cfg)
	svc := NewNotificationService(store, email, slack)
	handler := NewNotificationHandler(svc)

	return handler
}

// =============================================================================
// Main
// =============================================================================

func main() {
	handler := setupApp()

	fmt.Println()
	fmt.Println("Testando:")
	ctx := context.Background()
	_ = handler.svc.Notify(ctx, "email", "alice@example.com", "Deploy v1.2.3 completo")
	_ = handler.svc.Notify(ctx, "slack", "#deploys", "Deploy v1.2.3 completo")

	fmt.Println()
	fmt.Println("TODO: Converta setupApp() para usar Wire ou FX")
	fmt.Println()
	fmt.Println("Opção A — Wire:")
	fmt.Println("  1. Crie wire.go com //go:build wireinject")
	fmt.Println("  2. Use wire.Build(NewNotifConfig, NewMemoryNotifStore, ...)")
	fmt.Println("  3. Rode: wire ./...")
	fmt.Println()
	fmt.Println("Opção B — FX:")
	fmt.Println("  1. Use fx.New(fx.Provide(...), fx.Invoke(...))")
	fmt.Println("  2. Adicione lifecycle hooks no Store (Open/Close)")
	fmt.Println("  3. Adicione lifecycle hooks no Server (Start/Shutdown)")
}

// =============================================================================
// Exercício 09 — Testify + gomock: Testando um Service de Alertas
// =============================================================================
//
// Dificuldade: Difícil
//
// Você tem um AlertService que recebe alertas, classifica por severidade,
// e notifica canais diferentes dependendo da severidade.
//
// Sua missão: escrever testes usando testify (assert/require) e mocks
// para verificar o comportamento correto do service.
//
// O que testar:
// 1. Alerta "critical" deve salvar + notificar canal #critical + notificar canal #all
// 2. Alerta "warning" deve salvar + notificar apenas canal #all
// 3. Alerta "info" deve salvar + NÃO notificar
// 4. Se o repository falhar, deve retornar erro e NÃO notificar
// 5. Se a notificação falhar, deve retornar o alerta (notificação é best-effort)
//
// Dicas:
// - Use require.NoError/require.Error para pré-condições
// - Use assert para validações de campos
// - Conte as chamadas ao mock para verificar comportamento
// - Verifique os argumentos passados aos mocks
//
// Teste: go test -v ex_09_testify_gomock.go ex_09_testify_gomock_test.go
// =============================================================================

package main

import (
	"context"
	"fmt"
	"time"
)

// =============================================================================
// Domain
// =============================================================================

type Severity string

const (
	SeverityCritical Severity = "critical"
	SeverityWarning  Severity = "warning"
	SeverityInfo     Severity = "info"
)

type Alert struct {
	ID        string
	Name      string
	Severity  Severity
	Message   string
	Source    string
	CreatedAt time.Time
}

// =============================================================================
// Ports (Interfaces)
// =============================================================================

type AlertRepository interface {
	Save(ctx context.Context, alert *Alert) error
	FindByID(ctx context.Context, id string) (*Alert, error)
}

type Notifier interface {
	Notify(ctx context.Context, channel string, alert *Alert) error
}

// =============================================================================
// Service
// =============================================================================

type AlertService struct {
	repo     AlertRepository
	notifier Notifier
}

func NewAlertService(repo AlertRepository, notifier Notifier) *AlertService {
	return &AlertService{repo: repo, notifier: notifier}
}

func (s *AlertService) ProcessAlert(ctx context.Context, name string, severity Severity, message, source string) (*Alert, error) {
	alert := &Alert{
		ID:        fmt.Sprintf("alert-%d", time.Now().UnixNano()),
		Name:      name,
		Severity:  severity,
		Message:   message,
		Source:    source,
		CreatedAt: time.Now(),
	}

	if err := s.repo.Save(ctx, alert); err != nil {
		return nil, fmt.Errorf("falha ao salvar alerta: %w", err)
	}

	// Notificação por severidade (best-effort — falha não bloqueia)
	switch severity {
	case SeverityCritical:
		_ = s.notifier.Notify(ctx, "#critical", alert)
		_ = s.notifier.Notify(ctx, "#all", alert)
	case SeverityWarning:
		_ = s.notifier.Notify(ctx, "#all", alert)
	case SeverityInfo:
		// Info não notifica
	}

	return alert, nil
}

// =============================================================================
// Lab 06 — gomock: Mocking com Code Generation
// =============================================================================
//
// Neste lab você vai aprender a usar gomock para gerar mocks automaticamente
// e verificar como dependências são chamadas nos testes.
//
// Instalação:
//   go install go.uber.org/mock/mockgen@latest
//
// Nota: Este lab demonstra o PADRÃO de uso. Em um projeto real, os mocks
// seriam gerados em arquivos separados com mockgen.
//
// Execute: go test -v lab_06_gomock.go lab_06_gomock_test.go
// =============================================================================

package main

import (
	"context"
	"fmt"
	"time"
)

// =============================================================================
// Interfaces (Ports) — normalmente em internal/ports/
// =============================================================================

// NotificationSender é a interface que nosso service usa para enviar notificações
type NotificationSender interface {
	Send(ctx context.Context, channel, message string) error
}

// DeployRepository é a interface para persistência de deploys
type DeployRepository interface {
	Save(ctx context.Context, deploy *DeployRecord) error
	FindByID(ctx context.Context, id string) (*DeployRecord, error)
	ListByService(ctx context.Context, service string) ([]DeployRecord, error)
}

// =============================================================================
// Domain
// =============================================================================

type DeployRecord struct {
	ID        string
	Service   string
	Version   string
	Env       string
	Status    string
	CreatedAt time.Time
}

// =============================================================================
// Service — a camada que vamos testar
// =============================================================================

type DeployService struct {
	repo     DeployRepository
	notifier NotificationSender
}

func NewDeployService(repo DeployRepository, notifier NotificationSender) *DeployService {
	return &DeployService{repo: repo, notifier: notifier}
}

func (s *DeployService) CreateDeploy(ctx context.Context, service, version, env string) (*DeployRecord, error) {
	deploy := &DeployRecord{
		ID:        fmt.Sprintf("%s-%s-%d", service, env, time.Now().UnixMilli()),
		Service:   service,
		Version:   version,
		Env:       env,
		Status:    "pending",
		CreatedAt: time.Now(),
	}

	if err := s.repo.Save(ctx, deploy); err != nil {
		return nil, fmt.Errorf("falha ao salvar deploy: %w", err)
	}

	// Notifica apenas em prod
	if env == "prod" {
		msg := fmt.Sprintf("🚀 Deploy %s v%s em PROD iniciado", service, version)
		if err := s.notifier.Send(ctx, "#deploys", msg); err != nil {
			// Falha na notificação não bloqueia o deploy
			fmt.Printf("aviso: falha ao notificar: %v\n", err)
		}
	}

	return deploy, nil
}

func (s *DeployService) GetDeploy(ctx context.Context, id string) (*DeployRecord, error) {
	deploy, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("deploy não encontrado: %w", err)
	}
	return deploy, nil
}

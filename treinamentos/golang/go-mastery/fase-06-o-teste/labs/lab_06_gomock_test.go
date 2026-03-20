// =============================================================================
// Lab 06 — Testes com gomock
// =============================================================================
//
// Este arquivo demonstra como usar gomock para verificar chamadas a dependências.
//
// Em um projeto real, os mocks seriam gerados assim:
//   mockgen -source=internal/ports/repository.go \
//           -destination=internal/mocks/mock_repository.go \
//           -package=mocks
//
// Aqui usamos mocks manuais que seguem o mesmo padrão do gomock para demonstração.
//
// Execute: go test -v lab_06_gomock.go lab_06_gomock_test.go
// =============================================================================

package main

import (
	"context"
	"fmt"
	"testing"
)

// =============================================================================
// Mocks Manuais (em projeto real, gerados com mockgen)
// =============================================================================

// MockDeployRepository simula o comportamento de um gomock gerado
type MockDeployRepository struct {
	SaveFunc          func(ctx context.Context, deploy *DeployRecord) error
	FindByIDFunc      func(ctx context.Context, id string) (*DeployRecord, error)
	ListByServiceFunc func(ctx context.Context, service string) ([]DeployRecord, error)

	// Contadores de chamadas (gomock faz isso automaticamente)
	SaveCalls    int
	FindCalls    int
	ListCalls    int
}

func (m *MockDeployRepository) Save(ctx context.Context, deploy *DeployRecord) error {
	m.SaveCalls++
	if m.SaveFunc != nil {
		return m.SaveFunc(ctx, deploy)
	}
	return nil
}

func (m *MockDeployRepository) FindByID(ctx context.Context, id string) (*DeployRecord, error) {
	m.FindCalls++
	if m.FindByIDFunc != nil {
		return m.FindByIDFunc(ctx, id)
	}
	return nil, fmt.Errorf("not found")
}

func (m *MockDeployRepository) ListByService(ctx context.Context, service string) ([]DeployRecord, error) {
	m.ListCalls++
	if m.ListByServiceFunc != nil {
		return m.ListByServiceFunc(ctx, service)
	}
	return nil, nil
}

// MockNotificationSender simula o NotificationSender
type MockNotificationSender struct {
	SendFunc  func(ctx context.Context, channel, message string) error
	SendCalls int
	LastChannel string
	LastMessage string
}

func (m *MockNotificationSender) Send(ctx context.Context, channel, message string) error {
	m.SendCalls++
	m.LastChannel = channel
	m.LastMessage = message
	if m.SendFunc != nil {
		return m.SendFunc(ctx, channel, message)
	}
	return nil
}

// =============================================================================
// Testes
// =============================================================================

func TestDeployService_CreateDeploy_Success(t *testing.T) {
	mockRepo := &MockDeployRepository{}
	mockNotifier := &MockNotificationSender{}

	svc := NewDeployService(mockRepo, mockNotifier)

	deploy, err := svc.CreateDeploy(context.Background(), "api", "v1.0.0", "dev")

	if err != nil {
		t.Fatalf("esperava sucesso, got: %v", err)
	}
	if deploy == nil {
		t.Fatal("deploy não deveria ser nil")
	}
	if deploy.Service != "api" {
		t.Errorf("service = %q, want %q", deploy.Service, "api")
	}
	if deploy.Status != "pending" {
		t.Errorf("status = %q, want %q", deploy.Status, "pending")
	}

	// Verificar que repo.Save foi chamado exatamente 1 vez
	if mockRepo.SaveCalls != 1 {
		t.Errorf("repo.Save chamado %d vezes, esperava 1", mockRepo.SaveCalls)
	}

	// Verificar que notificação NÃO foi enviada (não é prod)
	if mockNotifier.SendCalls != 0 {
		t.Errorf("notifier.Send chamado %d vezes, esperava 0 (não é prod)", mockNotifier.SendCalls)
	}
}

func TestDeployService_CreateDeploy_ProdNotification(t *testing.T) {
	mockRepo := &MockDeployRepository{}
	mockNotifier := &MockNotificationSender{}

	svc := NewDeployService(mockRepo, mockNotifier)

	_, err := svc.CreateDeploy(context.Background(), "api", "v2.0.0", "prod")
	if err != nil {
		t.Fatalf("esperava sucesso, got: %v", err)
	}

	// Em prod, notificação DEVE ser enviada
	if mockNotifier.SendCalls != 1 {
		t.Errorf("notifier.Send chamado %d vezes, esperava 1 (é prod)", mockNotifier.SendCalls)
	}
	if mockNotifier.LastChannel != "#deploys" {
		t.Errorf("canal = %q, esperava %q", mockNotifier.LastChannel, "#deploys")
	}
}

func TestDeployService_CreateDeploy_RepoError(t *testing.T) {
	mockRepo := &MockDeployRepository{
		SaveFunc: func(ctx context.Context, deploy *DeployRecord) error {
			return fmt.Errorf("connection refused")
		},
	}
	mockNotifier := &MockNotificationSender{}

	svc := NewDeployService(mockRepo, mockNotifier)

	deploy, err := svc.CreateDeploy(context.Background(), "api", "v1.0.0", "prod")

	if err == nil {
		t.Fatal("esperava erro, got nil")
	}
	if deploy != nil {
		t.Error("deploy deveria ser nil quando há erro")
	}
	// Notificação NÃO deve ser enviada quando repo falha
	if mockNotifier.SendCalls != 0 {
		t.Errorf("notifier.Send não deveria ser chamado quando repo falha")
	}
}

func TestDeployService_GetDeploy_Found(t *testing.T) {
	expected := &DeployRecord{ID: "api-prod-123", Service: "api", Version: "v1"}
	mockRepo := &MockDeployRepository{
		FindByIDFunc: func(ctx context.Context, id string) (*DeployRecord, error) {
			if id == "api-prod-123" {
				return expected, nil
			}
			return nil, fmt.Errorf("not found: %s", id)
		},
	}
	mockNotifier := &MockNotificationSender{}

	svc := NewDeployService(mockRepo, mockNotifier)

	deploy, err := svc.GetDeploy(context.Background(), "api-prod-123")

	if err != nil {
		t.Fatalf("esperava sucesso, got: %v", err)
	}
	if deploy.ID != expected.ID {
		t.Errorf("ID = %q, want %q", deploy.ID, expected.ID)
	}
	if mockRepo.FindCalls != 1 {
		t.Errorf("FindByID chamado %d vezes, esperava 1", mockRepo.FindCalls)
	}
}

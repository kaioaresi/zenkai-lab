// =============================================================================
// Exercício 09 — Testes (TODO: implemente)
// =============================================================================
//
// Implemente os testes abaixo usando mocks e assertions.
//
// Execute: go test -v ex_09_testify_gomock.go ex_09_testify_gomock_test.go
// =============================================================================

package main

import (
	"context"
	"testing"
)

// =============================================================================
// Mocks — crie seus mocks aqui
// =============================================================================

// TODO: Crie MockAlertRepository que implementa AlertRepository
// - Deve registrar quantas vezes Save foi chamado
// - Deve permitir configurar o erro retornado por Save
// - Deve registrar o último alerta salvo

// TODO: Crie MockNotifier que implementa Notifier
// - Deve registrar quantas vezes Notify foi chamado
// - Deve registrar todos os canais notificados (em ordem)
// - Deve permitir configurar o erro retornado por Notify

// =============================================================================
// Testes — implemente cada um
// =============================================================================

func TestProcessAlert_Critical(t *testing.T) {
	// TODO: Alerta critical deve:
	// 1. Salvar no repo (1 chamada)
	// 2. Notificar #critical E #all (2 chamadas)
	// 3. Retornar o alerta sem erro
	// 4. Alerta deve ter Name, Severity, Message corretos
	_ = context.Background()
	t.Skip("TODO: implemente este teste")
}

func TestProcessAlert_Warning(t *testing.T) {
	// TODO: Alerta warning deve:
	// 1. Salvar no repo (1 chamada)
	// 2. Notificar APENAS #all (1 chamada)
	// 3. Retornar o alerta sem erro
	t.Skip("TODO: implemente este teste")
}

func TestProcessAlert_Info(t *testing.T) {
	// TODO: Alerta info deve:
	// 1. Salvar no repo (1 chamada)
	// 2. NÃO notificar (0 chamadas)
	// 3. Retornar o alerta sem erro
	t.Skip("TODO: implemente este teste")
}

func TestProcessAlert_RepoError(t *testing.T) {
	// TODO: Quando repo.Save falha:
	// 1. Deve retornar erro
	// 2. Alerta retornado deve ser nil
	// 3. Notifier NÃO deve ser chamado
	t.Skip("TODO: implemente este teste")
}

func TestProcessAlert_NotifierError_BestEffort(t *testing.T) {
	// TODO: Quando notifier.Notify falha:
	// 1. Deve retornar o alerta normalmente (sem erro)
	// 2. Repo.Save deve ter sido chamado
	// 3. Notifier.Notify deve ter sido chamado (tentou notificar)
	t.Skip("TODO: implemente este teste")
}

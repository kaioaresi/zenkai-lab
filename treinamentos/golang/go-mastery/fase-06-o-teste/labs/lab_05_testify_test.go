// =============================================================================
// Lab 05 — Testes com Testify
// =============================================================================
//
// Este arquivo demonstra o uso de testify/assert e testify/require.
// Compare com os testes manuais dos labs anteriores.
//
// Execute: go test -v lab_05_testify.go lab_05_testify_test.go
// =============================================================================

package main

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// =============================================================================
// 1. require para pré-condições, assert para validações
// =============================================================================

func TestNewDeploy_Success(t *testing.T) {
	deploy, err := NewDeploy("api-gateway", "v1.2.3", "prod")

	// require: se falhar aqui, não faz sentido continuar
	require.NoError(t, err)
	require.NotNil(t, deploy)

	// assert: validações independentes — todas executam mesmo se uma falhar
	assert.Equal(t, "api-gateway", deploy.Service)
	assert.Equal(t, "v1.2.3", deploy.Version)
	assert.Equal(t, "prod", deploy.Env)
	assert.Equal(t, StatusPending, deploy.Status)
	assert.Contains(t, deploy.ID, "api-gateway")
	assert.Contains(t, deploy.ID, "prod")
	assert.WithinDuration(t, time.Now(), deploy.StartedAt, time.Second)
}

// =============================================================================
// 2. Table-driven tests com testify
// =============================================================================

func TestNewDeploy_Validation(t *testing.T) {
	tests := []struct {
		name    string
		service string
		version string
		env     string
		wantErr string
	}{
		{
			name:    "service vazio",
			service: "",
			version: "v1",
			env:     "prod",
			wantErr: "service é obrigatório",
		},
		{
			name:    "version vazio",
			service: "api",
			version: "",
			env:     "prod",
			wantErr: "version é obrigatório",
		},
		{
			name:    "env inválido",
			service: "api",
			version: "v1",
			env:     "invalid",
			wantErr: "env inválido",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			deploy, err := NewDeploy(tt.service, tt.version, tt.env)

			require.Error(t, err)
			assert.Nil(t, deploy)
			assert.ErrorContains(t, err, tt.wantErr)
		})
	}
}

// =============================================================================
// 3. Assertions avançadas
// =============================================================================

func TestDeploy_ToJSON(t *testing.T) {
	deploy, err := NewDeploy("auth-service", "v2.0.0", "staging")
	require.NoError(t, err)

	jsonStr, err := deploy.ToJSON()
	require.NoError(t, err)

	// JSONEq compara semanticamente (ignora espaços, ordem de chaves)
	assert.Contains(t, jsonStr, `"service":"auth-service"`)
	assert.Contains(t, jsonStr, `"version":"v2.0.0"`)
	assert.Contains(t, jsonStr, `"env":"staging"`)
	assert.Contains(t, jsonStr, `"status":"pending"`)
}

func TestDeploy_Tags(t *testing.T) {
	deploy, err := NewDeploy("api", "v1", "dev")
	require.NoError(t, err)

	deploy.Tags = []string{"hotfix", "critical", "reviewed"}

	// ElementsMatch — mesmos elementos, qualquer ordem
	assert.ElementsMatch(t, []string{"critical", "reviewed", "hotfix"}, deploy.Tags)

	// Len — verifica tamanho
	assert.Len(t, deploy.Tags, 3)

	// Contains funciona em slices também
	assert.Contains(t, deploy.Tags, "hotfix")
}

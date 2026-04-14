/*
LAB 5B: Unit Tests de Handlers MCP (Go)
=========================================
Objetivo: Testar handlers individualmente, sem subprocesso.
          Mais rápido e granular que testes de integração.

Rodar:
  go test -v -run TestHandlers

Feynman: "Unit test = testa uma peça isolada.
          Integration test = testa as peças juntas.
          Você precisa dos dois — não é um ou outro."

NOTA DE SETUP:
  Estes testes dependem das funções handleCalcular e handleAnalisarTexto
  definidas no lab_02_server_sdk.go. Para rodar:

  1. Copie (ou symlink) lab_02_server_sdk.go para este diretório, ou
  2. Adapte os imports/paths para o seu servidor do exercício.

  A intenção é que você refatore o handler do seu servidor para ser
  uma função pura testável:
    func handleMinhaFerramenta(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error)

  Funções puras são mais fáceis de testar E de ler. Dois benefícios pelo
  preço de um refactor.
*/
package main

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/mark3labs/mcp-go/mcp"
)

// Helpers para criar CallToolRequest de teste
func makeRequest(args map[string]any) mcp.CallToolRequest {
	argsJSON, _ := json.Marshal(args)
	var req mcp.CallToolRequest
	req.Params.Arguments = args
	_ = argsJSON
	return req
}

// =============================================
// TESTES DOS HANDLERS DO LAB 02
// =============================================

func TestCalcularSoma(t *testing.T) {
	req := makeRequest(map[string]any{"a": 3.0, "b": 4.0, "operacao": "soma"})
	result, err := handleCalcular(context.Background(), req)
	if err != nil {
		t.Fatalf("handler returned error: %v", err)
	}
	if result.IsError {
		t.Fatalf("expected success, got error: %v", result.Content)
	}
	t.Logf("✓ calcular soma: %v", result.Content)
}

func TestCalcularDivisaoPorZero(t *testing.T) {
	req := makeRequest(map[string]any{"a": 10.0, "b": 0.0, "operacao": "divisao"})
	result, err := handleCalcular(context.Background(), req)
	if err != nil {
		t.Fatalf("handler returned error: %v", err)
	}
	// Divisão por zero deve ser isError: true, não panic
	if !result.IsError {
		t.Error("expected isError: true for division by zero")
	}
	t.Logf("✓ divisão por zero: isError=true")
}

func TestCalcularOperacaoInvalida(t *testing.T) {
	req := makeRequest(map[string]any{"a": 1.0, "b": 2.0, "operacao": "modulo"})
	result, err := handleCalcular(context.Background(), req)
	if err != nil {
		t.Fatalf("handler returned error: %v", err)
	}
	if !result.IsError {
		t.Error("expected isError: true for invalid operation")
	}
	t.Logf("✓ operação inválida: isError=true")
}

func TestAnalisarTextoVazio(t *testing.T) {
	req := makeRequest(map[string]any{"texto": ""})
	result, err := handleAnalisarTexto(context.Background(), req)
	if err != nil {
		t.Fatalf("handler returned error: %v", err)
	}
	if !result.IsError {
		t.Error("expected isError: true for empty text")
	}
	t.Logf("✓ texto vazio: isError=true")
}

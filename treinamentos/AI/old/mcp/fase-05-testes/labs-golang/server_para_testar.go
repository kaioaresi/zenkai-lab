/*
Servidor de Exemplo — para os unit tests do lab_05b_unit_test.go
=================================================================
Este arquivo define handlers testáveis para a calculadora e analisador de texto.

Princípio fundamental de testabilidade:
  Handlers são funções puras:
    func(ctx, req) -> (result, error)

  Isso permite unit tests sem subprocesso, sem servidor, sem setup.
  Comparado com integration tests:
    - 100x mais rápidos
    - falham de forma mais precisa (você sabe exatamente o que quebrou)
    - servem como documentação executável do contrato do handler

Rodar os unit tests:
  go test -v -run TestCalcular
  go test -v -run TestAnalisar
  go test -v  # todos os tests deste diretório

Rodar o servidor manualmente (opcional):
  go run server_para_testar.go
*/
package main

import (
	"context"
	"fmt"
	"log"
	"math"
	"strings"
	"unicode"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

func main() {
	s := server.NewMCPServer(
		"lab05-server-para-testar",
		"1.0.0",
		server.WithToolCapabilities(false),
	)

	s.AddTool(
		mcp.NewTool("calcular",
			mcp.WithDescription("Realiza operações matemáticas básicas"),
			mcp.WithNumber("a", mcp.Required(), mcp.Description("Primeiro operando")),
			mcp.WithNumber("b", mcp.Required(), mcp.Description("Segundo operando")),
			mcp.WithString("operacao",
				mcp.Required(),
				mcp.Description("Operação: soma, subtracao, multiplicacao, divisao, potencia"),
				mcp.Enum("soma", "subtracao", "multiplicacao", "divisao", "potencia"),
			),
		),
		handleCalcular,
	)

	s.AddTool(
		mcp.NewTool("analisar_texto",
			mcp.WithDescription("Analisa estatísticas de um texto"),
			mcp.WithString("texto", mcp.Required(), mcp.Description("Texto a analisar")),
		),
		handleAnalisarTexto,
	)

	log.Println("server_para_testar iniciado via stdio...")
	if err := server.ServeStdio(s); err != nil {
		log.Fatalf("Erro: %v", err)
	}
}

// =============================================
// HANDLERS — funções puras, testáveis
// =============================================

func handleCalcular(_ context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	a, err := req.RequireFloat("a")
	if err != nil {
		return mcp.NewToolResultError("'a' deve ser um número"), nil
	}
	b, err := req.RequireFloat("b")
	if err != nil {
		return mcp.NewToolResultError("'b' deve ser um número"), nil
	}
	op, err := req.RequireString("operacao")
	if err != nil {
		return mcp.NewToolResultError("'operacao' é obrigatória"), nil
	}

	var resultado float64
	switch op {
	case "soma":
		resultado = a + b
	case "subtracao":
		resultado = a - b
	case "multiplicacao":
		resultado = a * b
	case "divisao":
		if b == 0 {
			return mcp.NewToolResultError("divisão por zero não é permitida"), nil
		}
		resultado = a / b
	case "potencia":
		resultado = math.Pow(a, b)
	default:
		return mcp.NewToolResultError(fmt.Sprintf("operacao '%s' não suportada", op)), nil
	}

	return mcp.NewToolResultText(fmt.Sprintf("%.6g", resultado)), nil
}

func handleAnalisarTexto(_ context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	texto, err := req.RequireString("texto")
	if err != nil || strings.TrimSpace(texto) == "" {
		return mcp.NewToolResultError("'texto' não pode estar vazio"), nil
	}

	palavras := len(strings.Fields(texto))
	chars := len([]rune(texto))

	frases := 0
	for _, r := range texto {
		if r == '.' || r == '!' || r == '?' {
			frases++
		}
	}
	if frases == 0 {
		frases = 1
	}

	idioma := estimarIdiomaLab05(texto)

	resultado := fmt.Sprintf("Palavras: %d | Caracteres: %d | Frases: %d | Idioma: %s",
		palavras, chars, frases, idioma)
	return mcp.NewToolResultText(resultado), nil
}

func estimarIdiomaLab05(texto string) string {
	texto = strings.ToLower(texto)
	ptScore, enScore := 0, 0

	for _, w := range []string{"ção", "ões", "ão", "para", "com", "que", "não"} {
		if strings.Contains(texto, w) {
			ptScore++
		}
	}
	for _, w := range []string{"the", "and", "that", "with", "from"} {
		if strings.Contains(texto, w) {
			enScore++
		}
	}
	for _, r := range texto {
		if unicode.Is(unicode.Mn, r) {
			ptScore++
		}
	}

	if ptScore > enScore {
		return "Português"
	} else if enScore > ptScore {
		return "Inglês"
	}
	return "Indeterminado"
}

/*
LAB 2B: Error Handling Completo em MCP Go
==========================================
Objetivo: Demonstrar os 4 níveis de erro em MCP e quando usar cada um.

Os 4 níveis de erro em MCP:

  1. VALIDATION ERROR (negócio)
     → mcp.NewToolResultError("msg")
     → IsError: true no resultado — o Claude vê a mensagem e adapta
     → Use quando: argumento inválido, regra de negócio violada

  2. SYSTEM ERROR (interno com detalhe)
     → mcp.NewToolResultErrorFromErr(err)
     → Expõe err.Error() — cuidado com dados sensíveis
     → Use quando: erro de I/O, parse, operação reversível

  3. PROTOCOL ERROR (falha do servidor)
     → return nil, err
     → Encerra o request com erro de protocolo JSON-RPC
     → Use quando: falha irrecuperável do servidor (nunca para negócio)

  4. PANIC RECOVERY (último recurso)
     → server.WithRecovery() no servidor
     → Converte panics em ToolResultError automaticamente
     → Use quando: código legado, dependências não confiáveis

Setup:
  go mod init mcp-lab-02b
  go get github.com/mark3labs/mcp-go@latest

Rodar:
  go run lab_02b_error_handling.go

Feynman: "Cada nível de erro muda o que o Claude pode fazer em seguida.
          Escolha errado e o Claude não consegue corrigir o pedido."
*/
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

func main() {
	// server.WithRecovery() transforma qualquer panic em ToolResultError.
	// Sem ele, um panic derruba o processo inteiro.
	s := server.NewMCPServer(
		"lab02b-error-handling",
		"1.0.0",
		server.WithToolCapabilities(false),
		server.WithRecovery(),
	)

	// =============================================
	// NÍVEL 1: Validation Error
	// =============================================
	// Use: argumento faltando, valor fora do range, regra de negócio
	// Resultado: IsError: true — o Claude recebe a mensagem e pode pedir nova entrada
	s.AddTool(
		mcp.NewTool("demo_validation_error",
			mcp.WithDescription("Demonstra erro de validação — retorna ToolResultError"),
			mcp.WithNumber("valor",
				mcp.Required(),
				mcp.Description("Deve ser positivo — negativo aciona ToolResultError"),
			),
		),
		func(_ context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			valor, err := req.RequireFloat("valor")
			if err != nil {
				// Argumento ausente ou tipo errado → erro de validação
				return mcp.NewToolResultError("'valor' é obrigatório e deve ser número"), nil
			}

			if valor < 0 {
				// Regra de negócio violada → erro de validação
				return mcp.NewToolResultError(
					fmt.Sprintf("'valor' deve ser positivo, recebeu: %.4g", valor),
				), nil
			}

			return mcp.NewToolResultText(fmt.Sprintf("Valor válido: %.4g", valor)), nil
		},
	)

	// =============================================
	// NÍVEL 2: System Error (com detalhe do erro)
	// =============================================
	// Use: operações de I/O, parse, recursos externos
	// Resultado: IsError: true — expõe err.Error() — evite dados sensíveis
	s.AddTool(
		mcp.NewTool("demo_system_error",
			mcp.WithDescription("Tenta ler um arquivo — demonstra NewToolResultErrorFromErr"),
			mcp.WithString("caminho",
				mcp.Required(),
				mcp.Description("Caminho do arquivo a tentar ler"),
			),
		),
		func(_ context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			caminho, err := req.RequireString("caminho")
			if err != nil {
				return mcp.NewToolResultError("'caminho' é obrigatório"), nil
			}

			conteudo, err := os.ReadFile(caminho)
			if err != nil {
				// Erro de sistema: expõe mensagem do erro (ex: "no such file")
				// ATENÇÃO: nunca exponha stack traces ou credenciais aqui
				return mcp.NewToolResultErrorFromErr("erro ao ler arquivo", err), nil
			}

			return mcp.NewToolResultText(
				fmt.Sprintf("Arquivo lido (%d bytes): %s", len(conteudo), caminho),
			), nil
		},
	)

	// =============================================
	// NÍVEL 3: Protocol Error
	// =============================================
	// Use: RARAMENTE — falha irrecuperável do servidor
	// Resultado: erro JSON-RPC — o Claude não consegue continuar
	// NUNCA use para erros de negócio ou validação
	s.AddTool(
		mcp.NewTool("demo_protocol_error",
			mcp.WithDescription("Demonstra quando retornar error do handler — erro de protocolo"),
			mcp.WithString("modo",
				mcp.Required(),
				mcp.Description("Use 'protocolo' para acionar protocol error, outro valor retorna sucesso"),
			),
		),
		func(_ context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			modo, err := req.RequireString("modo")
			if err != nil {
				return mcp.NewToolResultError("'modo' é obrigatório"), nil
			}

			if modo == "protocolo" {
				// Retornar error do handler = falha de protocolo JSON-RPC
				// Use APENAS quando o servidor não consegue processar o request de forma alguma
				return nil, fmt.Errorf("falha interna irrecuperável do servidor")
			}

			return mcp.NewToolResultText("Handler executou com sucesso"), nil
		},
	)

	// =============================================
	// NÍVEL 4: Panic Recovery
	// =============================================
	// server.WithRecovery() intercepta panics e os converte em ToolResultError
	// Sem WithRecovery(), um panic mata o processo stdio inteiro
	s.AddTool(
		mcp.NewTool("demo_panic_recovery",
			mcp.WithDescription("Faz panic intencional — WithRecovery converte em ToolResultError"),
			mcp.WithString("acionar",
				mcp.Required(),
				mcp.Description("Use 'panic' para acionar o panic intencional"),
			),
		),
		func(_ context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			acionar, err := req.RequireString("acionar")
			if err != nil {
				return mcp.NewToolResultError("'acionar' é obrigatório"), nil
			}

			if acionar == "panic" {
				// Sem WithRecovery(), isso derruba o servidor
				// Com WithRecovery(), vira um ToolResultError automaticamente
				panic("panic intencional para demonstração")
			}

			return mcp.NewToolResultText("Nenhum panic acionado"), nil
		},
	)

	// =============================================
	// BÔNUS: BindArguments — validação automática de struct
	// =============================================
	// Use quando há muitos campos — evita repetição de RequireFloat/RequireString
	s.AddTool(
		mcp.NewTool("demo_bind_args",
			mcp.WithDescription("Demonstra req.BindArguments para validação automática de struct"),
			mcp.WithNumber("x", mcp.Required(), mcp.Description("Coordenada X")),
			mcp.WithNumber("y", mcp.Required(), mcp.Description("Coordenada Y")),
			mcp.WithString("label", mcp.Required(), mcp.Description("Nome do ponto")),
		),
		func(_ context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			var args struct {
				X     float64 `json:"x"`
				Y     float64 `json:"y"`
				Label string  `json:"label"`
			}

			// BindArguments faz o parse e type-checking de todos os campos de uma vez
			if err := req.BindArguments(&args); err != nil {
				return mcp.NewToolResultError("argumentos inválidos: " + err.Error()), nil
			}

			if args.Label == "" {
				return mcp.NewToolResultError("'label' não pode estar vazio"), nil
			}

			return mcp.NewToolResultText(
				fmt.Sprintf("Ponto '%s' em (%.4g, %.4g)", args.Label, args.X, args.Y),
			), nil
		},
	)

	log.Println("Servidor lab02b-error-handling iniciado via stdio...")
	if err := server.ServeStdio(s); err != nil {
		log.Fatalf("Erro ao servir stdio: %v", err)
	}
}

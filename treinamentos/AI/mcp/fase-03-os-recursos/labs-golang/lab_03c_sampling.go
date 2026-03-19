/*
LAB 3C: Sampling — O Servidor Pede ao LLM (Go)
===============================================
Objetivo: Demonstrar MCP Sampling — o mecanismo que transforma
          um servidor MCP passivo em um agente com acesso ao LLM.

Fluxo de Sampling:
  1. Claude Code chama tools/call na sua tool
  2. Sua tool (servidor) envia sampling/createMessage ao Claude Code (cliente)
  3. Claude Code MOSTRA ao usuário e pede aprovação (human-in-the-loop)
  4. Com aprovação, Claude Code chama o LLM e retorna o resultado
  5. Sua tool recebe a completion e continua

⚠️  IMPORTANTE (spec MCP):
  "Sampling sempre requer aprovação humana. O cliente DEVE mostrar
   a request ao usuário antes de enviar ao LLM."

Setup:
  go mod init mcp-lab-03c
  go get github.com/mark3labs/mcp-go@latest

Feynman: "Sem Sampling: servidor MCP = calculadora sofisticada.
          Com Sampling: servidor MCP = agente com raciocínio."
*/
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

func main() {
	s := server.NewMCPServer(
		"lab03c-sampling",
		"1.0.0",
		server.WithToolCapabilities(false),
	)

	// Tool que usa Sampling internamente
	s.AddTool(
		mcp.NewTool("analisar_e_resumir",
			mcp.WithDescription("Analisa um texto e usa o LLM (via sampling) para gerar um resumo inteligente"),
			mcp.WithString("texto", mcp.Required(), mcp.Description("Texto a analisar e resumir")),
			mcp.WithString("estilo", mcp.Description("Estilo do resumo: formal, casual, tecnico (default: formal)")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			texto, err := req.RequireString("texto")
			if err != nil || texto == "" {
				return mcp.NewToolResultError("'texto' é obrigatório"), nil
			}
			estilo := req.GetString("estilo", "formal")

			// =============================================
			// SAMPLING: pede ao cliente (Claude Code) que
			// chame o LLM para gerar o resumo
			//
			// TODO: A API de sampling do mcp-go pode variar por versão.
			// Verifique a versão instalada com: go list -m github.com/mark3labs/mcp-go
			//
			// Protocolo wire (JSON-RPC 2.0):
			//   Request:  {"jsonrpc":"2.0","id":1,"method":"sampling/createMessage",
			//              "params":{"messages":[{"role":"user","content":{"type":"text","text":"..."}}],
			//                        "maxTokens":300,"systemPrompt":"..."}}
			//   Response: {"result":{"role":"assistant","content":{"type":"text","text":"resumo"},
			//              "model":"claude-3-5-sonnet"}}
			//
			// Quando disponível, o código seria:
			//   result, err := server.CreateSampleMessage(ctx, mcp.CreateMessageRequest{
			//       Messages: []mcp.SamplingMessage{{
			//           Role:    mcp.RoleUser,
			//           Content: mcp.TextContent{Type: "text", Text: prompt},
			//       }},
			//       MaxTokens:    300,
			//       SystemPrompt: "Você é um especialista em síntese.",
			//   })
			// =============================================

			prompt := fmt.Sprintf("Faça um resumo %s do seguinte texto em no máximo 3 frases:\n\n%s", estilo, texto)

			// Cria a sampling request
			samplingReq := mcp.CreateMessageRequest{
				Messages: []mcp.SamplingMessage{
					{
						Role:    mcp.RoleUser,
						Content: mcp.TextContent{Type: "text", Text: prompt},
					},
				},
				MaxTokens:    300,
				SystemPrompt: "Você é um especialista em síntese e comunicação clara.",
			}

			// Envia ao cliente — o cliente mostra ao usuário e aguarda aprovação
			// O cliente então chama o LLM e nos retorna o resultado
			result, err := server.CreateSampleMessage(ctx, samplingReq)
			if err != nil {
				// Sampling pode falhar se o cliente não suporta ou usuário negou
				return mcp.NewToolResultError(fmt.Sprintf("sampling falhou: %v", err)), nil
			}

			// Extrai o texto da completion
			var resumo string
			if textContent, ok := result.Content.(mcp.TextContent); ok {
				resumo = textContent.Text
			} else {
				resumo = fmt.Sprintf("(conteúdo não-textual: %T)", result.Content)
			}

			resposta := fmt.Sprintf("Resumo (%s) gerado via sampling:\n\n%s\n\n---\nTexto original: %d caracteres | Modelo usado: %s",
				estilo, resumo, len(texto), result.Model)
			return mcp.NewToolResultText(resposta), nil
		},
	)

	log.Println("Servidor lab03c-sampling iniciado...")
	log.Println("ATENÇÃO: Sampling requer aprovação do usuário no Claude Code")
	if err := server.ServeStdio(s); err != nil {
		log.Fatalf("Erro: %v", err)
	}
}

/*
LAB 3B: Prompts MCP (Go)
=========================
Objetivo: Expor Prompts parametrizados via MCP.
          Um Prompt MCP aparece como "/" command no Claude Code.

Setup:
  go mod init mcp-lab-03b
  go get github.com/mark3labs/mcp-go@latest

Feynman: "Um Prompt MCP NÃO é um system prompt.
          É um template que o CLIENT pode invocar, não o servidor.
          O servidor apenas define o template — o cliente decide quando usar."
*/
package main

import (
	"context"
	"fmt"
	"log"
	"strings"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

func main() {
	s := server.NewMCPServer("lab03b-prompts", "1.0.0",
		server.WithPromptCapabilities(false),
	)

	// PROMPT 1: revisar_codigo
	// Aparece no Claude Code como /revisar_codigo
	s.AddPrompt(
		mcp.NewPrompt("revisar_codigo",
			mcp.WithPromptDescription("Revisa código e sugere melhorias de qualidade, performance e segurança"),
			mcp.WithArgument("codigo", mcp.RequiredArgument(), mcp.ArgumentDescription("Código a ser revisado")),
			mcp.WithArgument("linguagem", mcp.ArgumentDescription("Linguagem de programação (ex: go, python, typescript)")),
			mcp.WithArgument("foco", mcp.ArgumentDescription("Foco da revisão: qualidade, performance, segurança ou geral")),
		),
		func(ctx context.Context, req mcp.GetPromptRequest) (*mcp.GetPromptResult, error) {
			codigo := req.Params.Arguments["codigo"]
			linguagem := req.Params.Arguments["linguagem"]
			if linguagem == "" {
				linguagem = "desconhecida"
			}
			foco := req.Params.Arguments["foco"]
			if foco == "" {
				foco = "geral"
			}

			texto := fmt.Sprintf(`Revise o seguinte código %s com foco em %s.

Para cada problema encontrado, forneça:
1. O que está errado
2. Por que é um problema
3. Como corrigir (com código)

Código a revisar:
`+"```"+`%s
%s
`+"```", linguagem, foco, linguagem, codigo)

			return &mcp.GetPromptResult{
				Description: fmt.Sprintf("Revisão de código %s (foco: %s)", linguagem, foco),
				Messages: []mcp.PromptMessage{
					{Role: mcp.RoleUser, Content: mcp.TextContent{Type: "text", Text: texto}},
				},
			}, nil
		},
	)

	// PROMPT 2: gerar_commit_msg
	s.AddPrompt(
		mcp.NewPrompt("gerar_commit_msg",
			mcp.WithPromptDescription("Gera uma mensagem de commit conventional seguindo Conventional Commits"),
			mcp.WithArgument("diff", mcp.RequiredArgument(), mcp.ArgumentDescription("Output do git diff --staged")),
			mcp.WithArgument("contexto", mcp.ArgumentDescription("Contexto adicional sobre a mudança")),
		),
		func(ctx context.Context, req mcp.GetPromptRequest) (*mcp.GetPromptResult, error) {
			diff := req.Params.Arguments["diff"]
			contexto := req.Params.Arguments["contexto"]
			extra := ""
			if contexto != "" {
				extra = "\n\nContexto adicional: " + contexto
			}

			texto := fmt.Sprintf(`Analise o diff e gere uma mensagem de commit no formato Conventional Commits.

Formato: <tipo>(<escopo>): <descrição>

Tipos válidos: feat, fix, docs, style, refactor, test, chore
- feat: nova funcionalidade
- fix: correção de bug
- refactor: refatoração sem mudança de comportamento

Diff:
`+"```diff\n%s\n```%s"+`

Retorne APENAS a mensagem de commit, sem explicação.`, diff, extra)

			return &mcp.GetPromptResult{
				Description: "Gerador de mensagem de commit Conventional Commits",
				Messages: []mcp.PromptMessage{
					{Role: mcp.RoleUser, Content: mcp.TextContent{Type: "text", Text: texto}},
				},
			}, nil
		},
	)

	// PROMPT 3: explicar_erro
	s.AddPrompt(
		mcp.NewPrompt("explicar_erro",
			mcp.WithPromptDescription("Explica uma mensagem de erro e sugere soluções"),
			mcp.WithArgument("erro", mcp.RequiredArgument(), mcp.ArgumentDescription("Mensagem de erro completa (stack trace, logs, etc)")),
			mcp.WithArgument("linguagem", mcp.ArgumentDescription("Linguagem/tecnologia relacionada ao erro")),
		),
		func(ctx context.Context, req mcp.GetPromptRequest) (*mcp.GetPromptResult, error) {
			erro := req.Params.Arguments["erro"]
			linguagem := req.Params.Arguments["linguagem"]

			var sb strings.Builder
			sb.WriteString("Analise este erro e explique:\n\n")
			sb.WriteString("1. O que está causando o erro\n")
			sb.WriteString("2. Por que acontece\n")
			sb.WriteString("3. Como corrigir (solução passo a passo)\n")
			sb.WriteString("4. Como prevenir no futuro\n\n")
			if linguagem != "" {
				sb.WriteString(fmt.Sprintf("Contexto: %s\n\n", linguagem))
			}
			sb.WriteString("Erro:\n```\n")
			sb.WriteString(erro)
			sb.WriteString("\n```")

			return &mcp.GetPromptResult{
				Description: "Explicação e solução de erro",
				Messages: []mcp.PromptMessage{
					{Role: mcp.RoleUser, Content: mcp.TextContent{Type: "text", Text: sb.String()}},
				},
			}, nil
		},
	)

	log.Println("Servidor lab03b-prompts iniciado...")
	log.Println("Os prompts aparecem como /revisar_codigo, /gerar_commit_msg, /explicar_erro no Claude Code")
	if err := server.ServeStdio(s); err != nil {
		log.Fatalf("Erro: %v", err)
	}
}

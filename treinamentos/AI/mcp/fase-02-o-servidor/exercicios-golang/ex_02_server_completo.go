/*
EXERCÍCIO 2: Servidor MCP Completo (Go)
========================================
Desafio: Construa um servidor MCP com mcp-go que:

1. Exponha 3 tools relacionadas a um domínio coerente.
   Sugestões:
   - Gerenciador de tarefas (criar, listar, marcar como feito)
   - Analisador de código Go (contar linhas, detectar funções, complexidade)
   - Ferramenta de criptografia (hash MD5/SHA256, base64 encode/decode)
   - Sistema de cache em memória (set, get, delete, list keys)

2. Cada tool deve ter:
   - inputSchema completo e correto (required fields, tipos, description)
   - Error handling explícito para cada campo inválido
   - Retorno estruturado (não apenas "ok")

3. Estado compartilhado entre tools (ex: lista de tarefas em memória)
   usando um struct como "repositório" local.

4. Conecte ao Claude Code e execute as 3 tools via chat.

5. Checkpoint Feynman:
   Sem olhar o código, explique:
   - Como o Claude descobriu os argumentos certos para chamar sua tool?
   - O que aconteceria se você omitisse o campo "required" no schema?
   - Por que você não usa log.Fatal() dentro de um handler?

Setup:
  go mod init mcp-ex02
  go get github.com/mark3labs/mcp-go@latest

Rodar:
  go run ex_02_server_completo.go
*/
package main

// Imports necessários (descomente conforme for implementando):
//
// import (
//     "context"
//     "fmt"
//     "log"
//     "sync"
//
//     "github.com/mark3labs/mcp-go/mcp"
//     "github.com/mark3labs/mcp-go/server"
// )

// TODO: implemente o servidor aqui
//
// Estrutura sugerida:
//
// type Repositorio struct {
//     mu    sync.Mutex
//     dados map[string]Entidade
// }
//
// func (r *Repositorio) handler1(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
//     r.mu.Lock()
//     defer r.mu.Unlock()
//     // ...
// }

func main() {
	// TODO: construa seu servidor aqui
	// Dica: use server.NewMCPServer("ex02", "1.0.0", server.WithToolCapabilities(false), server.WithRecovery())
	// Depois: server.ServeStdio(s)
}

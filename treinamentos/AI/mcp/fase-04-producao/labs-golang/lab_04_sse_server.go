/*
LAB 4: Servidor MCP via HTTP+SSE (Go)
=======================================
Objetivo: Transformar um servidor MCP stdio em um servidor HTTP+SSE,
          acessível remotamente por múltiplos clientes.

Setup:
  go mod init mcp-lab-04
  go get github.com/mark3labs/mcp-go@latest

Rodar:
  go run lab_04_sse_server.go
  # Escuta em :8080

Testar a conexão SSE:
  # Abre a conexão SSE — você VERÁ o evento endpoint com o sessionId:
  curl -N http://localhost:8080/sse
  # Saída esperada:
  # event: endpoint
  # data: /message?sessionId=abc123
  #
  # IMPORTANTE: copie a URL do evento "endpoint" e use ela para POST.
  # POST /message SEM sessionId retorna erro — use MCP Inspector para testes completos.

Testar com MCP Inspector (recomendado para SSE):
  npx @modelcontextprotocol/inspector http://localhost:8080/sse

Conectar ao Claude Code (.mcp.json):
  {
    "mcpServers": {
      "lab04": {
        "url": "http://localhost:8080/sse"
      }
    }
  }

Feynman: "Por que SSE usa dois endpoints (/sse e /message) em vez de um só?
          O que o SSE resolve que o stdio não resolve?
          Por que o POST /message falha sem sessionId?"
*/
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

func main() {
	port := "8080"
	baseURL := fmt.Sprintf("http://localhost:%s", port)

	// Cria o servidor MCP (mesma API do stdio — o transport muda, não o servidor)
	// WithRecovery protege os handlers de panics — essencial em produção
	s := server.NewMCPServer(
		"lab04-sse",
		"1.0.0",
		server.WithToolCapabilities(false),
		server.WithRecovery(),
	)

	// Tools idênticas ao lab anterior — demonstra que o servidor é agnóstico ao transport
	s.AddTool(
		mcp.NewTool("ping",
			mcp.WithDescription("Retorna pong com timestamp e info do servidor"),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			return mcp.NewToolResultText(fmt.Sprintf(
				"pong — servidor: lab04-sse — timestamp: %s — transport: HTTP/SSE",
				time.Now().Format("2006-01-02T15:04:05Z07:00"),
			)), nil
		},
	)

	s.AddTool(
		mcp.NewTool("info_conexao",
			mcp.WithDescription("Retorna informações sobre a conexão atual"),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			// Em SSE, múltiplos clientes podem estar conectados simultaneamente.
			// Cada request tem seu próprio sessionId (gerenciado pelo SSEServer).
			return mcp.NewToolResultText(fmt.Sprintf(
				"Transport: HTTP+SSE\nBase URL: %s\nSessão iniciada em: %s\n\nDiferença do stdio:\n- Múltiplos clientes simultâneos\n- Autenticação via HTTP headers\n- Funciona através de redes (não só localhost)",
				baseURL,
				time.Now().Format("15:04:05"),
			)), nil
		},
	)

	// =============================================
	// CRIAÇÃO DO SERVIDOR SSE
	// =============================================
	// O SSEServer cria dois endpoints:
	//   GET  /sse     → cliente abre conexão SSE (long-lived)
	//                   servidor envia evento: endpoint /message?sessionId=XYZ
	//   POST /message?sessionId=XYZ → cliente envia mensagens JSON-RPC
	//
	// WithKeepAlive mantém a conexão SSE viva — importante para proxies/load balancers
	sseServer := server.NewSSEServer(s,
		server.WithBaseURL(baseURL),
		server.WithKeepAlive(true),
		server.WithKeepAliveInterval(15*time.Second),
	)

	// =============================================
	// GRACEFUL SHUTDOWN
	// =============================================
	// Essencial em produção: aguarda conexões SSE ativas terminarem.
	// sseServer.Start() bloqueia — rodamos em goroutine para poder capturar sinal.
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)

	go func() {
		log.Printf("Servidor MCP SSE iniciado em %s/sse", baseURL)
		log.Printf("Endpoints:")
		log.Printf("  GET  %s/sse                       — abre conexão SSE", baseURL)
		log.Printf("  POST %s/message?sessionId=<id>    — envia mensagens", baseURL)
		log.Printf("\nTestar: curl -N %s/sse", baseURL)
		log.Printf("MCP Inspector: npx @modelcontextprotocol/inspector %s/sse", baseURL)
		log.Printf("\nConectar ao Claude Code: adicione em .mcp.json:")
		log.Printf(`  {"mcpServers": {"lab04": {"url": "%s/sse"}}}`, baseURL)

		if err := sseServer.Start(":" + port); err != nil {
			log.Printf("SSE server encerrado: %v", err)
		}
	}()

	<-quit
	log.Println("\nEncerrando servidor...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := sseServer.Shutdown(ctx); err != nil {
		log.Printf("Shutdown error: %v", err)
	}

	log.Println("Servidor encerrado.")
}

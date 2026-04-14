/*
LAB 1B: Servidor MCP Minimal — Sem SDK (Go)
===========================================
Objetivo: Implementar um servidor MCP do zero, usando apenas
          stdin/stdout e JSON-RPC 2.0. Sem nenhuma biblioteca MCP.

Rodar:
  go run lab_01b_server_minimal.go

Testar manualmente:
  echo '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2024-11-05","capabilities":{},"clientInfo":{"name":"test","version":"1.0"}}}' | go run lab_01b_server_minimal.go

Feynman: "Implemente o protocolo na mão antes de usar o SDK.
          Quando o SDK falhar, você saberá onde olhar."
*/
package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

// ========================================
// TIPOS JSON-RPC 2.0
// ========================================

type Request struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      *int            `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type Response struct {
	JSONRPC string `json:"jsonrpc"`
	ID      *int   `json:"id"`  // sem omitempty: nil serializa como "id": null (spec JSON-RPC)
	Result  any    `json:"result,omitempty"`
	Error   *Error `json:"error,omitempty"`
}

// ToolCallResult representa o resultado de uma tools/call.
// IsError distingue erro de execução (tool existe mas falhou) de erro de protocolo.
// Erro de execução → result com isError:true (Claude pode tentar de novo)
// Erro de protocolo → JSON-RPC error field (interrompe tool use completamente)
type ToolCallResult struct {
	Content []ContentItem `json:"content"`
	IsError bool          `json:"isError"`
}

type ContentItem struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

type Error struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// Error codes MCP (baseados em JSON-RPC 2.0)
const (
	ErrParseError     = -32700
	ErrInvalidRequest = -32600
	ErrMethodNotFound = -32601
	ErrInvalidParams  = -32602
	ErrInternalError  = -32603
)

// ========================================
// ESTADO DO SERVIDOR
// ========================================

var initReceived bool // True após receber initialize (antes da notification)
var initialized bool  // True após receber notifications/initialized (sessão ativa)

// ========================================
// HANDLERS
// ========================================

func handleInitialize(id *int, params json.RawMessage) Response {
	initReceived = true

	return Response{
		JSONRPC: "2.0",
		ID:      id,
		Result: map[string]any{
			"protocolVersion": "2024-11-05",
			"capabilities": map[string]any{
				"tools": map[string]any{},
			},
			"serverInfo": map[string]any{
				"name":    "minimal-mcp-server",
				"version": "1.0.0",
			},
		},
	}
}

func handleToolsList(id *int) Response {
	return Response{
		JSONRPC: "2.0",
		ID:      id,
		Result: map[string]any{
			"tools": []map[string]any{
				{
					"name":        "echo",
					"description": "Retorna o texto enviado, em maiúsculas",
					"inputSchema": map[string]any{
						"type": "object",
						"properties": map[string]any{
							"text": map[string]any{
								"type":        "string",
								"description": "Texto para converter em maiúsculas",
							},
						},
						"required": []string{"text"},
					},
				},
				{
					"name":        "add",
					"description": "Soma dois números inteiros",
					"inputSchema": map[string]any{
						"type": "object",
						"properties": map[string]any{
							"a": map[string]any{"type": "number", "description": "Primeiro número"},
							"b": map[string]any{"type": "number", "description": "Segundo número"},
						},
						"required": []string{"a", "b"},
					},
				},
			},
		},
	}
}

// toolSuccess cria uma response de tools/call bem-sucedida.
func toolSuccess(id *int, text string) Response {
	return Response{
		JSONRPC: "2.0",
		ID:      id,
		Result: ToolCallResult{
			Content: []ContentItem{{Type: "text", Text: text}},
			IsError: false,
		},
	}
}

// toolError cria uma response de tools/call com erro de EXECUÇÃO.
// Use isError:true quando a tool existe mas falhou — o Claude pode tentar de novo.
// Não confundir com erro de protocolo (errorResponse), que interrompe a tool use.
func toolError(id *int, msg string) Response {
	return Response{
		JSONRPC: "2.0",
		ID:      id,
		Result: ToolCallResult{
			Content: []ContentItem{{Type: "text", Text: msg}},
			IsError: true,
		},
	}
}

func handleToolsCall(id *int, params json.RawMessage) Response {
	var p struct {
		Name      string          `json:"name"`
		Arguments json.RawMessage `json:"arguments"`
	}
	if err := json.Unmarshal(params, &p); err != nil {
		return errorResponse(id, ErrInvalidParams, "params inválidos")
	}

	switch p.Name {
	case "echo":
		var args struct {
			Text string `json:"text"`
		}
		if err := json.Unmarshal(p.Arguments, &args); err != nil || args.Text == "" {
			// Erro de execução: argumento inválido ou ausente → isError:true
			return toolError(id, "erro: argumento 'text' é obrigatório e deve ser string")
		}
		return toolSuccess(id, strings.ToUpper(args.Text))

	case "add":
		var args struct {
			A float64 `json:"a"`
			B float64 `json:"b"`
		}
		if err := json.Unmarshal(p.Arguments, &args); err != nil {
			// Erro de execução: args inválidos → isError:true
			return toolError(id, "erro: argumentos 'a' e 'b' devem ser números")
		}
		return toolSuccess(id, fmt.Sprintf("%.0f + %.0f = %.0f", args.A, args.B, args.A+args.B))

	default:
		// Tool não existe → erro de execução (não erro de protocolo)
		// isError:true permite ao Claude tentar uma tool diferente
		return toolError(id, fmt.Sprintf("erro: tool '%s' não encontrada", p.Name))
	}
}

func errorResponse(id *int, code int, message string) Response {
	return Response{
		JSONRPC: "2.0",
		ID:      id,
		Error:   &Error{Code: code, Message: message},
	}
}

// ========================================
// LOOP PRINCIPAL
// ========================================

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	// Buffer explícito de 1MB: o padrão de 64KB pode rejeitar linhas grandes (ex: schemas complexos)
	scanner.Buffer(make([]byte, 1<<20), 1<<20)
	encoder := json.NewEncoder(os.Stdout)

	// Log para stderr (stdout é exclusivo para o protocolo MCP)
	fmt.Fprintln(os.Stderr, "Servidor MCP minimal iniciado. Aguardando mensagens...")

	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			continue
		}

		var req Request
		if err := json.Unmarshal([]byte(line), &req); err != nil {
			// -32700: Parse error
			encoder.Encode(Response{
				JSONRPC: "2.0",
				Error:   &Error{Code: ErrParseError, Message: "JSON inválido: " + err.Error()},
			})
			continue
		}

		fmt.Fprintf(os.Stderr, "[RECV] method=%s id=%v\n", req.Method, req.ID)

		// Verifica inicialização em dois passos:
		// 1. initReceived: recebemos initialize (mas handshake ainda não completou)
		// 2. initialized: recebemos notifications/initialized (sessão ativa)
		if !initReceived && req.Method != "initialize" {
			encoder.Encode(errorResponse(req.ID, ErrInvalidRequest, "servidor não inicializado: envie initialize primeiro"))
			continue
		}
		if initReceived && !initialized && req.Method != "notifications/initialized" && req.Method != "initialize" {
			encoder.Encode(errorResponse(req.ID, ErrInvalidRequest, "handshake incompleto: envie notifications/initialized após initialize"))
			continue
		}

		var resp *Response

		switch req.Method {
		case "initialize":
			r := handleInitialize(req.ID, req.Params)
			resp = &r

		case "notifications/initialized":
			// Notification: não envia response — apenas atualiza estado
			initialized = true
			fmt.Fprintln(os.Stderr, "[INFO] Cliente confirmou inicialização — sessão ativa")
			continue

		case "tools/list":
			r := handleToolsList(req.ID)
			resp = &r

		case "tools/call":
			r := handleToolsCall(req.ID, req.Params)
			resp = &r

		default:
			// -32601: Method not found
			r := errorResponse(req.ID, ErrMethodNotFound, "método '"+req.Method+"' não suportado")
			resp = &r
		}

		if resp != nil {
			encoder.Encode(resp)
			fmt.Fprintf(os.Stderr, "[SEND] id=%v error=%v\n", resp.ID, resp.Error)
		}
	}

	if err := scanner.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "Scanner error: %v\n", err)
	}

	fmt.Fprintln(os.Stderr, "Servidor encerrado.")
}

/*
LAB 1: JSON-RPC Manual — Vendo o Protocolo MCP Cru (Go)
=========================================================
Objetivo: Enviar mensagens JSON-RPC diretamente para um servidor MCP
          e observar as respostas sem usar SDK.

Pré-requisito: nenhum (usa o servidor local lab_01b_server_minimal.go)

Rodar (de dentro do diretório labs-golang):
  go run lab_01_jsonrpc_manual.go

Feynman: "Se você não consegue explicar o que está acontecendo
          neste arquivo linha por linha, você não entende MCP."
*/
package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"time"
)

// JSONRPCRequest representa uma mensagem de request JSON-RPC 2.0
type JSONRPCRequest struct {
	JSONRPC string `json:"jsonrpc"`
	ID      *int   `json:"id,omitempty"` // omitempty: nil = notification (sem id)
	Method  string `json:"method"`
	Params  any    `json:"params,omitempty"`
}

// JSONRPCResponse representa uma response JSON-RPC 2.0
type JSONRPCResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      *int            `json:"id"`
	Result  json.RawMessage `json:"result,omitempty"`
	Error   *JSONRPCError   `json:"error,omitempty"`
}

// JSONRPCError representa um erro JSON-RPC
type JSONRPCError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// MCPClient gerencia a comunicação com um servidor MCP via stdio
type MCPClient struct {
	stdin  io.WriteCloser
	reader *bufio.Reader
}

// sendRequest envia um request e aguarda a response (se tiver id)
func (c *MCPClient) sendRequest(req JSONRPCRequest) (*JSONRPCResponse, error) {
	data, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("marshal error: %w", err)
	}

	formatted, _ := json.MarshalIndent(req, "", "  ")
	fmt.Printf("\n[SEND] %s\n", formatted)

	// Envia a mensagem com newline (protocolo stdio usa line-delimited JSON)
	_, err = fmt.Fprintf(c.stdin, "%s\n", data)
	if err != nil {
		return nil, fmt.Errorf("write error: %w", err)
	}

	// Notifications (sem id) não têm response
	if req.ID == nil {
		return nil, nil
	}

	// Lê a response
	line, err := c.reader.ReadString('\n')
	if err != nil {
		return nil, fmt.Errorf("read error: %w", err)
	}

	var resp JSONRPCResponse
	if err := json.Unmarshal([]byte(line), &resp); err != nil {
		return nil, fmt.Errorf("unmarshal error: %w", err)
	}

	formatted, _ = json.MarshalIndent(resp, "", "  ")
	fmt.Printf("[RECV] %s\n", formatted)

	return &resp, nil
}

func ptr(i int) *int { return &i }

func main() {
	// Inicia o servidor MCP local (lab_01b_server_minimal.go) como subprocesso.
	// Usamos o servidor local para garantir portabilidade e controle total do protocolo.
	// IMPORTANTE: rode de dentro do diretório labs-golang:
	//   cd labs-golang && go run lab_01_jsonrpc_manual.go
	cmd := exec.Command("go", "run", "lab_01b_server_minimal.go")
	cmd.Stderr = os.Stderr

	stdin, err := cmd.StdinPipe()
	if err != nil {
		fmt.Fprintf(os.Stderr, "StdinPipe error: %v\n", err)
		os.Exit(1)
	}

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		fmt.Fprintf(os.Stderr, "StdoutPipe error: %v\n", err)
		os.Exit(1)
	}

	if err := cmd.Start(); err != nil {
		fmt.Fprintf(os.Stderr, "Start error: %v\n", err)
		os.Exit(1)
	}
	defer cmd.Process.Kill()

	time.Sleep(2 * time.Second) // Aguarda o servidor iniciar

	client := &MCPClient{
		stdin:  stdin,
		reader: bufio.NewReader(stdout),
	}

	// =============================================
	// PASSO 1: INITIALIZE — handshake obrigatório
	// =============================================
	initResp, err := client.sendRequest(JSONRPCRequest{
		JSONRPC: "2.0",
		ID:      ptr(1),
		Method:  "initialize",
		Params: map[string]any{
			"protocolVersion": "2024-11-05",
			"capabilities": map[string]any{
				"roots": map[string]any{"listChanged": false},
			},
			"clientInfo": map[string]any{
				"name":    "mcp-lab-go",
				"version": "1.0.0",
			},
		},
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "initialize error: %v\n", err)
		os.Exit(1)
	}
	if initResp.Error != nil {
		fmt.Fprintf(os.Stderr, "MCP error: code=%d msg=%s\n", initResp.Error.Code, initResp.Error.Message)
		os.Exit(1)
	}

	// Extrai capabilities para ver o que o servidor suporta
	var initResult map[string]any
	json.Unmarshal(initResp.Result, &initResult)
	if caps, ok := initResult["capabilities"].(map[string]any); ok {
		fmt.Printf("\nCapabilities do servidor: %v\n", getCapsKeys(caps))
	}

	// =============================================
	// PASSO 2: INITIALIZED — notification de confirmação
	// =============================================
	// Sem "id" → notification → servidor não responde
	client.sendRequest(JSONRPCRequest{
		JSONRPC: "2.0",
		Method:  "notifications/initialized",
		Params:  map[string]any{},
	})

	// =============================================
	// PASSO 3: TOOLS/LIST — listar tools disponíveis
	// =============================================
	toolsResp, err := client.sendRequest(JSONRPCRequest{
		JSONRPC: "2.0",
		ID:      ptr(2),
		Method:  "tools/list",
		Params:  map[string]any{},
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "tools/list error: %v\n", err)
		os.Exit(1)
	}

	var toolsResult struct {
		Tools []struct {
			Name        string          `json:"name"`
			Description string          `json:"description"`
			InputSchema json.RawMessage `json:"inputSchema"`
		} `json:"tools"`
	}
	json.Unmarshal(toolsResp.Result, &toolsResult)

	fmt.Printf("\nTools disponíveis:\n")
	for _, t := range toolsResult.Tools {
		fmt.Printf("  - %s: %s\n", t.Name, t.Description)
	}

	// =============================================
	// PASSO 4: TOOLS/CALL — chamar uma tool
	// =============================================
	// Chamamos a tool "echo" do servidor local.
	// Observe o campo "isError" na response:
	//   isError: false → tool executou com sucesso
	//   isError: true  → tool existe mas falhou (Claude pode tentar de novo com args diferentes)
	// Erro de PROTOCOLO seria um campo "error" no nível JSON-RPC (interrompe tool use completamente)
	callResp, err := client.sendRequest(JSONRPCRequest{
		JSONRPC: "2.0",
		ID:      ptr(3),
		Method:  "tools/call",
		Params: map[string]any{
			"name": "echo",
			"arguments": map[string]any{
				"text": "hello mcp protocol",
			},
		},
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "tools/call error: %v\n", err)
		os.Exit(1)
	}

	// Extrai o resultado da tool call incluindo isError
	if callResp.Error != nil {
		fmt.Printf("\nErro de protocolo: code=%d msg=%s\n", callResp.Error.Code, callResp.Error.Message)
	} else {
		var toolResult struct {
			Content []struct {
				Type string `json:"type"`
				Text string `json:"text"`
			} `json:"content"`
			IsError bool `json:"isError"`
		}
		json.Unmarshal(callResp.Result, &toolResult)
		text := ""
		if len(toolResult.Content) > 0 {
			text = toolResult.Content[0].Text
		}
		fmt.Printf("\nResposta da tool echo: '%s' | isError=%v\n", text, toolResult.IsError)
	}

	// =============================================
	// EXPERIMENTO: Quebrar o protocolo
	// =============================================
	fmt.Println("\n--- EXPERIMENTO: JSON inválido ---")
	fmt.Fprintf(stdin, "isto não é json\n")
	errorLine, _ := client.reader.ReadString('\n')
	var errorResp JSONRPCResponse
	json.Unmarshal([]byte(errorLine), &errorResp)
	if errorResp.Error != nil {
		fmt.Printf("[RECV] Error code: %d — %s\n", errorResp.Error.Code, errorResp.Error.Message)
		// Qual error code você recebe? Por quê?
	}

	fmt.Println("\nServidor encerrado.")
}

func getCapsKeys(caps map[string]any) []string {
	keys := make([]string, 0, len(caps))
	for k := range caps {
		keys = append(keys, k)
	}
	return keys
}

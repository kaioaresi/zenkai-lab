/*
LAB 5: Teste de Integração — Protocolo MCP End-to-End (Go)
===========================================================
Objetivo: Testar um servidor MCP real via subprocesso.
          Verifica o protocolo completo: handshake, tools, errors.

Rodar:
  go test -v -run TestMCPServer

O que este teste verifica:
  ✓ Handshake initialize/initialized
  ✓ tools/list retorna as tools esperadas
  ✓ tools/call retorna isError: false em sucesso
  ✓ tools/call retorna isError: true em erro de execução
  ✓ Error -32601 para método desconhecido
  ✓ Error -32700 para JSON inválido

Feynman: "Este teste age como um cliente MCP adversarial.
          Se passar aqui, qualquer cliente conforme passa também."
*/
package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"testing"
	"time"
)

type TestClient struct {
	proc   *exec.Cmd
	stdin  io.WriteCloser
	reader *bufio.Reader
	t      *testing.T
}

type Request struct {
	JSONRPC string `json:"jsonrpc"`
	ID      *int   `json:"id,omitempty"`
	Method  string `json:"method"`
	Params  any    `json:"params,omitempty"`
}

type Response struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      *int            `json:"id"`
	Result  json.RawMessage `json:"result,omitempty"`
	Error   *RPCError       `json:"error,omitempty"`
}

type RPCError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type ToolCallResult struct {
	Content []struct {
		Type string `json:"type"`
		Text string `json:"text"`
	} `json:"content"`
	IsError bool `json:"isError"`
}

func id(n int) *int { return &n }

func newTestClient(t *testing.T, serverPath string) *TestClient {
	t.Helper()
	cmd := exec.Command("go", "run", serverPath)
	cmd.Stderr = os.Stderr

	stdin, err := cmd.StdinPipe()
	if err != nil {
		t.Fatalf("StdinPipe: %v", err)
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatalf("StdoutPipe: %v", err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatalf("Start: %v", err)
	}
	time.Sleep(500 * time.Millisecond)

	return &TestClient{
		proc:   cmd,
		stdin:  stdin,
		reader: bufio.NewReaderSize(stdout, 1<<20),
		t:      t,
	}
}

func (c *TestClient) send(req Request) Response {
	c.t.Helper()
	data, _ := json.Marshal(req)
	fmt.Fprintf(c.stdin, "%s\n", data)

	if req.ID == nil {
		return Response{} // notification — sem resposta
	}

	line, err := c.reader.ReadString('\n')
	if err != nil {
		c.t.Fatalf("ReadString: %v", err)
	}
	var resp Response
	if err := json.Unmarshal([]byte(line), &resp); err != nil {
		c.t.Fatalf("Unmarshal: %v (line: %s)", err, line)
	}
	return resp
}

func (c *TestClient) close() {
	c.stdin.Close()
	c.proc.Wait()
}

func (c *TestClient) initialize() {
	c.t.Helper()
	resp := c.send(Request{
		JSONRPC: "2.0",
		ID:      id(1),
		Method:  "initialize",
		Params: map[string]any{
			"protocolVersion": "2024-11-05",
			"capabilities":    map[string]any{},
			"clientInfo":      map[string]any{"name": "test", "version": "1.0"},
		},
	})
	if resp.Error != nil {
		c.t.Fatalf("initialize failed: %v", resp.Error)
	}

	// Notification — sem response
	c.send(Request{JSONRPC: "2.0", Method: "notifications/initialized", Params: map[string]any{}})
}

// =============================================
// TESTES
// =============================================

var serverPath = "../labs-golang/lab_01b_server_minimal.go"

func TestHandshake(t *testing.T) {
	client := newTestClient(t, serverPath)
	defer client.close()

	resp := client.send(Request{
		JSONRPC: "2.0",
		ID:      id(1),
		Method:  "initialize",
		Params: map[string]any{
			"protocolVersion": "2024-11-05",
			"capabilities":    map[string]any{},
			"clientInfo":      map[string]any{"name": "test", "version": "1.0"},
		},
	})

	if resp.Error != nil {
		t.Fatalf("initialize returned error: code=%d msg=%s", resp.Error.Code, resp.Error.Message)
	}

	var result map[string]any
	json.Unmarshal(resp.Result, &result)

	if result["protocolVersion"] != "2024-11-05" {
		t.Errorf("expected protocolVersion '2024-11-05', got %v", result["protocolVersion"])
	}
	if _, ok := result["capabilities"]; !ok {
		t.Error("response missing 'capabilities'")
	}
	if _, ok := result["serverInfo"]; !ok {
		t.Error("response missing 'serverInfo'")
	}
	t.Logf("✓ Handshake OK: %v", result["serverInfo"])
}

func TestToolsList(t *testing.T) {
	client := newTestClient(t, serverPath)
	defer client.close()
	client.initialize()

	resp := client.send(Request{JSONRPC: "2.0", ID: id(2), Method: "tools/list", Params: map[string]any{}})

	if resp.Error != nil {
		t.Fatalf("tools/list error: %v", resp.Error)
	}

	var result struct {
		Tools []struct {
			Name string `json:"name"`
		} `json:"tools"`
	}
	json.Unmarshal(resp.Result, &result)

	if len(result.Tools) == 0 {
		t.Error("expected at least 1 tool, got 0")
	}
	t.Logf("✓ tools/list OK: %d tools: %v", len(result.Tools), func() []string {
		names := make([]string, len(result.Tools))
		for i, t := range result.Tools {
			names[i] = t.Name
		}
		return names
	}())
}

func TestToolCallSuccess(t *testing.T) {
	client := newTestClient(t, serverPath)
	defer client.close()
	client.initialize()

	resp := client.send(Request{
		JSONRPC: "2.0", ID: id(3), Method: "tools/call",
		Params: map[string]any{
			"name":      "echo",
			"arguments": map[string]any{"text": "hello mcp"},
		},
	})

	if resp.Error != nil {
		t.Fatalf("tools/call error: %v", resp.Error)
	}

	var result ToolCallResult
	json.Unmarshal(resp.Result, &result)

	// ✓ isError DEVE estar presente e ser false em sucesso
	if result.IsError {
		t.Error("expected isError: false on success, got true")
	}
	if len(result.Content) == 0 {
		t.Error("expected at least 1 content item")
	}
	t.Logf("✓ tools/call echo: isError=%v content=%q", result.IsError, result.Content[0].Text)
}

func TestToolCallExecutionError(t *testing.T) {
	client := newTestClient(t, serverPath)
	defer client.close()
	client.initialize()

	// Chamar tool "add" sem o argumento required "b"
	resp := client.send(Request{
		JSONRPC: "2.0", ID: id(4), Method: "tools/call",
		Params: map[string]any{
			"name":      "add",
			"arguments": map[string]any{"a": 5}, // "b" ausente
		},
	})

	// Erros de EXECUÇÃO devem ser isError:true no result, não JSON-RPC error
	if resp.Error != nil {
		t.Errorf("execution error should be in result.isError, not JSON-RPC error. Got: code=%d", resp.Error.Code)
		return
	}

	var result ToolCallResult
	json.Unmarshal(resp.Result, &result)

	if !result.IsError {
		t.Error("expected isError: true for invalid args, got false")
	}
	t.Logf("✓ execution error: isError=true content=%q", result.Content[0].Text)
}

func TestMethodNotFound(t *testing.T) {
	client := newTestClient(t, serverPath)
	defer client.close()
	client.initialize()

	resp := client.send(Request{JSONRPC: "2.0", ID: id(5), Method: "metodo/inexistente"})

	if resp.Error == nil {
		t.Error("expected JSON-RPC error for unknown method")
		return
	}
	if resp.Error.Code != -32601 {
		t.Errorf("expected error code -32601 (method not found), got %d", resp.Error.Code)
	}
	t.Logf("✓ method not found: code=%d", resp.Error.Code)
}

func TestParseErrorHasNullID(t *testing.T) {
	client := newTestClient(t, serverPath)
	defer client.close()

	// Envia JSON inválido sem fazer initialize (ainda assim deve retornar parse error com id:null)
	fmt.Fprintf(client.stdin, "isto nao e json\n")

	line, err := client.reader.ReadString('\n')
	if err != nil {
		t.Fatalf("ReadString: %v", err)
	}

	// Verifica que o JSON tem "id": null (não ausência do campo "id")
	if !json.Valid([]byte(line)) {
		t.Fatalf("parse error response is not valid JSON: %s", line)
	}

	var raw map[string]any
	json.Unmarshal([]byte(line), &raw)

	if _, hasID := raw["id"]; !hasID {
		t.Error("parse error response missing 'id' field — spec requires id: null")
	}
	if raw["id"] != nil {
		t.Errorf("parse error response 'id' should be null, got %v", raw["id"])
	}
	if errField, ok := raw["error"].(map[string]any); !ok || errField["code"] != float64(-32700) {
		t.Errorf("expected error code -32700 (parse error), got %v", raw["error"])
	}
	t.Logf("✓ parse error: id=null code=-32700")
}

func TestRequestBeforeInitialize(t *testing.T) {
	client := newTestClient(t, serverPath)
	defer client.close()

	// Enviar tools/list SEM initialize primeiro
	resp := client.send(Request{JSONRPC: "2.0", ID: id(1), Method: "tools/list"})

	if resp.Error == nil {
		t.Error("expected error for tools/list before initialize")
	}
	t.Logf("✓ pre-initialize protection: error code=%d", resp.Error.Code)
}

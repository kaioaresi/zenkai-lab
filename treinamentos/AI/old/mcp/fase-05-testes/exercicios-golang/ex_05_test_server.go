/*
EXERCÍCIO 5: Teste Completo do Seu Servidor (Go)
=================================================
Desafio: Escreva testes de integração para o servidor do Exercício 2.

Requisitos:
  - TestHandshake: verifica initialize/initialized
  - TestAllToolsPresent: verifica que todas as 3 tools estão no tools/list
  - TestEachToolSuccess: testa cada tool com args válidos (isError: false)
  - TestEachToolError: testa cada tool com args inválidos (isError: true)
  - TestMethodNotFound: verifica -32601
  - TestParseError: verifica isError: null na parse error response

Critério de aprovação:
  go test -v -run TestEx02 → todos passam

Setup:
  go mod init mcp-ex05
  go get github.com/mark3labs/mcp-go@latest

Rodar:
  go test -v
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

// TODO: implemente os testes aqui
// Copie a estrutura de TestClient do lab_05_integration_test.go como base
// Adapte o serverPath para apontar para seu servidor do Exercício 2

// Estruturas auxiliares — copie do lab_05_integration_test.go
type ExTestClient struct {
	proc   *exec.Cmd
	stdin  io.WriteCloser
	reader *bufio.Reader
	t      *testing.T
}

type ExRequest struct {
	JSONRPC string `json:"jsonrpc"`
	ID      *int   `json:"id,omitempty"`
	Method  string `json:"method"`
	Params  any    `json:"params,omitempty"`
}

type ExResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      *int            `json:"id"`
	Result  json.RawMessage `json:"result,omitempty"`
	Error   *ExRPCError     `json:"error,omitempty"`
}

type ExRPCError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func exID(n int) *int { return &n }

// TODO: aponte para o seu servidor do Exercício 2
var exServerPath = "../exercicios-golang/ex_02_meu_servidor.go"

func newExTestClient(t *testing.T, serverPath string) *ExTestClient {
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

	return &ExTestClient{
		proc:   cmd,
		stdin:  stdin,
		reader: bufio.NewReaderSize(stdout, 1<<20),
		t:      t,
	}
}

func (c *ExTestClient) send(req ExRequest) ExResponse {
	c.t.Helper()
	data, _ := json.Marshal(req)
	fmt.Fprintf(c.stdin, "%s\n", data)

	if req.ID == nil {
		return ExResponse{}
	}

	line, err := c.reader.ReadString('\n')
	if err != nil {
		c.t.Fatalf("ReadString: %v", err)
	}
	var resp ExResponse
	if err := json.Unmarshal([]byte(line), &resp); err != nil {
		c.t.Fatalf("Unmarshal: %v (line: %s)", err, line)
	}
	return resp
}

func (c *ExTestClient) close() {
	c.stdin.Close()
	c.proc.Wait()
}

func (c *ExTestClient) initialize() {
	c.t.Helper()
	resp := c.send(ExRequest{
		JSONRPC: "2.0",
		ID:      exID(1),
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
	c.send(ExRequest{JSONRPC: "2.0", Method: "notifications/initialized", Params: map[string]any{}})
}

// =============================================
// TODO: IMPLEMENTE OS TESTES ABAIXO
// =============================================

func TestEx02Handshake(t *testing.T) {
	t.Skip("TODO: implemente este teste")
	// Dica: veja TestHandshake no lab_05_integration_test.go
}

func TestEx02AllToolsPresent(t *testing.T) {
	t.Skip("TODO: implemente este teste")
	// Dica: tools/list e verifique os 3 nomes esperados do seu servidor
}

func TestEx02EachToolSuccess(t *testing.T) {
	t.Skip("TODO: implemente este teste")
	// Dica: chame cada tool com args válidos, verifique isError: false
}

func TestEx02EachToolError(t *testing.T) {
	t.Skip("TODO: implemente este teste")
	// Dica: chame cada tool com args inválidos, verifique isError: true
}

func TestEx02MethodNotFound(t *testing.T) {
	t.Skip("TODO: implemente este teste")
	// Dica: error code -32601
}

func TestEx02ParseError(t *testing.T) {
	t.Skip("TODO: implemente este teste")
	// Dica: envie JSON inválido, verifique id: null e code: -32700
}

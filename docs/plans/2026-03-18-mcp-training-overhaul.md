# MCP Training Overhaul — Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Elevar o treinamento MCP de 5.0/10 para 9.5+/10 corrigindo todos os blockers, bugs técnicos e lacunas de cobertura identificados pela auditoria de 4 agentes especialistas.

**Architecture:** 5 grupos de trabalho independentes executados em paralelo — Fase 1, Fase 2, Fase 3, Fase 4 e nova Fase 5 (Testes). Cada grupo recebe a API real verificada do mcp-go antes de escrever código.

**Tech Stack:** Go (mcp-go v0.6+), Python (mcp SDK oficial), MCP Protocol 2024-11-05/2025-03-26, JSON-RPC 2.0

---

## API REAL VERIFICADA (mcp-go)

```go
// Tool handler
type ToolHandlerFunc func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error)

// Acessar args — NÃO use req.Params.Arguments diretamente
req.GetFloat("key", 0.0)      // com default
req.RequireFloat("key")        // retorna (float64, error)
req.GetString("key", "")
req.RequireString("key")
req.GetBool("key", false)
req.BindArguments(&myStruct)  // bind completo para struct

// ToolResult
mcp.NewToolResultText("texto")
mcp.NewToolResultError("erro")          // seta IsError: true automaticamente
mcp.NewToolResultErrorf("fmt %s", err)

// Resource handler — MESMO tipo para AddResource e AddResourceTemplate
type ResourceHandlerFunc func(ctx context.Context, request mcp.ReadResourceRequest) ([]mcp.ResourceContents, error)
// ResourceTemplateHandlerFunc — MESMA assinatura, diferenciado apenas pelo método de registro

// Resource constructors
mcp.NewResource(uri, name, opts...)
mcp.WithResourceDescription("desc")  // NÃO mcp.WithDescription
mcp.WithMIMEType("text/plain")
// Retornar: []mcp.ResourceContents{mcp.TextResourceContents{URI:..., MIMEType:..., Text:...}}

// ResourceTemplate constructors
mcp.NewResourceTemplate(uriTemplate, name, opts...)
mcp.WithTemplateDescription("desc")
mcp.WithTemplateMIMEType("text/markdown")

// Prompt
mcp.NewPrompt(name, opts...)
mcp.WithPromptDescription("desc")
mcp.WithArgument("name", mcp.ArgumentDescription("desc"), mcp.RequiredArgument())
// Handler: func(ctx, mcp.GetPromptRequest) (*mcp.GetPromptResult, error)

// Server creation
server.NewMCPServer("name", "version", opts...)
server.WithToolCapabilities(listChanged bool)
server.WithResourceCapabilities(subscribe, listChanged bool)
server.WithPromptCapabilities(listChanged bool)
server.WithRecovery()  // panic recovery em handlers

// SSE Server — WithPort NÃO existe, .Start() EXISTE
sseServer := server.NewSSEServer(mcpServer, server.WithBaseURL("http://localhost:8080"))
sseServer.Start(":8080")  // bloqueia; retorna error

// Stdio
server.ServeStdio(mcpServer)  // forma simples
```

---

## GRUPO A — Fase 1: Correções (Agent A)

**Arquivos a modificar:**
- `treinamentos/AI/mcp/fase-01-o-protocolo/labs/lab_01_jsonrpc_manual.py`
- `treinamentos/AI/mcp/fase-01-o-protocolo/labs/lab_01b_server_minimal.py`
- `treinamentos/AI/mcp/fase-01-o-protocolo/labs-golang/lab_01b_server_minimal.go`
- `treinamentos/AI/mcp/fase-01-o-protocolo/labs-golang/lab_01_jsonrpc_manual.go`
- `treinamentos/AI/mcp/fase-01-o-protocolo/README.md`

**Bugs a corrigir:**

1. **lab_01_jsonrpc_manual.py — comando inexistente**
   - Remover `["python", "-m", "mcp.server.stdio", "filesystem", "/tmp"]`
   - Usar o servidor do próprio treinamento: `["python", "labs/lab_01b_server_minimal.py"]`
   - Ou usar npx como fallback comentado
   - Corrigir race condition: mudar `stderr=subprocess.PIPE` para `stderr=subprocess.DEVNULL`

2. **lab_01_jsonrpc_manual.py — PASSO 4 incompleto**
   - Implementar tools/call real para a tool "echo" do servidor minimal
   - O aluno deve ver o loop completo: list → call → response

3. **lab_01b_server_minimal.py — isError ausente**
   - Toda response de tools/call DEVE ter `"isError": false` ou `"isError": true`
   - Erros de execução devem retornar `result.isError = true`, não error JSON-RPC
   - Mover validação de args inválidos para dentro do resultado (isError: true)

4. **lab_01b_server_minimal.py — estado de inicialização incorreto**
   - Separar em dois estados: `initialize_received` e `initialized`
   - Só marcar `initialized = True` ao receber `notifications/initialized`

5. **lab_01b_server_minimal.go — bufio.Scanner limite 64KB**
   - Adicionar `scanner.Buffer(make([]byte, 1<<20), 1<<20)` logo após criar o scanner

6. **lab_01b_server_minimal.go — id: null ausente em parse error**
   - Mudar struct `Response` para `ID *int \`json:"id"\`` (sem omitempty)
   - Quando ID é nil, serializa como `"id": null` conforme spec JSON-RPC 2.0

7. **lab_01b_server_minimal.go — isError ausente**
   - Adicionar campo `IsError bool \`json:"isError"\`` ao ToolCallResult
   - Separar ToolCallResult da Response genérica para tools/call

8. **lab_01_jsonrpc_manual.go — PASSO 4 incompleto**
   - Implementar tools/call para a tool "echo"

9. **README.md — Adicionar seção isError**
   - Explicar a distinção: erro de protocolo vs erro de execução de tool
   - Mostrar os dois formatos JSON

---

## GRUPO B — Fase 2: Correções (Agent B)

**Arquivos a modificar/criar:**
- `treinamentos/AI/mcp/fase-02-o-servidor/labs-golang/lab_02_server_sdk.go` (fix)
- `treinamentos/AI/mcp/fase-02-o-servidor/labs/lab_02_server_sdk.py` (criar)
- `treinamentos/AI/mcp/fase-02-o-servidor/labs-golang/lab_02b_error_handling.go` (criar)
- `treinamentos/AI/mcp/fase-02-o-servidor/exercicios-golang/ex_02_server_completo.go` (fix)
- `treinamentos/AI/mcp/fase-02-o-servidor/exercicios/ex_02_server_completo.py` (criar)
- `treinamentos/AI/mcp/fase-02-o-servidor/README.md` (fix)

**Bugs a corrigir no lab_02_server_sdk.go:**
1. `req.Params.Arguments.GetFloat("a")` → `req.RequireFloat("a")`
2. `req.Params.Arguments.GetString("op")` → `req.RequireString("op")`
3. Remover `var _ = time.Now` (import não usado deve ser removido)
4. `handleConverterUnidade`: trocar `de, _ := ...` por `de, err := req.RequireString("de")`
5. Usar `mcp.NewToolResultError(...)` para erros de validação (não error codes JSON-RPC)

**Criar lab_02_server_sdk.py:**
- Mesmo servidor das 3 tools (calcular, analisar_texto, converter_unidade) usando Python SDK oficial
- `from mcp.server.fastmcp import FastMCP` ou `from mcp.server import Server`
- Mostrar diferença de DX entre Go e Python

**Criar lab_02b_error_handling.go:**
- Servidor dedicado a demonstrar TODOS os padrões de error handling:
  1. `NewToolResultError` para erros de validação
  2. `NewToolResultErrorFromErr` para erros de sistema
  3. `error` retornado do handler para erros de protocolo
  4. `WithRecovery()` para panic recovery
  5. Erros com isError: true no resultado
  6. Validação com BindArguments

**Corrigir ex_02_server_completo.go:**
- Adicionar `func main() { /* TODO */ }` mínimo

---

## GRUPO C — Fase 3: Correções + Sampling (Agent C)

**Arquivos a modificar/criar:**
- `treinamentos/AI/mcp/fase-03-os-recursos/labs-golang/lab_03_resources.go` (fix)
- `treinamentos/AI/mcp/fase-03-os-recursos/labs-golang/lab_03b_prompts.go` (criar)
- `treinamentos/AI/mcp/fase-03-os-recursos/labs-golang/lab_03c_sampling.go` (criar)
- `treinamentos/AI/mcp/fase-03-os-recursos/README.md` (fix + Sampling section)

**Bugs a corrigir em lab_03_resources.go:**
1. `mcp.WithDescription(...)` → `mcp.WithResourceDescription(...)` — crítico, não compila
2. `server.WithResourceCapabilities(true, false)` → `(false, false)` e corrigir comentário
3. NoteStore construtor: usar `s.Add(Note{...})` em vez de acesso direto ao map
4. `List()`: ordenar por ID antes de retornar (`sort.Slice`)
5. URI: mudar `notes://001` para `notes:///001` (RFC 3986 - path absoluto)
6. Template: mudar `"notes://{id}"` para `"notes:///{id}"`

**Criar lab_03b_prompts.go:**
- Servidor com pelo menos 2 prompts parametrizados
- Prompt 1: `revisar_codigo` com argumento `codigo` (required) e `foco` (optional)
- Prompt 2: `gerar_commit_msg` com argumento `diff` (required)
- Conectar via ServeStdio para o aluno ver aparecer na UI do Claude Code
- Demonstrar que Prompt MCP aparece como "/" command no Claude Code

**Criar lab_03c_sampling.go:**
- Servidor que usa sampling/createMessage para enriquecer resposta
- Tool `resumir_texto` que:
  1. Recebe o texto
  2. Faz sampling/createMessage para pedir ao LLM um resumo
  3. Retorna o resumo gerado pelo LLM
- Explicar no comentário: sampling requer human-in-the-loop (client aprova antes de chamar LLM)
- Usar `server.WithToolCapabilities` e configurar sampling capabilities do cliente

**Atualizar README.md:**
- Adicionar seção de Sampling com diagrama de fluxo
- Corrigir referências de arquivos
- Adicionar lab_03c_sampling.go na tabela de labs

---

## GRUPO D — Fase 4: Correções + Python Lab (Agent D)

**Arquivos a modificar/criar:**
- `treinamentos/AI/mcp/fase-04-producao/README.md` (fix)
- `treinamentos/AI/mcp/fase-04-producao/labs-golang/lab_04_sse_server.go` (fix)
- `treinamentos/AI/mcp/fase-04-producao/labs/lab_04b_fastmcp_python.py` (criar)
- `treinamentos/AI/mcp/fase-04-producao/exercicios-golang/ex_04_server_producao.go` (fix scaffold)

**Bugs a corrigir no README.md:**
1. Remover `server.WithPort(8080)` (não existe)
2. Corrigir `sseServer.Start(":8080")` — EXISTE, mas estava no objeto errado
3. Adicionar explicação de session binding: cliente recebe `endpoint` event com URL `POST /message?sessionId=xxx`
4. Adicionar seção TLS com exemplo real (`ListenAndServeTLS` + cert autoassinado)
5. Remover curl de teste incorreto (sem sessionId)

**Bugs a corrigir em lab_04_sse_server.go:**
1. Simplificar para usar `sseServer.Start(":8080")` em vez de `http.Server` manual
2. Se manter http.Server, documentar WriteTimeout corretamente:
   - `WriteTimeout: 0` desabilita globalmente — perigoso em produção
   - Alternativa: usar `ReadHeaderTimeout` e `IdleTimeout` com valores razoáveis
3. Adicionar `server.WithRecovery()` no MCPServer para proteger handlers de panic

**Criar lab_04b_fastmcp_python.py:**
```python
# Usando FastMCP — o SDK Python de mais alto nível
from mcp.server.fastmcp import FastMCP

mcp_server = FastMCP("lab04-python-sse")

@mcp_server.tool()
def ping() -> str:
    """Retorna pong com timestamp"""
    return f"pong — timestamp: {datetime.now().isoformat()}"

# Rodar com SSE:
if __name__ == "__main__":
    mcp_server.run(transport="sse", host="0.0.0.0", port=8081)
```
- Incluir comparação explícita DX Python vs Go
- Mostrar que FastMCP usa decorators vs SDK Go usa AddTool

**Melhorar ex_04_server_producao.go scaffold:**
- Adicionar import list correto
- Adicionar func main() com estrutura clara
- Adicionar comentários de onde implementar cada parte

---

## GRUPO E — Nova Fase 5: Testes + MCP Inspector (Agent E)

**Arquivos a criar:**
- `treinamentos/AI/mcp/fase-05-testes/README.md`
- `treinamentos/AI/mcp/fase-05-testes/labs-golang/lab_05_integration_test.go`
- `treinamentos/AI/mcp/fase-05-testes/labs-golang/lab_05b_unit_test.go`
- `treinamentos/AI/mcp/fase-05-testes/labs/lab_05_integration_test.py`
- `treinamentos/AI/mcp/fase-05-testes/labs/lab_05b_inspector_guide.md`
- `treinamentos/AI/mcp/fase-05-testes/exercicios-golang/ex_05_test_server.go`

**Conteúdo da Fase 5:**

**README.md:**
- Pergunta Gatilho: "Seu servidor 'funciona no meu Claude Code'. Como você prova que funciona para todo cliente MCP conforme a spec?"
- Analogia Feynman: Test como cliente adversarial
- Seção: MCP Inspector (ferramenta oficial)
- Seção: Testes de integração com subprocesso
- Seção: Unit tests de handlers
- Checkpoint Feynman sobre testes

**lab_05_integration_test.go:**
- Teste que sobe lab_01b_server_minimal como subprocesso
- Faz handshake completo via stdin/stdout
- Verifica initialize response, tools/list, tools/call
- Verifica isError no resultado
- Verifica error codes para requests inválidos
- Pattern: TestMain + subprocess + protocol client

**lab_05b_unit_test.go:**
- Testes de handlers diretamente (sem subprocesso)
- Usando mcp-go TestServer se disponível
- Testa validação de args, erros de negócio vs protocolo

**lab_05b_inspector_guide.md:**
- Como instalar MCP Inspector
- Como conectar a qualquer servidor stdio
- Comandos para testar handshake, tools/list, tools/call
- Como interpretar os logs do Claude Code para debug MCP

---

## Atualizar README Principal

**`treinamentos/AI/mcp/README.md`:**
- Adicionar Fase 5 na tabela
- Atualizar rotina diária com testing
- Adicionar referência ao MCP Inspector
- Adicionar seção "Versões do protocolo" (2024-11-05 vs 2025-03-26)

---

## Critérios de Qualidade (9.5+/10)

- ✅ Zero arquivos referenciados que não existem
- ✅ Zero código que não compila
- ✅ isError presente em todos os servidores
- ✅ bufio.Scanner com buffer adequado em todos os labs Go
- ✅ Version negotiation demonstrada
- ✅ API mcp-go real e consistente em todos os labs
- ✅ Python presente em Fases 1, 2, 4, 5
- ✅ Sampling demonstrado com lab executável
- ✅ Testes de integração e unit tests
- ✅ MCP Inspector documentado
- ✅ TLS explicado com exemplo
- ✅ Session binding SSE explicado
- ✅ Todos os checkpoints Feynman com resposta no material

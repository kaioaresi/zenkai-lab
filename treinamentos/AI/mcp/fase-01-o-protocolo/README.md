# Fase 1: O Protocolo

> **Pergunta Gatilho:** Se você nunca viu o JSON-RPC cru do MCP,
> você não conhece MCP — você conhece o SDK.
> O que acontece quando o SDK falha?

---

## A Analogia Feynman: TCP/IP vs HTTP

Você não precisa entender TCP/IP para usar HTTP — mas quando o HTTP quebra,
quem não entende TCP/IP fica sem saber o que fazer.

MCP é a mesma coisa. O SDK abstrai o protocolo. Quando o SDK falha, você precisa
entender o que está embaixo.

```
ABSTRAÇÃO NORMAL:
  Claude Code → MCP Client → SDK → seu servidor
                                    ↓
                             (magia acontece)

O QUE REALMENTE ACONTECE:
  Claude Code → stdin/stdout → JSON-RPC messages → seu servidor
                                 ↓
  {"jsonrpc":"2.0","id":1,"method":"initialize","params":{...}}
  {"jsonrpc":"2.0","id":1,"result":{"protocolVersion":"2024-11-05",...}}
  {"jsonrpc":"2.0","id":2,"method":"tools/list","params":{}}
  {"jsonrpc":"2.0","id":2,"result":{"tools":[...]}}
```

---

## Conceito Core: JSON-RPC 2.0

MCP usa JSON-RPC 2.0 como protocolo de transporte base.

### Tipos de Mensagem

```json
// Request (cliente → servidor)
{"jsonrpc": "2.0", "id": 1, "method": "tools/list", "params": {}}

// Response (servidor → cliente)
{"jsonrpc": "2.0", "id": 1, "result": {"tools": [...]}}

// Error response
{"jsonrpc": "2.0", "id": 1, "error": {"code": -32601, "message": "Method not found"}}

// Notification (sem id, sem resposta esperada)
{"jsonrpc": "2.0", "method": "notifications/message", "params": {...}}
```

### Error Codes MCP

| Código | Significado |
|--------|------------|
| -32700 | Parse error (JSON inválido) |
| -32600 | Invalid request (estrutura incorreta) |
| -32601 | Method not found |
| -32602 | Invalid params |
| -32603 | Internal error |

---

## Dois Tipos de Erro em MCP

Esta é a distinção mais importante do MCP — e a mais frequentemente ignorada.

### 1. Erro de Protocolo (JSON-RPC error)

Quando o método não existe, o JSON é inválido, o servidor não foi inicializado, etc.
O campo `error` aparece no nível raiz da response. Não há `result`.

```json
{"jsonrpc":"2.0","id":1,"error":{"code":-32601,"message":"Method not found"}}
```

### 2. Erro de Execução de Tool (isError: true no result)

Quando a tool existe mas a execução falhou: argumento inválido, recurso não encontrado, permissão negada, etc.
O campo `result` existe, mas `isError` é `true`. O `error` raiz não existe.

```json
{"jsonrpc":"2.0","id":1,"result":{"content":[{"type":"text","text":"erro: arquivo não encontrado"}],"isError":true}}
```

**Por que importa:** O Claude trata os dois de forma diferente.
`isError:true` permite ao Claude ler a mensagem de erro e tentar novamente com argumentos diferentes.
Um JSON-RPC error interrompe a tool use completamente — o Claude não tem contexto para se recuperar.

**Regra prática:** Use `isError:true` para qualquer falha que o usuário (ou Claude) poderia corrigir.
Reserve os JSON-RPC errors para falhas de protocolo que não dependem dos argumentos.

---

## Lifecycle de uma Sessão MCP

```
1. CLIENTE inicia processo do servidor (stdio)
2. CLIENTE envia initialize (com protocolVersion e clientInfo)
3. SERVIDOR responde com capabilities e serverInfo
4. CLIENTE envia notifications/initialized (confirmation — sem response esperada)
5. SESSÃO ATIVA: tools/list, tools/call, resources/list, etc.
6. CLIENTE encerra (fecha stdin)
```

**Regra crítica:** Nenhum método pode ser chamado antes do handshake
`initialize`/`notifications/initialized` completar. O servidor deve retornar
erro `-32600` (Invalid Request) para qualquer método que chegar fora de ordem.

**Version negotiation:** O campo `protocolVersion` no `initialize` é uma proposta do cliente.
O servidor responde com a versão que aceita suportar (igual ou inferior).
Se as versões forem incompatíveis, o servidor deve retornar erro e encerrar a sessão.

---

## Labs desta Fase

| Lab | Arquivo | Objetivo |
|-----|---------|----------|
| Cliente JSON-RPC (Python) | [labs/lab_01_jsonrpc_manual.py](./labs/lab_01_jsonrpc_manual.py) | Enviar JSON-RPC manualmente, observar initialize/tools/call |
| Servidor MCP mínimo (Python) | [labs/lab_01b_server_minimal.py](./labs/lab_01b_server_minimal.py) | Servidor MCP sem SDK — implementa echo e add |
| Cliente JSON-RPC (Go) | [labs-golang/lab_01_jsonrpc_manual.go](./labs-golang/lab_01_jsonrpc_manual.go) | Mesmo fluxo do cliente Python, em Go |
| Servidor MCP mínimo (Go) | [labs-golang/lab_01b_server_minimal.go](./labs-golang/lab_01b_server_minimal.go) | Servidor MCP sem SDK em Go com buffer correto |

**Como rodar (Python):**
```bash
cd treinamentos/AI/mcp/fase-01-o-protocolo
python labs/lab_01_jsonrpc_manual.py
```

**Como rodar (Go):**
```bash
cd treinamentos/AI/mcp/fase-01-o-protocolo/labs-golang
go run lab_01b_server_minimal.go  # servidor standalone
go run lab_01_jsonrpc_manual.go   # cliente (inicia o servidor automaticamente)
```

## Exercícios desta Fase

| Exercício | Desafio |
|-----------|---------|
| [ex_01_handshake](./exercicios/ex_01_handshake.py) | Handshake + 1 tool sem SDK |
| [ex_01_handshake](./exercicios-golang/ex_01_handshake.go) | Handshake + 1 tool sem SDK |

---

## Checkpoint Feynman

Ao final desta fase, explique sem consultar:

1. O que acontece se o cliente envia `tools/call` antes de `initialize`?
2. Por que toda response tem o mesmo `id` do request?
3. Qual a diferença entre uma Response e uma Notification?
4. Quando usar `isError:true` no result vs um JSON-RPC error? Qual o impacto no comportamento do Claude?
5. Por que o `id` deve ser `null` (não ausente) em um parse error response?

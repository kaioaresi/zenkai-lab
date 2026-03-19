# MCP — Model Context Protocol

> **Pergunta Gatilho:** Se o Claude é o cérebro do seu agente, o MCP é o sistema nervoso.
> Como você conecta ferramentas, dados e ações ao modelo de forma padronizada,
> sem reinventar a roda a cada integração?

---

## O que é MCP

MCP (Model Context Protocol) é um protocolo aberto da Anthropic que padroniza
como modelos de linguagem se comunicam com ferramentas externas, dados e serviços.

```
SEM MCP:                        COM MCP:

LLM ←→ integration-A           LLM ←→ MCP Client ←→ MCP Server A
LLM ←→ integration-B                              ←→ MCP Server B
LLM ←→ integration-C                              ←→ MCP Server C
(cada um reinventa)             (protocolo único, qualquer servidor)
```

**Base técnica:** JSON-RPC 2.0 sobre stdio (local) ou HTTP+SSE (remoto)

---

## Estrutura do Treinamento

| Fase | Foco | Tempo |
|------|------|-------|
| [Fase 1 — O Protocolo](./fase-01-o-protocolo/) | JSON-RPC cru, handshake, lifecycle | Semana 1 |
| [Fase 2 — O Servidor](./fase-02-o-servidor/) | SDK, Tools, error handling | Semana 2 |
| [Fase 3 — Os Recursos](./fase-03-os-recursos/) | Resources, Prompts, Sampling | Semana 3 |
| [Fase 4 — Produção](./fase-04-producao/) | SSE transport, auth, deploy | Semana 4 |
| [Fase 5 — Testes e Debugging](./fase-05-testes/) | MCP Inspector, testes de integração, unit tests | Semana 5 |

---

## Rotina Diária (70/30)

```
Prática (70%): 63 minutos
  └── Labs Go + Python, debugging, construção

Teoria (30%):  27 minutos
  └── Spec oficial sob demanda (durante prática, não antes)

Total: 90 minutos/dia
```

---

## Documentação Oficial

- **Spec:** https://spec.modelcontextprotocol.io/specification/
- **TypeScript SDK:** https://github.com/modelcontextprotocol/typescript-sdk
- **Python SDK:** https://github.com/modelcontextprotocol/python-sdk
- **Go SDK (community):** https://github.com/mark3labs/mcp-go
- **Claude Code MCP:** https://docs.anthropic.com/en/docs/claude-code/mcp
- **JSON-RPC 2.0:** https://www.jsonrpc.org/specification
- **MCP Inspector:** `npx @modelcontextprotocol/inspector` (debug oficial)

---

## Checkpoints Feynman (validação final)

1. Explique o lifecycle completo: stdin start → initialize → tools/list → tools/call
2. Por que `initialize` deve ser o primeiro método chamado?
3. Diferença entre Tool, Resource e Prompt — caso de uso real para cada
4. Quando usar stdio vs SSE transport?
5. O que acontece se o server retorna error code -32601?
6. Como você prova que seu servidor está conforme a spec MCP?

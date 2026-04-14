# Guia: MCP Inspector

## O que é

O MCP Inspector é a ferramenta oficial de debug da Anthropic para servidores MCP.
Ele fornece uma UI web que permite:
- Testar qualquer servidor MCP manualmente (como o lab_01 mas com interface visual)
- Ver o JSON-RPC cru sendo trocado
- Chamar tools, listar resources, invocar prompts
- Validar o comportamento sem precisar do Claude Code

## Instalação (sem instalação permanente)

```bash
npx @modelcontextprotocol/inspector
```

## Como usar com um servidor stdio

```bash
# Inicia o inspector conectado ao seu servidor
npx @modelcontextprotocol/inspector python /caminho/lab_01b_server_minimal.py

# Ou com Go
npx @modelcontextprotocol/inspector go run /caminho/lab_01b_server_minimal.go
```

Acesse `http://localhost:5173` no navegador.

## Como usar com um servidor SSE

```bash
# 1. Inicie seu servidor SSE primeiro
go run lab_04_sse_server.go

# 2. Conecte o inspector
npx @modelcontextprotocol/inspector --url http://localhost:8080/sse
```

## O que testar no Inspector

### Checklist de conformidade mínima:

1. **Initialize** — clique em "Connect" e verifique:
   - `protocolVersion` na response é `2024-11-05` ou mais recente
   - `capabilities` está presente
   - `serverInfo` está presente

2. **tools/list** — clique em "Tools" e verifique:
   - Cada tool tem `name`, `description`, `inputSchema`
   - `inputSchema.required` está definido para campos obrigatórios
   - Os tipos dos campos estão corretos (`"type": "string"`, `"type": "number"`)

3. **tools/call sucesso** — execute uma tool com args válidos e verifique:
   - Response tem `result.content` (array)
   - Response tem `result.isError: false`

4. **tools/call erro de execução** — execute com args inválidos e verifique:
   - Response tem `result.isError: true` (não `"error"` JSON-RPC)
   - O conteúdo descreve o erro claramente

5. **Método inválido** — teste via JSON raw e verifique:
   - Error code `-32601` para método desconhecido

## Dicas de Debug

```bash
# Ver os logs do Claude Code para debug MCP:
# macOS/Linux: ~/.claude/logs/mcp-*.log

# Ativar debug verbose no Claude Code:
export CLAUDE_MCP_DEBUG=true
claude  # reinicie

# Ver quais servidores MCP estão conectados:
# No Claude Code: /mcp-status
```

## Por que o Inspector é mais confiável que "funciona no meu Claude Code"

| Critério | Claude Code | MCP Inspector |
|----------|------------|---------------|
| Reproduzível por outros | Depende da config | Sim — mesmos comandos |
| Mostra JSON-RPC cru | Não diretamente | Sim |
| Testa edge cases fácil | Difícil | Sim |
| Independente de versão do Claude | Não | Sim |
| Conforme spec | Melhor esforço | Valida spec |

# Fase 2: O Servidor

> **Pergunta Gatilho:** O SDK esconde o protocolo — mas você agora sabe o que está embaixo.
> Como você constrói um servidor completo, com error handling real,
> sem depender de "funciona na minha máquina"?

---

## A Analogia Feynman: O Garçom Profissional

Um garçom iniciante apenas anota pedidos. Um garçom experiente:
- Valida o pedido ("esse prato tem glúten, o senhor tem restrição?")
- Trata erros ("esse item acabou — posso sugerir uma alternativa?")
- Mantém estado ("o senhor pediu sem sal — vou avisar a cozinha")
- Escala ("estou com 10 mesas — ainda assim entrego no tempo certo")

Seu servidor MCP deve ser o garçom experiente.

---

## Conceito Core: SDK mcp-go

O SDK Go para MCP mais usado é o `mcp-go` da mark3labs.

```go
// go get github.com/mark3labs/mcp-go/mcp
// go get github.com/mark3labs/mcp-go/server

import (
    "github.com/mark3labs/mcp-go/mcp"
    "github.com/mark3labs/mcp-go/server"
)

s := server.NewMCPServer("meu-servidor", "1.0.0",
    server.WithToolCapabilities(false),
)

// Define uma tool com schema tipado
s.AddTool(mcp.NewTool("buscar_usuario",
    mcp.WithDescription("Busca um usuário pelo ID"),
    mcp.WithNumber("id", mcp.Required(), mcp.Description("ID do usuário")),
),
func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
    // ERRADO (pode panic se o campo não existir ou tiver tipo errado):
    // id := req.Params.Arguments["id"].(float64)

    // CORRETO (retorna error controlado):
    id, err := req.RequireFloat("id")
    if err != nil {
        return mcp.NewToolResultError("'id' é obrigatório e deve ser número"), nil
    }
    return mcp.NewToolResultText(fmt.Sprintf("Usuário %d encontrado", int(id))), nil
})

// Inicia com transport stdio
if err := server.ServeStdio(s); err != nil {
    log.Fatal(err)
}
```

### Por que o Schema de Tool Importa

O `inputSchema` não é decorativo — o Claude usa para:
1. Saber quais argumentos passar
2. Validar os valores antes de enviar
3. Gerar interface na UI do Claude Code

Se o schema está errado, o Claude passa argumentos incorretos.
Se está vazio, o Claude não sabe como usar a tool.

---

## Error Handling Real

```go
func handleBuscarUsuario(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
    // Use RequireFloat/RequireString — retorna error controlado, não panic
    id, err := req.RequireFloat("id")
    if err != nil {
        // Argumento ausente ou tipo errado → ToolResultError (IsError: true)
        return mcp.NewToolResultError("argumento 'id' é obrigatório e deve ser número"), nil
    }

    if id <= 0 {
        return mcp.NewToolResultError("'id' deve ser um número positivo"), nil
    }

    usuario, err := db.BuscarPorID(ctx, int(id))
    if err != nil {
        // Erro interno: não exponha detalhes do banco ao cliente
        log.Printf("db error: %v", err)
        return mcp.NewToolResultError("erro ao buscar usuário"), nil
    }

    return mcp.NewToolResultText(usuario.JSON()), nil
}
```

**Regra:** Retorne `error` do handler apenas para falhas de protocolo.
Para falhas de negócio, use `mcp.NewToolResultError()`.

---

## Labs desta Fase

| Lab | Objetivo | Linguagem |
|-----|---------|-----------|
| [lab_02_server_sdk.py](./labs/lab_02_server_sdk.py) | Servidor com Python SDK (FastMCP) | Python |
| [lab_02_server_sdk.go](./labs-golang/lab_02_server_sdk.go) | Servidor com mcp-go | Go |
| [lab_02b_error_handling.go](./labs-golang/lab_02b_error_handling.go) | Error handling completo (4 níveis) | Go |

## Exercícios desta Fase

| Exercício | Desafio | Linguagem |
|-----------|---------|-----------|
| [ex_02_server_completo.go](./exercicios-golang/ex_02_server_completo.go) | Server com 3 tools + error handling | Go |
| [ex_02_server_completo.py](./exercicios/ex_02_server_completo.py) | Server com 3 tools + estado em memória | Python |

---

## Checkpoint Feynman

1. Por que o handler deve retornar `mcp.NewToolResultError()` em vez de `error`?
2. O que acontece se o schema de uma tool declara `required: ["id"]` mas o handler não valida esse campo?
3. Como você testa o servidor sem o Claude Code?

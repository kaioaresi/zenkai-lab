# Fase 5: Testes e Debugging

> **Pergunta Gatilho:** Seu servidor "funciona no meu Claude Code".
> Mas funciona para todo cliente MCP conforme a spec?
> Como você prova isso antes de ir para produção?

---

## A Analogia Feynman: O Médico vs. o Curandeiro

O curandeiro diz "funciona — vi com meus próprios olhos".
O médico diz "funciona — temos evidência clínica reproduzível".

Um servidor MCP que só foi testado "abrindo o Claude Code e tentando"
é o curandeiro. Testes automatizados + MCP Inspector = o médico.

---

## Ferramentas de Teste e Debug

### MCP Inspector (Ferramenta Oficial)
```bash
npx @modelcontextprotocol/inspector
```
- UI web para testar qualquer servidor MCP manualmente
- Mostra o JSON-RPC cru (como o lab 01, mas com UI)
- Perfeito para debug rápido sem precisar do Claude Code

### Teste de Integração (subprocesso)
- Sobe o servidor como subprocesso real
- Faz handshake completo via stdin/stdout
- Verifica o protocolo end-to-end

### Unit Tests de Handlers
- Testa handlers individualmente sem subprocesso
- Mais rápido, mais granular
- Não substitui integração, complementa

---

## Labs desta Fase

| Lab | Objetivo | Linguagem |
|-----|---------|-----------|
| [lab_05_integration_test.go](./labs-golang/lab_05_integration_test.go) | Teste de integração: sobe servidor e testa protocolo | Go |
| [lab_05b_unit_test.go](./labs-golang/lab_05b_unit_test.go) | Unit tests de handlers (requer server_para_testar.go) | Go |
| [server_para_testar.go](./labs-golang/server_para_testar.go) | Servidor de exemplo com handlers testáveis | Go |
| [lab_05_integration_test.py](./labs/lab_05_integration_test.py) | Teste de integração em Python | Python |
| [inspector_guide.md](./labs/inspector_guide.md) | Guia do MCP Inspector | Referência |

### Setup para rodar os labs Go

```bash
cd labs-golang
go mod init mcp-lab-05
go get github.com/mark3labs/mcp-go@latest

# Testes de integração (sobem o servidor lab_01b como subprocesso)
go test -v -run TestHandshake
go test -v -run TestToolsList
go test -v  # todos

# Unit tests (testam handlers de server_para_testar.go diretamente)
go test -v -run TestCalcular
go test -v -run TestAnalisar
```

## Exercícios desta Fase

| Exercício | Desafio |
|-----------|---------|
| [ex_05_test_server.go](./exercicios-golang/ex_05_test_server.go) | Escreva testes para o servidor do exercício 2 |

---

## Checkpoint Feynman

1. Qual a diferença entre um teste de integração e um unit test de handler MCP?
2. Por que o MCP Inspector é mais confiável que "funcionou no Claude Code"?
3. O que testar além do happy path? (error codes, isError, versão do protocolo)
4. Como garantir que um novo cliente MCP vai funcionar com seu servidor?

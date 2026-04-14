/*
EXERCÍCIO 1: Handshake Completo + Tool Funcional (Go)
======================================================
Desafio: Sem consultar o lab anterior, implemente do zero:

1. Um servidor MCP que:
   - Responde ao initialize com capabilities corretas
   - Lida com a notification initialized
   - Expõe pelo menos 1 tool com inputSchema válido
   - Retorna error -32601 para métodos desconhecidos
   - Retorna error -32600 se receber tools/call antes de initialize

2. Conecte ao Claude Code via .mcp.json:
   {
     "mcpServers": {
       "ex01": {
         "command": "go",
         "args": ["run", "<caminho>/ex_01_handshake.go"]
       }
     }
   }

3. Confirme que a tool aparece no Claude Code e funciona

Validação (Feynman):
  Explique para alguém o que acontece em cada troca de mensagem,
  sem olhar para o código.

Dica: use os tipos de Request/Response do lab anterior como base.
      Não copie — reimplemente.
*/
package main

// TODO: implemente o servidor aqui
//
// Estrutura sugerida:
//
// type Request struct { ... }
// type Response struct { ... }
//
// func handleInitialize(...) Response { ... }
// func handleToolsList(...) Response { ... }
// func handleToolsCall(...) Response { ... }
//
// func main() {
//     // loop: lê stdin linha por linha, despacha para handlers
// }
//
// Sua tool pode ser qualquer coisa simples:
// - Calculadora (soma, subtração)
// - Conversor de temperatura
// - Gerador de UUID
// - Validador de CPF/CNPJ

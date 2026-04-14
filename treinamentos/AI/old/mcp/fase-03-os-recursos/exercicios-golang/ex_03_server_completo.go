/*
EXERCÍCIO 3: Server Completo — Tools + Resources + Prompts (Go)
================================================================
Desafio: Construa um servidor MCP que combine os três primitivos.

Tema sugerido: "Gerenciador de Snippets de Código"

Tools (ações com side effects):
  - salvar_snippet(linguagem, titulo, codigo, tags)
  - deletar_snippet(id)
  - buscar_snippet(query) — busca por título ou tag

Resources (dados consultáveis):
  - snippets://index         → lista todos os snippets
  - snippets://{id}          → conteúdo de um snippet específico
  - snippets://lang/{lang}   → snippets de uma linguagem

Prompts (templates parametrizados):
  - revisar_snippet(id)      → template que inclui o código do snippet para revisão
  - documentar_snippet(id)   → template para gerar docstring do snippet

Critérios de validação:
  1. Todas as tools têm inputSchema completo (required, description, types)
  2. Resources retornam conteúdo correto mesmo com IDs inexistentes (erro claro)
  3. Prompts incluem o conteúdo real do snippet na mensagem gerada
  4. Estado é consistente entre Tools e Resources
     (snippet salvo via tool aparece no resource imediatamente)

Checkpoint Feynman (antes de olhar a solução):
  - Sem consultar, explique por que Resources e Tools coexistem no mesmo servidor
  - O que acontece no protocolo quando o Claude "lê" um resource?
  - Por que Prompts retornam uma lista de Messages em vez de uma string?

Setup:
  go mod init mcp-ex03
  go get github.com/mark3labs/mcp-go@latest
*/
package main

// TODO: implemente aqui

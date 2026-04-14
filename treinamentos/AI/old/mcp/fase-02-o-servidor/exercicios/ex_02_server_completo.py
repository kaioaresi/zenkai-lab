"""
EXERCÍCIO 2: Servidor MCP Completo (Python/FastMCP)
====================================================
Desafio: Construa um servidor MCP com FastMCP que:

1. Exponha 3 tools relacionadas a um domínio coerente.
   Sugestões:
   - Gerenciador de tarefas (criar, listar, marcar como feito)
   - Analisador de texto (palavras, legibilidade, idioma)
   - Cache em memória (set, get, delete, list keys)
   - Calculadora científica (funções trigonométricas, logaritmos)

2. Cada tool deve ter:
   - Type hints completos (FastMCP gera o schema automaticamente)
   - Validação explícita dos argumentos
   - Retorno informativo (não apenas "ok")

3. Estado compartilhado entre tools (ex: lista de tarefas em memória)
   usando uma variável global ou uma classe com instância única.

4. Conecte ao Claude Code e execute as 3 tools via chat.

5. Checkpoint Feynman:
   Sem olhar o código, explique:
   - Como o FastMCP descobre os argumentos da tool sem schema explícito?
   - O que aconteceria se você não colocasse type hint em um parâmetro?
   - Qual a diferença entre retornar uma string e levantar uma Exception?

Comparação com Go:
  Go:     s.AddTool(mcp.NewTool(...), handler) — schema explícito
  Python: @mcp.tool() com type hints           — schema inferido

Setup:
  pip install mcp fastmcp

Rodar:
  python ex_02_server_completo.py

Conectar ao Claude Code (.mcp.json):
  {
    "mcpServers": {
      "ex02-python": {
        "command": "python",
        "args": ["<caminho>/ex_02_server_completo.py"]
      }
    }
  }
"""
from mcp.server.fastmcp import FastMCP

# TODO: implemente aqui
# mcp_server = FastMCP("ex02")
#
# Estado compartilhado (exemplo para gerenciador de tarefas):
# tarefas: dict[str, dict] = {}
#
# @mcp_server.tool()
# def criar_tarefa(titulo: str, descricao: str = "") -> str:
#     """Cria uma nova tarefa com título e descrição opcional"""
#     ...
#
# @mcp_server.tool()
# def listar_tarefas() -> str:
#     """Lista todas as tarefas com seu status"""
#     ...
#
# @mcp_server.tool()
# def concluir_tarefa(titulo: str) -> str:
#     """Marca uma tarefa como concluída"""
#     ...
#
# if __name__ == "__main__":
#     mcp_server.run()

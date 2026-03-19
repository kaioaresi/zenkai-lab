"""
EXERCÍCIO 1: Handshake Completo + Tool Funcional (Python)
==========================================================
Desafio: Sem consultar o lab anterior, implemente do zero:

1. Um servidor MCP que:
   - Responde ao initialize com capabilities corretas
   - Lida com a notification initialized (sem response)
   - Expõe pelo menos 1 tool com inputSchema válido
   - Retorna error -32601 para métodos desconhecidos
   - Retorna error -32600 se receber tools/call antes de initialize

2. Conecte ao Claude Code via .mcp.json:
   {
     "mcpServers": {
       "ex01": {
         "command": "python",
         "args": ["<caminho>/ex_01_handshake.py"]
       }
     }
   }

3. Confirme que a tool aparece no Claude Code e funciona

Validação (Feynman):
  Explique para alguém o que acontece em cada troca de mensagem,
  sem olhar para o código.

Dica: use sys.stdin/stdout e json. Não use nenhuma biblioteca MCP.
"""

import sys
import json

# TODO: implemente o servidor aqui
#
# Estrutura sugerida:
#
# initialized = False
#
# def send(obj): ...
# def error_response(id, code, message): ...
# def handle_initialize(id, params): ...
# def handle_tools_list(id): ...
# def handle_tools_call(id, params): ...
#
# for line in sys.stdin:
#     msg = json.loads(line)
#     # dispatch por msg["method"]

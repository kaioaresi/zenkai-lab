"""
LAB 4B: Servidor MCP SSE com Python FastMCP
============================================
Objetivo: Implementar o mesmo servidor SSE em Python com FastMCP.
          Demonstrar a diferença de DX entre Go e Python.

Setup:
  pip install "mcp[cli]" fastmcp

Rodar:
  python lab_04b_fastmcp_python.py
  # Escuta em http://localhost:8081/sse

Testar com MCP Inspector:
  npx @modelcontextprotocol/inspector http://localhost:8081/sse

Conectar ao Claude Code (.mcp.json):
  {
    "mcpServers": {
      "lab04-python": {
        "url": "http://localhost:8081/sse"
      }
    }
  }

Comparação de DX (mesmo servidor, duas linguagens):
  Go (30+ linhas por tool) vs Python (5 linhas por tool)
  Go (config explícita de SSE) vs Python (mcp_server.run(transport="sse"))

  O protocolo é IDÊNTICO. A DX é radicalmente diferente.
  Escolha baseada em: ecossistema, performance, team, deploy.

Feynman: "O MCP Inspector vai ver o mesmo protocolo nos dois servidores.
          Por quê? Porque o protocolo é independente da linguagem."
"""

from mcp.server.fastmcp import FastMCP
from datetime import datetime
import platform, sys

mcp_server = FastMCP(
    "lab04-python-sse",
    instructions="Servidor MCP SSE em Python. Demonstra que o protocolo é language-agnostic."
)


@mcp_server.tool()
def ping() -> str:
    """Retorna pong com informações do servidor Python"""
    return (
        f"pong — servidor: lab04-python-sse\n"
        f"transport: HTTP+SSE\n"
        f"timestamp: {datetime.now().isoformat()}\n"
        f"python: {sys.version.split()[0]}\n"
        f"platform: {platform.system()}"
    )


@mcp_server.tool()
def info_conexao() -> str:
    """Retorna informações sobre a conexão SSE atual"""
    return (
        "Transport: HTTP+SSE\n"
        "Base URL: http://localhost:8081\n"
        "\nDiferença de DX vs Go:\n"
        "  Go: AddTool(mcp.NewTool(...), handler) — explícito, verbose\n"
        "  Python: @mcp.tool() decorator — conciso, Pythônico\n"
        "\nProtocolo idêntico. DX diferente."
    )


@mcp_server.tool()
def calcular(a: float, b: float, operacao: str) -> str:
    """Operações matemáticas: soma, subtracao, multiplicacao, divisao"""
    ops = {
        "soma": ("+", a + b),
        "subtracao": ("-", a - b),
        "multiplicacao": ("×", a * b),
        "divisao": ("÷", a / b if b != 0 else None),
    }
    if operacao not in ops:
        return f"ERRO: operação '{operacao}' não suportada. Use: {', '.join(ops)}"
    simbolo, resultado = ops[operacao]
    if resultado is None:
        return "ERRO: divisão por zero"
    return f"{a} {simbolo} {b} = {resultado:.6g}"


if __name__ == "__main__":
    print("Iniciando servidor MCP SSE em Python...")
    print("URL: http://localhost:8081/sse")
    print("Conecte via Claude Code: { \"url\": \"http://localhost:8081/sse\" }")
    print("MCP Inspector: npx @modelcontextprotocol/inspector http://localhost:8081/sse")
    mcp_server.run(transport="sse", host="0.0.0.0", port=8081)

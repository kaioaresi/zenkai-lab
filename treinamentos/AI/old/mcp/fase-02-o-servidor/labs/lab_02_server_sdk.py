"""
LAB 2: Servidor MCP com Python SDK (FastMCP)
=============================================
Objetivo: Construir o mesmo servidor do lab Go usando FastMCP,
          observando a diferença de DX (Developer Experience).

Setup:
  pip install mcp fastmcp

Rodar:
  python lab_02_server_sdk.py

Conectar ao Claude Code (.mcp.json):
  {
    "mcpServers": {
      "lab02-python": {
        "command": "python",
        "args": ["<caminho>/lab_02_server_sdk.py"]
      }
    }
  }

Comparação com Go:
  Go: s.AddTool(mcp.NewTool(...), handler)  — schema explícito + função separada
  Python: @mcp.tool() decorator             — schema inferido dos type hints

Feynman: "O protocolo é o mesmo. O SDK é a diferença de DX."
"""
from mcp.server.fastmcp import FastMCP
import math

mcp_server = FastMCP("lab02-python")


@mcp_server.tool()
def calcular(a: float, b: float, operacao: str) -> str:
    """Realiza operações matemáticas: soma, subtracao, multiplicacao, divisao, potencia"""
    match operacao:
        case "soma":
            return f"{a} + {b} = {a + b}"
        case "subtracao":
            return f"{a} - {b} = {a - b}"
        case "multiplicacao":
            return f"{a} × {b} = {a * b}"
        case "divisao":
            if b == 0:
                return "ERRO: divisão por zero"
            return f"{a} ÷ {b} = {a / b:.6g}"
        case "potencia":
            return f"{a} ^ {b} = {math.pow(a, b):.6g}"
        case _:
            return f"ERRO: operação '{operacao}' não suportada"


@mcp_server.tool()
def analisar_texto(texto: str) -> str:
    """Analisa um texto e retorna estatísticas: palavras, caracteres, frases"""
    if not texto.strip():
        return "ERRO: texto não pode estar vazio"

    palavras = len(texto.split())
    chars = len(texto)
    chars_sem_espaco = len(texto.replace(" ", ""))
    frases = sum(1 for c in texto if c in ".!?") or 1
    tempo_leitura = palavras / 200.0  # ~200 palavras/min

    return (
        f"Análise do texto:\n"
        f"- Palavras: {palavras}\n"
        f"- Caracteres (total): {chars}\n"
        f"- Caracteres (sem espaço): {chars_sem_espaco}\n"
        f"- Frases: {frases}\n"
        f"- Tempo de leitura: {tempo_leitura:.1f} minutos\n"
        f"- Densidade lexical: {palavras / frases:.1f} palavras/frase"
    )


@mcp_server.tool()
def converter_unidade(valor: float, de: str, para: str) -> str:
    """Converte entre unidades de temperatura, distância e peso.

    Temperatura: celsius, fahrenheit, kelvin
    Distância: km, miles, metros
    Peso: kg, lbs, gramas
    """
    de = de.lower().strip()
    para = para.lower().strip()

    # Temperatura: converte tudo para Celsius como base
    temp_units = {"celsius", "fahrenheit", "kelvin"}
    dist_units = {"km", "miles", "metros"}
    peso_units = {"kg", "lbs", "gramas"}

    def to_celsius(v: float, origem: str) -> float:
        if origem == "fahrenheit":
            return (v - 32) * 5 / 9
        if origem == "kelvin":
            return v - 273.15
        return v

    def from_celsius(c: float, destino: str) -> float:
        if destino == "fahrenheit":
            return c * 9 / 5 + 32
        if destino == "kelvin":
            return c + 273.15
        return c

    def to_km(v: float, origem: str) -> float:
        if origem == "miles":
            return v * 1.60934
        if origem == "metros":
            return v / 1000
        return v

    def from_km(km: float, destino: str) -> float:
        if destino == "miles":
            return km / 1.60934
        if destino == "metros":
            return km * 1000
        return km

    def to_kg(v: float, origem: str) -> float:
        if origem == "lbs":
            return v * 0.453592
        if origem == "gramas":
            return v / 1000
        return v

    def from_kg(kg: float, destino: str) -> float:
        if destino == "lbs":
            return kg / 0.453592
        if destino == "gramas":
            return kg * 1000
        return kg

    if de in temp_units and para in temp_units:
        resultado = from_celsius(to_celsius(valor, de), para)
    elif de in dist_units and para in dist_units:
        resultado = from_km(to_km(valor, de), para)
    elif de in peso_units and para in peso_units:
        resultado = from_kg(to_kg(valor, de), para)
    else:
        return f"ERRO: conversão '{de}' → '{para}' não suportada"

    return f"{valor:.4g} {de} = {resultado:.4g} {para}"


if __name__ == "__main__":
    mcp_server.run()  # stdio por padrão

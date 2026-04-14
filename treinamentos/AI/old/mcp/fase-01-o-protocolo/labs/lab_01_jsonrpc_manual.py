"""
LAB 1: JSON-RPC Manual — Vendo o Protocolo MCP Cru
====================================================
Objetivo: Enviar mensagens JSON-RPC diretamente para um servidor MCP
          e observar as respostas sem usar SDK.

Pré-requisito:
  pip install mcp

Feynman: "Se você não consegue explicar o que está acontecendo
          neste arquivo linha por linha, você não entende MCP."
"""

import subprocess
import json
import sys
import time
import os


def send_message(proc: subprocess.Popen, message: dict) -> dict | None:
    """Envia uma mensagem JSON-RPC para o servidor e lê a resposta."""
    line = json.dumps(message) + "\n"
    print(f"\n[SEND] {json.dumps(message, indent=2)}")

    proc.stdin.write(line)
    proc.stdin.flush()

    # Notifications não têm response (sem campo "id")
    if "id" not in message:
        return None

    response_line = proc.stdout.readline()
    response = json.loads(response_line)
    print(f"[RECV] {json.dumps(response, indent=2)}")
    return response


def main():
    # Inicia o servidor MCP local (lab_01b_server_minimal.py) como subprocesso.
    # Usamos o servidor local para garantir portabilidade e controle total do protocolo.
    lab_dir = os.path.dirname(os.path.abspath(__file__))
    server_cmd = [sys.executable, os.path.join(lab_dir, "lab_01b_server_minimal.py")]

    print("Iniciando servidor MCP...")
    proc = subprocess.Popen(
        server_cmd,
        stdin=subprocess.PIPE,
        stdout=subprocess.PIPE,
        stderr=subprocess.DEVNULL,  # DEVNULL evita deadlock: PIPE pode bloquear se stderr encher
        text=True,
        bufsize=1
    )

    time.sleep(1)  # Aguarda o servidor iniciar

    # =============================================
    # PASSO 1: INITIALIZE — handshake obrigatório
    # =============================================
    # O cliente DEVE enviar initialize antes de qualquer coisa.
    # O servidor responde com suas capabilities.
    init_response = send_message(proc, {
        "jsonrpc": "2.0",
        "id": 1,
        "method": "initialize",
        "params": {
            "protocolVersion": "2024-11-05",
            "capabilities": {
                "roots": {"listChanged": False}
            },
            "clientInfo": {
                "name": "mcp-lab-client",
                "version": "1.0.0"
            }
        }
    })

    if "error" in init_response:
        print(f"ERRO no initialize: {init_response['error']}")
        sys.exit(1)

    print(f"\nServidor suporta: {list(init_response['result']['capabilities'].keys())}")

    # =============================================
    # PASSO 2: INITIALIZED — notification de confirmação
    # =============================================
    # Após initialize, o cliente DEVE enviar esta notification.
    # Note: sem "id" — não espera resposta.
    send_message(proc, {
        "jsonrpc": "2.0",
        "method": "notifications/initialized",
        "params": {}
    })

    # =============================================
    # PASSO 3: TOOLS/LIST — listar tools disponíveis
    # =============================================
    tools_response = send_message(proc, {
        "jsonrpc": "2.0",
        "id": 2,
        "method": "tools/list",
        "params": {}
    })

    tools = tools_response["result"]["tools"]
    print(f"\nTools disponíveis: {[t['name'] for t in tools]}")

    # =============================================
    # PASSO 4: TOOLS/CALL — chamar uma tool
    # =============================================
    # Chamamos a tool "echo" do servidor local com um argumento de texto.
    # Observe o campo "isError" na response:
    #   isError: false → tool executou com sucesso
    #   isError: true  → tool existe mas falhou (ex: args inválidos)
    # (erro de PROTOCOLO seria um JSON-RPC error field, não um result com isError)
    call_response = send_message(proc, {
        "jsonrpc": "2.0",
        "id": 3,
        "method": "tools/call",
        "params": {
            "name": "echo",
            "arguments": {"text": "hello mcp"}
        }
    })

    if call_response and "result" in call_response:
        result = call_response["result"]
        is_error = result.get("isError", False)
        content = result.get("content", [])
        text = content[0]["text"] if content else ""
        print(f"\nResposta da tool echo: '{text}' | isError={is_error}")
    elif call_response and "error" in call_response:
        print(f"\nErro de protocolo: {call_response['error']}")

    # =============================================
    # EXPERIMENTO: Quebrar o protocolo
    # =============================================
    print("\n--- EXPERIMENTO: JSON inválido ---")
    proc.stdin.write("isto não é json\n")
    proc.stdin.flush()
    error_response = json.loads(proc.stdout.readline())
    print(f"[RECV] {json.dumps(error_response, indent=2)}")
    # Qual error code você recebe? Por quê?

    proc.terminate()
    print("\nServidor encerrado.")


if __name__ == "__main__":
    main()

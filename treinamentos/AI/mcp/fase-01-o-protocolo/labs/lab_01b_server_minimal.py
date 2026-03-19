"""
LAB 1B: Servidor MCP Minimal — Sem SDK (Python)
================================================
Objetivo: Implementar um servidor MCP do zero, apenas com
          sys.stdin/stdout e json. Sem nenhuma biblioteca MCP.

Rodar:
  python lab_01b_server_minimal.py

Testar manualmente:
  echo '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2024-11-05","capabilities":{},"clientInfo":{"name":"test","version":"1.0"}}}' | python lab_01b_server_minimal.py

Feynman: "Implemente o protocolo na mão antes de usar o SDK.
          Quando o SDK falhar, você saberá onde olhar."
"""

import sys
import json
import logging

# Log vai para stderr — stdout é EXCLUSIVO para o protocolo MCP
logging.basicConfig(stream=sys.stderr, level=logging.DEBUG,
                    format='[%(levelname)s] %(message)s')

# Error codes JSON-RPC 2.0
ERR_PARSE_ERROR     = -32700
ERR_INVALID_REQUEST = -32600
ERR_METHOD_NOT_FOUND = -32601
ERR_INVALID_PARAMS  = -32602
ERR_INTERNAL_ERROR  = -32603

initialize_received = False  # True após receber initialize (antes da notification)
initialized = False          # True após receber notifications/initialized (sessão ativa)


def send(obj: dict):
    """Serializa e envia para stdout (protocolo stdio usa line-delimited JSON)."""
    print(json.dumps(obj), flush=True)
    logging.debug(f"SEND: {obj.get('result') or obj.get('error') or 'notification'}")


def error_response(id, code: int, message: str) -> dict:
    return {"jsonrpc": "2.0", "id": id, "error": {"code": code, "message": message}}


def handle_initialize(id, params: dict) -> dict:
    global initialize_received
    initialize_received = True
    return {
        "jsonrpc": "2.0",
        "id": id,
        "result": {
            "protocolVersion": "2024-11-05",
            "capabilities": {
                "tools": {},
            },
            "serverInfo": {"name": "minimal-mcp-py", "version": "1.0.0"},
        }
    }


def handle_tools_list(id) -> dict:
    return {
        "jsonrpc": "2.0",
        "id": id,
        "result": {
            "tools": [
                {
                    "name": "echo",
                    "description": "Retorna o texto enviado em maiúsculas",
                    "inputSchema": {
                        "type": "object",
                        "properties": {
                            "text": {"type": "string", "description": "Texto para converter"}
                        },
                        "required": ["text"]
                    }
                },
                {
                    "name": "add",
                    "description": "Soma dois números",
                    "inputSchema": {
                        "type": "object",
                        "properties": {
                            "a": {"type": "number"},
                            "b": {"type": "number"}
                        },
                        "required": ["a", "b"]
                    }
                }
            ]
        }
    }


def handle_tools_call(id, params: dict) -> dict:
    name = params.get("name")
    args = params.get("arguments", {})

    if name == "echo":
        text = args.get("text")
        if not text:
            # Erro de EXECUÇÃO: tool existe mas args são inválidos → isError:True no result
            return {
                "jsonrpc": "2.0", "id": id,
                "result": {
                    "content": [{"type": "text", "text": "erro: argumento 'text' é obrigatório"}],
                    "isError": True
                }
            }
        return {
            "jsonrpc": "2.0", "id": id,
            "result": {
                "content": [{"type": "text", "text": text.upper()}],
                "isError": False
            }
        }

    elif name == "add":
        try:
            a, b = float(args["a"]), float(args["b"])
        except (KeyError, TypeError, ValueError):
            # Erro de EXECUÇÃO: args inválidos → isError:True no result
            return {
                "jsonrpc": "2.0", "id": id,
                "result": {
                    "content": [{"type": "text", "text": "erro: 'a' e 'b' devem ser números"}],
                    "isError": True
                }
            }
        return {
            "jsonrpc": "2.0", "id": id,
            "result": {
                "content": [{"type": "text", "text": f"{a} + {b} = {a + b}"}],
                "isError": False
            }
        }

    else:
        # Tool não existe → também é erro de execução (não erro de protocolo)
        # isError:True permite ao Claude tentar uma tool diferente
        return {
            "jsonrpc": "2.0", "id": id,
            "result": {
                "content": [{"type": "text", "text": f"erro: tool '{name}' não encontrada"}],
                "isError": True
            }
        }


def main():
    logging.info("Servidor MCP minimal (Python) iniciado. Aguardando mensagens...")

    for line in sys.stdin:
        line = line.strip()
        if not line:
            continue

        # Parse do JSON
        try:
            msg = json.loads(line)
        except json.JSONDecodeError as e:
            send(error_response(None, ERR_PARSE_ERROR, f"JSON inválido: {e}"))
            continue

        method = msg.get("method", "")
        id_ = msg.get("id")  # None para notifications
        params = msg.get("params", {})

        logging.debug(f"RECV: method={method} id={id_}")

        # Verifica inicialização em dois passos:
        # 1. initialize_received: recebemos initialize (mas ainda não estamos prontos)
        # 2. initialized: recebemos notifications/initialized (sessão ativa)
        if not initialize_received and method != "initialize":
            send(error_response(id_, ERR_INVALID_REQUEST,
                                "servidor não inicializado: envie initialize primeiro"))
            continue

        if initialize_received and not initialized and method not in ("initialize", "notifications/initialized"):
            send(error_response(id_, ERR_INVALID_REQUEST,
                                "handshake incompleto: envie notifications/initialized após initialize"))
            continue

        # Dispatch
        if method == "initialize":
            send(handle_initialize(id_, params))

        elif method == "notifications/initialized":
            global initialized
            initialized = True
            logging.info("Cliente confirmou inicialização — sessão ativa")
            # Notification: não envia response

        elif method == "tools/list":
            send(handle_tools_list(id_))

        elif method == "tools/call":
            send(handle_tools_call(id_, params))

        else:
            if id_ is not None:  # só responde se não for notification
                send(error_response(id_, ERR_METHOD_NOT_FOUND,
                                    f"método '{method}' não suportado"))


if __name__ == "__main__":
    main()

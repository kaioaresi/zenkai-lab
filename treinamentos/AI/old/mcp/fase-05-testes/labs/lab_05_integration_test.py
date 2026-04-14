"""
LAB 5: Teste de Integração MCP (Python)
========================================
Testa o servidor lab_01b_server_minimal.py como subprocesso.

Rodar:
  pytest lab_05_integration_test.py -v
  # ou: python -m pytest lab_05_integration_test.py -v

Feynman: "pytest -v mostra cada teste passando ou falhando.
          É como o MCP Inspector, mas automatizado e reproduzível."
"""
import json
import os
import subprocess
import sys
import time
import pytest


class MCPTestClient:
    def __init__(self, server_path: str):
        self.proc = subprocess.Popen(
            [sys.executable, server_path],
            stdin=subprocess.PIPE,
            stdout=subprocess.PIPE,
            stderr=subprocess.DEVNULL,
            text=True,
            bufsize=1,
        )
        time.sleep(0.3)

    def send(self, msg: dict) -> dict | None:
        self.proc.stdin.write(json.dumps(msg) + "\n")
        self.proc.stdin.flush()
        if "id" not in msg:
            return None  # notification
        line = self.proc.stdout.readline()
        return json.loads(line)

    def initialize(self):
        resp = self.send({
            "jsonrpc": "2.0", "id": 1, "method": "initialize",
            "params": {
                "protocolVersion": "2024-11-05",
                "capabilities": {},
                "clientInfo": {"name": "test", "version": "1.0"}
            }
        })
        assert resp.get("error") is None, f"initialize failed: {resp.get('error')}"
        self.send({"jsonrpc": "2.0", "method": "notifications/initialized", "params": {}})

    def close(self):
        self.proc.stdin.close()
        self.proc.wait(timeout=2)


SERVER_PATH = os.path.join(
    os.path.dirname(__file__),
    "../../fase-01-o-protocolo/labs/lab_01b_server_minimal.py"
)


@pytest.fixture
def client():
    c = MCPTestClient(SERVER_PATH)
    yield c
    c.close()


@pytest.fixture
def initialized_client():
    c = MCPTestClient(SERVER_PATH)
    c.initialize()
    yield c
    c.close()


def test_handshake(client):
    resp = client.send({
        "jsonrpc": "2.0", "id": 1, "method": "initialize",
        "params": {
            "protocolVersion": "2024-11-05",
            "capabilities": {},
            "clientInfo": {"name": "test", "version": "1.0"}
        }
    })
    assert resp["error"] is None if "error" in resp else True
    assert "result" in resp
    result = resp["result"]
    assert result["protocolVersion"] == "2024-11-05"
    assert "capabilities" in result
    assert "serverInfo" in result
    print(f"\n✓ Handshake OK: {result['serverInfo']}")


def test_tools_list(initialized_client):
    resp = initialized_client.send({"jsonrpc": "2.0", "id": 2, "method": "tools/list", "params": {}})
    assert "error" not in resp or resp["error"] is None
    tools = resp["result"]["tools"]
    assert len(tools) >= 1, f"expected tools, got: {tools}"
    names = [t["name"] for t in tools]
    print(f"\n✓ tools/list: {names}")


def test_tool_call_success(initialized_client):
    resp = initialized_client.send({
        "jsonrpc": "2.0", "id": 3, "method": "tools/call",
        "params": {"name": "echo", "arguments": {"text": "hello mcp"}}
    })
    assert "result" in resp
    result = resp["result"]
    # isError DEVE ser False em sucesso
    assert result.get("isError") == False, f"expected isError:false, got {result.get('isError')}"
    assert len(result["content"]) > 0
    print(f"\n✓ tools/call success: isError=False text={result['content'][0]['text']}")


def test_tool_call_execution_error(initialized_client):
    """Erros de execução devem ser isError:true no result, não JSON-RPC error"""
    resp = initialized_client.send({
        "jsonrpc": "2.0", "id": 4, "method": "tools/call",
        "params": {"name": "add", "arguments": {"a": 5}}  # "b" ausente
    })
    # Não deve ser um JSON-RPC error
    assert "error" not in resp or resp["error"] is None, \
        "execution error should be in result.isError, not JSON-RPC error"
    result = resp["result"]
    assert result.get("isError") == True, f"expected isError:true for invalid args, got {result.get('isError')}"
    print(f"\n✓ execution error: isError=True content={result['content'][0]['text']}")


def test_method_not_found(initialized_client):
    resp = initialized_client.send({"jsonrpc": "2.0", "id": 5, "method": "metodo/inexistente"})
    assert "error" in resp and resp["error"] is not None
    assert resp["error"]["code"] == -32601, f"expected -32601, got {resp['error']['code']}"
    print(f"\n✓ method not found: code={resp['error']['code']}")


def test_parse_error_has_null_id(client):
    """Parse error deve ter id:null, não ausência do campo id"""
    client.proc.stdin.write("isto nao e json\n")
    client.proc.stdin.flush()
    line = client.proc.stdout.readline()
    resp = json.loads(line)
    assert "id" in resp, "parse error response missing 'id' field — spec requires id: null"
    assert resp["id"] is None, f"id should be null, got {resp['id']}"
    assert resp["error"]["code"] == -32700
    print(f"\n✓ parse error: id=null code=-32700")


def test_request_before_initialize(client):
    """tools/list antes de initialize deve retornar erro"""
    resp = client.send({"jsonrpc": "2.0", "id": 1, "method": "tools/list", "params": {}})
    assert "error" in resp and resp["error"] is not None
    print(f"\n✓ pre-initialize protection: code={resp['error']['code']}")

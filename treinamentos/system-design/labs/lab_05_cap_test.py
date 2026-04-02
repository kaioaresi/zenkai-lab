# -*- coding: utf-8 -*-
"""
LAB 5: Teste do Teorema CAP
=============================
Este script demonstra o CAP acontecendo na pratica.

Passos:
1. Escreve dados no cluster saudavel (C + A + P - tudo funciona!)
2. Simula particao de rede (bloqueia comunicacao entre nos)
3. Tenta escrever durante a particao
4. Observa o comportamento CP vs AP
5. Mede latencias com percentis

Como rodar:
    # Terminal 1: Inicia cluster em modo CP
    python labs/lab_05_cap_theorem.py CP

    # Terminal 2: Roda os testes
    python labs/lab_05_cap_test.py
"""

import httpx
import asyncio
import time
import json


BASE_URLS = {
    1: "http://localhost:8001",
    2: "http://localhost:8002",
    3: "http://localhost:8003",
}


async def write(node: int, key: str, value: str) -> dict:
    """Escreve em um no especifico."""
    async with httpx.AsyncClient(timeout=5.0) as client:
        try:
            resp = await client.post(
                f"{BASE_URLS[node]}/kv/{key}",
                json={"value": value}
            )
            return resp.json()
        except Exception as e:
            return {"status": "error", "detail": str(e)}


async def read(node: int, key: str) -> dict:
    """Le de um no especifico."""
    async with httpx.AsyncClient(timeout=5.0) as client:
        try:
            resp = await client.get(f"{BASE_URLS[node]}/kv/{key}")
            return resp.json()
        except Exception as e:
            return {"status": "error", "detail": str(e)}


async def partition(node: int, block_peer: int):
    """Cria particao entre dois nos."""
    async with httpx.AsyncClient(timeout=5.0) as client:
        await client.post(f"{BASE_URLS[node]}/partition/block/{block_peer}")


async def heal(node: int):
    """Remove todas as particoes de um no."""
    async with httpx.AsyncClient(timeout=5.0) as client:
        await client.post(f"{BASE_URLS[node]}/partition/unblock-all")


async def get_metrics(node: int) -> dict:
    """Busca metricas de um no."""
    async with httpx.AsyncClient(timeout=5.0) as client:
        resp = await client.get(f"{BASE_URLS[node]}/metrics")
        return resp.json()


async def get_all_data(node: int) -> dict:
    """Lista todos os dados de um no."""
    async with httpx.AsyncClient(timeout=5.0) as client:
        resp = await client.get(f"{BASE_URLS[node]}/kv")
        return resp.json()


async def change_mode(node: int, mode: str):
    """Muda o modo de um no."""
    async with httpx.AsyncClient(timeout=5.0) as client:
        resp = await client.post(f"{BASE_URLS[node]}/mode/{mode}")
        return resp.json()


def print_separator(title: str):
    print(f"\n{'='*60}")
    print(f"  {title}")
    print(f"{'='*60}")


async def test_scenario_1_healthy_cluster():
    """Cenario 1: Cluster saudavel - tudo funciona."""
    print_separator("CENARIO 1: Cluster Saudavel (sem particao)")

    print("\n[1] Escrevendo 'usuario:1' = 'Alice' no No 1...")
    result = await write(1, "usuario:1", "Alice")
    print(f"    Resultado: {json.dumps(result, indent=2)}")

    print("\n[2] Lendo 'usuario:1' de TODOS os nos...")
    for node_id in [1, 2, 3]:
        result = await read(node_id, "usuario:1")
        print(f"    No {node_id}: {result.get('value', 'NAO ENCONTRADO')}"
              f" (versao {result.get('version', '?')})")

    print("\n    RESULTADO: Todos os nos tem o mesmo dado. C + A + P!")


async def test_scenario_2_cp_mode():
    """Cenario 2: Modo CP durante particao."""
    print_separator("CENARIO 2: Modo CP - Particao de Rede")

    # Garante modo CP
    for node_id in [1, 2, 3]:
        await change_mode(node_id, "CP")

    print("\n[1] Criando particao: No 1 ISOLADO dos nos 2 e 3")
    await partition(1, 2)
    await partition(1, 3)

    print("\n[2] Tentando escrever 'usuario:2' = 'Bob' no No 1 (isolado)...")
    result = await write(1, "usuario:2", "Bob")
    print(f"    Resultado: {json.dumps(result, indent=2)}")
    print("\n    MODO CP: Escrita REJEITADA! O No 1 nao consegue confirmar")
    print("    com a maioria (quorum). Ele PREFERE ficar indisponivel a")
    print("    retornar dados potencialmente inconsistentes.")

    print("\n[3] Escrevendo no No 2 (conectado ao No 3)...")
    result = await write(2, "usuario:2", "Bob_via_no2")
    print(f"    Resultado: {json.dumps(result, indent=2)}")
    print("\n    No 2 consegue confirmar com No 3 (2/3 = quorum atingido).")

    # Restaura
    print("\n[4] Restaurando rede...")
    for node_id in [1, 2, 3]:
        await heal(node_id)


async def test_scenario_3_ap_mode():
    """Cenario 3: Modo AP durante particao."""
    print_separator("CENARIO 3: Modo AP - Particao de Rede")

    # Muda para modo AP
    for node_id in [1, 2, 3]:
        await change_mode(node_id, "AP")

    print("\n[1] Criando particao: No 1 ISOLADO dos nos 2 e 3")
    await partition(1, 2)
    await partition(1, 3)

    print("\n[2] Escrevendo 'config:tema' = 'escuro' no No 1 (isolado)...")
    result = await write(1, "config:tema", "escuro")
    print(f"    Resultado: {json.dumps(result, indent=2)}")
    print("\n    MODO AP: Escrita ACEITA! Mesmo sem replicar.")

    print("\n[3] Escrevendo 'config:tema' = 'claro' no No 2...")
    result = await write(2, "config:tema", "claro")
    print(f"    Resultado: {json.dumps(result, indent=2)}")

    print("\n[4] Lendo 'config:tema' de todos os nos...")
    for node_id in [1, 2, 3]:
        result = await read(node_id, "config:tema")
        print(f"    No {node_id}: valor='{result.get('value', '?')}' "
              f"versao={result.get('version', '?')}")

    print("\n    MODO AP: INCONSISTENCIA! No 1 tem 'escuro', Nos 2 e 3 tem 'claro'.")
    print("    O sistema esta DISPONIVEL, mas os dados estao DIVERGENTES.")

    # Restaura
    print("\n[5] Restaurando rede...")
    for node_id in [1, 2, 3]:
        await heal(node_id)


async def test_scenario_4_latency_percentiles():
    """Cenario 4: Medir percentis de latencia."""
    print_separator("CENARIO 4: Percentis de Latencia")

    # Garante modo AP para nao falhar escritas
    for node_id in [1, 2, 3]:
        await change_mode(node_id, "AP")
        await heal(node_id)

    num_writes = 100
    print(f"\n[1] Fazendo {num_writes} escritas no cluster saudavel...")

    for i in range(num_writes):
        node = (i % 3) + 1
        await write(node, f"bench:key{i}", f"value_{i}")

    print("\n[2] Percentis de latencia por no:")
    for node_id in [1, 2, 3]:
        metrics = await get_metrics(node_id)
        percs = metrics.get("latency_percentiles_ms", {})
        print(f"\n    No {node_id}:")
        print(f"      p50:  {percs.get('p50', 0):.2f} ms")
        print(f"      p90:  {percs.get('p90', 0):.2f} ms")
        print(f"      p95:  {percs.get('p95', 0):.2f} ms")
        print(f"      p99:  {percs.get('p99', 0):.2f} ms")
        print(f"      min:  {percs.get('min', 0):.2f} ms")
        print(f"      max:  {percs.get('max', 0):.2f} ms")

    # Agora com particao (pra ver a diferenca)
    print(f"\n[3] Criando particao e repetindo o teste...")
    await partition(1, 2)
    await partition(1, 3)

    for i in range(num_writes):
        await write(1, f"bench:part{i}", f"value_partitioned_{i}")

    metrics = await get_metrics(1)
    percs = metrics.get("latency_percentiles_ms", {})
    print(f"\n    No 1 (ISOLADO) apos mais {num_writes} escritas:")
    print(f"      p50:  {percs.get('p50', 0):.2f} ms")
    print(f"      p90:  {percs.get('p90', 0):.2f} ms")
    print(f"      p95:  {percs.get('p95', 0):.2f} ms")
    print(f"      p99:  {percs.get('p99', 0):.2f} ms")

    print("\n    OBSERVACAO: Latencia MUDA com particao! No modo AP, as escritas")
    print("    locais sao mais rapidas (sem esperar replicacao que vai falhar).")
    print("    No modo CP, as escritas falhariam e teriam latencia de timeout.")

    # Restaura
    for node_id in [1, 2, 3]:
        await heal(node_id)


async def main():
    print("\n" + "=" * 60)
    print("  LAB 5: TEOREMA CAP NA PRATICA")
    print("  Certifique-se que o cluster esta rodando:")
    print("  python labs/lab_05_cap_theorem.py CP")
    print("=" * 60)

    await test_scenario_1_healthy_cluster()
    await asyncio.sleep(1)

    await test_scenario_2_cp_mode()
    await asyncio.sleep(1)

    await test_scenario_3_ap_mode()
    await asyncio.sleep(1)

    await test_scenario_4_latency_percentiles()

    print_separator("RESUMO FINAL")
    print("""
    O que voce viu:

    1. Cluster saudavel: C + A + P funciona junto (sem particao)
    2. Modo CP + particao: REJEITA escritas para manter consistencia
    3. Modo AP + particao: ACEITA escritas mas fica inconsistente
    4. Latencia muda dependendo do modo e estado da rede

    O CAP nao e sobre "escolher 2 de 3 sempre".
    E sobre "o que voce faz QUANDO a particao acontece".
    """)


if __name__ == "__main__":
    asyncio.run(main())

"""
LAB 2C: Comparacao Strong vs Eventual Consistency
===================================================
Roda o MESMO teste contra ambas as versoes e compara:
- Latencia de escrita
- Latencia de leitura
- Taxa de leituras desatualizadas (stale reads)
- Throughput geral

Voce vai VER o trade-off na pratica.
"""

import asyncio
import aiohttp
import time
import random
import string


def random_key():
    return "key_" + "".join(random.choices(string.ascii_lowercase, k=4))


def random_value():
    return "val_" + "".join(random.choices(string.digits, k=6))


async def teste_escrita(session, url, num_ops):
    """Testa N escritas e mede latencia."""
    latencias = []
    erros = 0

    for i in range(num_ops):
        key = f"user_{i % 20}"  # 20 chaves distintas
        value = f"saldo_{random.randint(1000, 9999)}"
        t0 = time.time()
        try:
            async with session.post(
                f"{url}/set/{key}/{value}",
                timeout=aiohttp.ClientTimeout(total=10)
            ) as resp:
                lat = time.time() - t0
                latencias.append(lat)
                if resp.status != 200:
                    erros += 1
        except Exception:
            erros += 1
            latencias.append(time.time() - t0)

    return latencias, erros


async def teste_leitura_apos_escrita(session, url, num_ops):
    """
    Testa o padrao read-after-write:
    Escreve um valor e IMEDIATAMENTE tenta ler.
    Na consistencia eventual, pode ler o valor ANTIGO.
    """
    stale_reads = 0
    corretos = 0

    for i in range(num_ops):
        key = f"raw_test_{i}"
        value = f"novo_{random.randint(1000, 9999)}"

        # Escreve
        try:
            async with session.post(
                f"{url}/set/{key}/{value}",
                timeout=aiohttp.ClientTimeout(total=10)
            ) as resp:
                pass
        except Exception:
            continue

        # Le IMEDIATAMENTE
        try:
            async with session.get(
                f"{url}/get/{key}",
                timeout=aiohttp.ClientTimeout(total=10)
            ) as resp:
                if resp.status == 200:
                    data = await resp.json()
                    if data.get("value") == value:
                        corretos += 1
                    else:
                        stale_reads += 1
        except Exception:
            pass

    return corretos, stale_reads


async def testar_versao(nome, url, num_escritas, num_raw):
    """Testa uma versao completa."""
    print(f"\n{'='*60}")
    print(f"  TESTANDO: {nome}")
    print(f"{'='*60}")

    async with aiohttp.ClientSession() as session:
        # Teste 1: Throughput de escrita
        print(f"\n  [1/2] Teste de escrita ({num_escritas} operacoes)...")
        t0 = time.time()
        lats, erros = await teste_escrita(session, url, num_escritas)
        duracao = time.time() - t0

        lats_sorted = sorted(lats) if lats else [0]
        print(f"    Duracao:         {duracao:.2f}s")
        print(f"    Throughput:      {num_escritas/duracao:.1f} writes/s")
        print(f"    Latencia media:  {sum(lats)/len(lats)*1000:.1f}ms")
        print(f"    Latencia p50:    {lats_sorted[len(lats_sorted)//2]*1000:.1f}ms")
        print(f"    Latencia p99:    {lats_sorted[int(len(lats_sorted)*0.99)]*1000:.1f}ms")
        print(f"    Erros:           {erros}")

        # Teste 2: Read-after-write
        print(f"\n  [2/2] Teste read-after-write ({num_raw} operacoes)...")
        corretos, stale = await teste_leitura_apos_escrita(session, url, num_raw)
        total = corretos + stale
        print(f"    Leituras corretas: {corretos}/{total}")
        print(f"    Leituras stale:    {stale}/{total}")
        if total > 0:
            print(f"    Taxa de stale:     {stale/total*100:.1f}%")

        # Metricas do servidor
        try:
            async with session.get(f"{url}/metricas") as resp:
                if resp.status == 200:
                    data = await resp.json()
                    print(f"\n    --- Metricas do servidor ---")
                    for k, v in data.items():
                        print(f"    {k}: {v}")
        except Exception:
            pass

    print(f"\n{'='*60}")


async def main():
    num_escritas = 200
    num_raw = 50

    print("\n" + "="*60)
    print("  BATALHA: STRONG vs EVENTUAL CONSISTENCY")
    print("="*60)

    # Teste Strong Consistency (porta 8001)
    await testar_versao(
        "STRONG CONSISTENCY (espera todas as replicas)",
        "http://localhost:8001",
        num_escritas,
        num_raw
    )

    # Teste Eventual Consistency (porta 8002)
    await testar_versao(
        "EVENTUAL CONSISTENCY (replica assincrona)",
        "http://localhost:8002",
        num_escritas,
        num_raw
    )

    print("\n" + "="*60)
    print("  RESUMO: O QUE VOCE DEVERIA TER OBSERVADO")
    print("="*60)
    print("""
  STRONG CONSISTENCY:
    - Latencia de escrita ALTA (~50-150ms por write)
    - Throughput BAIXO
    - Read-after-write SEMPRE correto (0% stale)
    - Mais erros sob falha de replica

  EVENTUAL CONSISTENCY:
    - Latencia de escrita BAIXA (~1-5ms por write)
    - Throughput ALTO
    - Read-after-write PODE retornar dado antigo (stale)
    - Mais resiliente a falha de replica

  CONCLUSAO:
    Nao existe melhor ou pior. Existe o CERTO para cada caso.
    Saldo bancario? Strong. Likes no Instagram? Eventual.
    """)


if __name__ == "__main__":
    asyncio.run(main())

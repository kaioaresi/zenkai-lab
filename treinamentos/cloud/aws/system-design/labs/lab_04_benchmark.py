# -*- coding: utf-8 -*-
"""
LAB 4: Benchmark - Mede throughput em cada cenario
====================================================
Roda o MESMO teste de carga contra:
  1. Uma unica instancia
  2. Quatro instancias com load balancer

Voce vai VER a diferenca de throughput.
"""

import asyncio
import aiohttp
import time
import sys
from collections import Counter


async def benchmark(url, num_requests, concurrency):
    """Executa benchmark e retorna metricas."""
    resultados = {
        "sucesso": 0,
        "falha": 0,
        "latencias": [],
        "instancias": Counter()
    }

    semaforo = asyncio.Semaphore(concurrency)

    async def fazer_request(session, i):
        async with semaforo:
            inicio = time.time()
            try:
                async with session.post(
                    f"{url}/processar/dado-{i}",
                    timeout=aiohttp.ClientTimeout(total=30)
                ) as resp:
                    duracao = time.time() - inicio
                    resultados["latencias"].append(duracao)
                    if resp.status == 200:
                        resultados["sucesso"] += 1
                        body = await resp.json()
                        resultados["instancias"][body.get("instance", "?")] += 1
                    else:
                        resultados["falha"] += 1
            except Exception as e:
                resultados["falha"] += 1
                resultados["latencias"].append(time.time() - inicio)

    inicio_total = time.time()

    async with aiohttp.ClientSession() as session:
        tasks = [fazer_request(session, i) for i in range(num_requests)]
        await asyncio.gather(*tasks)

    duracao_total = time.time() - inicio_total
    lats = sorted(resultados["latencias"])
    total = resultados["sucesso"] + resultados["falha"]

    print(f"\n{'='*60}")
    print(f"  BENCHMARK: {url}")
    print(f"{'='*60}")
    print(f"  Requests totais:   {total}")
    print(f"  Concorrencia:      {concurrency}")
    print(f"  Sucesso:           {resultados['sucesso']}")
    print(f"  Falha:             {resultados['falha']}")
    print(f"  Duracao total:     {duracao_total:.2f}s")
    print(f"  Throughput:        {total/duracao_total:.1f} req/s")

    if lats:
        print(f"  Latencia media:    {sum(lats)/len(lats)*1000:.0f}ms")
        print(f"  Latencia p50:      {lats[len(lats)//2]*1000:.0f}ms")
        print(f"  Latencia p95:      {lats[int(len(lats)*0.95)]*1000:.0f}ms")
        print(f"  Latencia p99:      {lats[int(len(lats)*0.99)]*1000:.0f}ms")

    if resultados["instancias"]:
        print(f"\n  Distribuicao por instancia:")
        for inst, count in sorted(resultados["instancias"].items()):
            barra = "#" * (count * 30 // max(resultados["instancias"].values()))
            print(f"    {inst:12s}: {count:4d} requests  {barra}")

    print(f"{'='*60}")

    return {
        "throughput": total / duracao_total,
        "p50": lats[len(lats)//2] * 1000 if lats else 0,
        "p99": lats[int(len(lats)*0.99)] * 1000 if lats else 0,
    }


async def main():
    num_requests = int(sys.argv[1]) if len(sys.argv) > 1 else 100
    concurrency = int(sys.argv[2]) if len(sys.argv) > 2 else 20
    url = sys.argv[3] if len(sys.argv) > 3 else "http://localhost:8000"

    print("\n" + "=" * 60)
    print("  TESTE DE ESCALABILIDADE HORIZONTAL")
    print("  Mesmo app, mesmo hardware, mais instancias")
    print("=" * 60)

    resultado = await benchmark(url, num_requests, concurrency)

    print(f"\n  RESUMO FINAL:")
    print(f"    Throughput:  {resultado['throughput']:.1f} req/s")
    print(f"    Latencia p50: {resultado['p50']:.0f}ms")
    print(f"    Latencia p99: {resultado['p99']:.0f}ms")


if __name__ == "__main__":
    asyncio.run(main())

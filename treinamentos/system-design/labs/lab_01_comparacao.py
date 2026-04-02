"""
LAB 1C: Comparacao Sincrono vs Assincrono
==========================================
Roda o MESMO teste de carga contra ambas as versoes
e mostra a diferenca brutal de performance.
"""

import asyncio
import aiohttp
import time


async def testar_versao(nome, url, num_pedidos):
    """Testa uma versao e retorna metricas."""
    pizzas = ["Margherita", "Calabresa", "Quatro Queijos"]
    resultados = {"sucesso": 0, "falha": 0, "latencias": []}

    inicio = time.time()

    async with aiohttp.ClientSession() as session:
        tasks = []
        for i in range(num_pedidos):
            pizza = pizzas[i % len(pizzas)]

            async def fazer_pedido(p=pizza):
                t0 = time.time()
                try:
                    async with session.post(
                        f"{url}/pedido/{p}",
                        timeout=aiohttp.ClientTimeout(total=15)
                    ) as resp:
                        lat = time.time() - t0
                        resultados["latencias"].append(lat)
                        if resp.status == 200:
                            resultados["sucesso"] += 1
                        else:
                            resultados["falha"] += 1
                except Exception:
                    resultados["falha"] += 1
                    resultados["latencias"].append(time.time() - t0)

            tasks.append(fazer_pedido())

        await asyncio.gather(*tasks)

    duracao = time.time() - inicio
    lats = sorted(resultados["latencias"])

    print(f"\n{'='*50}")
    print(f"  {nome}")
    print(f"{'='*50}")
    print(f"  Pedidos:      {num_pedidos}")
    print(f"  Sucesso:      {resultados['sucesso']}")
    print(f"  Falha:        {resultados['falha']}")
    print(f"  Duracao:      {duracao:.2f}s")
    print(f"  Throughput:   {num_pedidos/duracao:.1f} req/s")
    if lats:
        print(f"  Latencia p50: {lats[len(lats)//2]*1000:.0f}ms")
        print(f"  Latencia p99: {lats[int(len(lats)*0.99)]*1000:.0f}ms")
    print(f"{'='*50}")


async def main():
    num_pedidos = 100

    print("\n" + "="*50)
    print("  BATALHA: SINCRONO vs ASSINCRONO")
    print("="*50)

    # Teste sincrono (porta 8001)
    await testar_versao(
        "SINCRONO (1 pizzaiolo bloqueante)",
        "http://localhost:8001",
        num_pedidos
    )

    # Teste assincrono (porta 8002)
    await testar_versao(
        "ASSINCRONO (fila + 3 workers)",
        "http://localhost:8002",
        num_pedidos
    )


if __name__ == "__main__":
    asyncio.run(main())

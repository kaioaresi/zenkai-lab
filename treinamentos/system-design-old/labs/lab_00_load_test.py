"""
LOAD TEST: Bombardeando o Monolito
===================================
Vamos simular 100 clientes pedindo pizza ao mesmo tempo.
Observe: latencia sobe, requests falham, sistema engasga.

NOTA: Race condition do codigo original foi corrigida.
Cada task coleta seu resultado de forma independente, e os
resultados sao agregados apos asyncio.gather() completar.
"""

import asyncio
import aiohttp
import time
from dataclasses import dataclass


@dataclass
class Resultado:
    total_requests: int = 0
    sucesso: int = 0
    falha: int = 0
    latencia_total: float = 0.0
    latencia_max: float = 0.0
    latencia_min: float = float('inf')


async def fazer_pedido(session, url, pizza):
    """Faz um pedido e retorna o resultado individual (sem estado compartilhado)."""
    inicio = time.time()
    try:
        async with session.post(
            f"{url}/pedido/{pizza}",
            timeout=aiohttp.ClientTimeout(total=10)
        ) as response:
            duracao = time.time() - inicio
            return {
                "sucesso": response.status == 200,
                "duracao": duracao,
            }
    except Exception as e:
        duracao = time.time() - inicio
        return {
            "sucesso": False,
            "duracao": duracao,
        }


async def load_test(url, num_clientes, pedidos_por_cliente):
    """Executa o teste de carga."""
    pizzas = ["Margherita", "Calabresa", "Quatro Queijos", "Portuguesa"]

    print(f"\n{'='*60}")
    print(f"  LOAD TEST: Pizzaria Monolito")
    print(f"  {num_clientes} clientes x {pedidos_por_cliente} pedidos cada")
    print(f"  Total: {num_clientes * pedidos_por_cliente} pedidos simultaneos")
    print(f"{'='*60}\n")

    inicio = time.time()

    async with aiohttp.ClientSession() as session:
        tasks = []
        task_index = 0
        for _ in range(num_clientes):
            for _ in range(pedidos_por_cliente):
                pizza = pizzas[task_index % len(pizzas)]
                tasks.append(fazer_pedido(session, url, pizza))
                task_index += 1

        # Coleta todos os resultados de uma vez - sem race condition
        resultados_individuais = await asyncio.gather(*tasks)

    duracao_total = time.time() - inicio

    # Agrega resultados DEPOIS que todas as tasks terminaram
    resultado = Resultado()
    for r in resultados_individuais:
        resultado.total_requests += 1
        resultado.latencia_total += r["duracao"]
        resultado.latencia_max = max(resultado.latencia_max, r["duracao"])
        resultado.latencia_min = min(resultado.latencia_min, r["duracao"])
        if r["sucesso"]:
            resultado.sucesso += 1
        else:
            resultado.falha += 1

    # Relatorio
    print(f"\n{'='*60}")
    print(f"  RESULTADO DO LOAD TEST")
    print(f"{'='*60}")
    print(f"  Total de requests:     {resultado.total_requests}")
    print(f"  Sucesso:               {resultado.sucesso}")
    print(f"  Falha:                 {resultado.falha}")
    print(f"  Taxa de erro:          {resultado.falha/resultado.total_requests*100:.1f}%")
    print(f"  Duracao total:         {duracao_total:.2f}s")
    print(f"  Throughput:            {resultado.total_requests/duracao_total:.1f} req/s")
    print(f"  Latencia media:        {resultado.latencia_total/resultado.total_requests*1000:.0f}ms")
    print(f"  Latencia minima:       {resultado.latencia_min*1000:.0f}ms")
    print(f"  Latencia maxima:       {resultado.latencia_max*1000:.0f}ms")
    print(f"{'='*60}")

    if resultado.falha > 0:
        print(f"\n  PROBLEMAS DETECTADOS!")
        print(f"  O monolito nao aguentou a carga.")
        print(f"  Isso e EXATAMENTE o que System Design resolve.")
    else:
        print(f"\n  Monolito aguentou! Tente com mais clientes.")

    return resultado


if __name__ == "__main__":
    import sys
    url = "http://localhost:8000"
    clientes = int(sys.argv[1]) if len(sys.argv) > 1 else 10
    pedidos = int(sys.argv[2]) if len(sys.argv) > 2 else 5

    asyncio.run(load_test(url, clientes, pedidos))

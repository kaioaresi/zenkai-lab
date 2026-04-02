# Fase 0: O Alicerce

> **Pergunta Gatilho:** Por que o Instagram aguentou 1 milhao de usuarios em 2 meses com
> apenas 3 engenheiros, enquanto outros apps com equipes de 50 pessoas caem com 10.000 usuarios?

---

## A Analogia Feynman: A Pizzaria

Imagine que voce abriu uma pizzaria. No comeco, voce faz tudo: atende o telefone, prepara
a massa, coloca no forno, embala e entrega.

```
DIA 1: 5 pedidos/dia
Voce sozinho da conta.

DIA 30: 50 pedidos/dia
Voce esta exausto. Pizzas atrasam. Clientes reclamam.

DIA 90: 500 pedidos/dia
IMPOSSIVEL. Voce precisa de:
  - Um atendente (para receber pedidos)
  - Um pizzaiolo (para preparar)
  - Um entregador (para levar)
  - Um forno maior (mais capacidade)
  - Um sistema de pedidos (para nao perder nenhum)
```

**System Design e a arte de planejar sua pizzaria ANTES dos 500 pedidos chegarem.**

Voce nao contrata 50 pessoas no dia 1. Mas voce PROJETA o espaco para que, quando
a demanda crescer, voce consiga adicionar mais gente e equipamento sem derrubar a cozinha.

Na AWS, os "funcionarios" sao servicos. O "forno" e a capacidade computacional.
E o "sistema de pedidos" e sua arquitetura.

---

## Conceito Core: Os Pilares do System Design

### O que e System Design?

System Design e o processo de definir a **arquitetura, componentes, modulos e dados**
de um sistema para satisfazer requisitos especificos. Nao e sobre codigo — e sobre
**decisoes**.

```
SYSTEM DESIGN NAO E:                    SYSTEM DESIGN E:
- Escolher a linguagem de programacao    - Decidir COMO os componentes se conectam
- Escrever codigo bonito                 - Decidir ONDE os dados ficam
- Usar o framework da moda               - Decidir O QUE acontece quando algo falha
- Otimizar um algoritmo                  - Decidir QUANDO escalar e como
```

### Os 7 Conceitos Fundamentais

Pense neles como os 7 pilares que sustentam qualquer sistema grande:

```
+-------------------------------------------------------------------+
|                    SISTEMA DISTRIBUIDO                              |
|                                                                    |
|  +-------------+  +-------------+  +---------------+              |
|  | COMUNICACAO |  | CONSISTENCIA|  | DISPONIBILIDADE|              |
|  | Como falam  |  | Dados       |  | Sempre no ar   |              |
|  | entre si?   |  | confiaveis? |  | 99.99%?        |              |
|  +-------------+  +-------------+  +---------------+              |
|                                                                    |
|  +-------------+  +-------------+  +---------------+              |
|  | CONFIABILID.|  | ESCALABILID.|  | MANUTENIBILID.|              |
|  | Funciona    |  | Aguenta     |  | Facil de       |              |
|  | sem falhar? |  | crescer?    |  | mudar?         |              |
|  +-------------+  +-------------+  +---------------+              |
|                                                                    |
|  +--------------------+                                            |
|  | TOLERANCIA A FALHAS|                                            |
|  | O que acontece     |                                            |
|  | quando quebra?     |                                            |
|  +--------------------+                                            |
+-------------------------------------------------------------------+
```

### Voltando a Pizzaria

| Conceito | Na Pizzaria | Na AWS |
|---|---|---|
| Comunicacao | Telefone, balcao, app de delivery | APIs, filas, eventos |
| Consistencia | Cardapio atualizado em todos os canais | Dados iguais em todas as replicas |
| Disponibilidade | Aberta 24h, mesmo se um funcionario falta | Sistema no ar mesmo se um servidor cai |
| Confiabilidade | Pedido nunca e perdido | Transacao nunca e perdida |
| Escalabilidade | Contratar mais gente no fim de semana | Auto-scaling em picos de acesso |
| Manutenibilidade | Trocar forno sem fechar a pizzaria | Deploy sem downtime |
| Tolerancia a Falhas | Forno quebrou? Usa o de reserva | Servidor caiu? Redireciona para outro |

---

## Lab 0: Medindo os Limites de Uma Aplicacao Monolitica

**Objetivo:** Criar uma aplicacao simples, fazer load test e observar onde ela quebra.
Voce vai SENTIR os problemas que System Design resolve.

### Opcao Go

Arquivos equivalentes:
- `../labs-golang/lab_00_monolito.go`
- `../labs-golang/lab_00_load_test.go`

```bash
cd treinamentos/system-design/labs-golang
go run lab_00_monolito.go
go run lab_00_load_test.go 10 5
```

### Passo 1: Crie uma API simples

```python
# arquivo: labs/lab_00_monolito.py
"""
LAB 0: O Monolito que Quebra
============================
Vamos criar uma API simples e bombardear ela com requests
para ver onde e como ela falha.

Feynman diria: "Para entender algo, primeiro quebre."
"""

from fastapi import FastAPI
from fastapi.responses import JSONResponse
import time
import random
import sqlite3
import os

app = FastAPI(title="Pizzaria Monolito v1")

# Simula um banco de dados
DB_PATH = "pizzaria.db"

def init_db():
    conn = sqlite3.connect(DB_PATH)
    cursor = conn.cursor()
    cursor.execute("""
        CREATE TABLE IF NOT EXISTS pedidos (
            id INTEGER PRIMARY KEY AUTOINCREMENT,
            pizza TEXT NOT NULL,
            status TEXT DEFAULT 'recebido',
            created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
        )
    """)
    # Insere pizzas no cardapio
    cursor.execute("""
        CREATE TABLE IF NOT EXISTS cardapio (
            id INTEGER PRIMARY KEY AUTOINCREMENT,
            nome TEXT NOT NULL,
            preco REAL NOT NULL,
            tempo_preparo INTEGER NOT NULL
        )
    """)
    cursor.execute("SELECT COUNT(*) FROM cardapio")
    if cursor.fetchone()[0] == 0:
        pizzas = [
            ("Margherita", 35.90, 15),
            ("Calabresa", 39.90, 18),
            ("Quatro Queijos", 42.90, 20),
            ("Portuguesa", 44.90, 22),
            ("Frango com Catupiry", 41.90, 19),
        ]
        cursor.executemany(
            "INSERT INTO cardapio (nome, preco, tempo_preparo) VALUES (?, ?, ?)",
            pizzas
        )
    conn.commit()
    conn.close()

init_db()


@app.get("/cardapio")
def listar_cardapio():
    """Lista todas as pizzas disponiveis."""
    conn = sqlite3.connect(DB_PATH)
    cursor = conn.cursor()
    cursor.execute("SELECT nome, preco, tempo_preparo FROM cardapio")
    pizzas = [
        {"nome": row[0], "preco": row[1], "tempo_preparo_min": row[2]}
        for row in cursor.fetchall()
    ]
    conn.close()
    return {"cardapio": pizzas}


@app.post("/pedido/{pizza}")
def fazer_pedido(pizza: str):
    """
    Faz um pedido de pizza.
    PROBLEMA INTENCIONAL: Esta funcao simula processamento pesado
    (preparar a pizza leva tempo!)
    """
    # Simula o tempo de preparacao (BLOQUEANTE!)
    tempo_preparo = random.uniform(0.5, 2.0)
    time.sleep(tempo_preparo)

    conn = sqlite3.connect(DB_PATH)
    cursor = conn.cursor()
    cursor.execute(
        "INSERT INTO pedidos (pizza, status) VALUES (?, ?)",
        (pizza, "preparando")
    )
    pedido_id = cursor.lastrowid
    conn.commit()
    conn.close()

    return {
        "pedido_id": pedido_id,
        "pizza": pizza,
        "status": "preparando",
        "tempo_estimado": f"{tempo_preparo:.1f}s"
    }


@app.get("/pedidos")
def listar_pedidos():
    """Lista todos os pedidos."""
    conn = sqlite3.connect(DB_PATH)
    cursor = conn.cursor()
    cursor.execute("SELECT id, pizza, status, created_at FROM pedidos")
    pedidos = [
        {"id": row[0], "pizza": row[1], "status": row[2], "criado_em": row[3]}
        for row in cursor.fetchall()
    ]
    conn.close()
    return {"total": len(pedidos), "pedidos": pedidos}


@app.get("/health")
def health_check():
    """Verifica se o sistema esta saudavel."""
    return {"status": "ok", "versao": "monolito-v1"}
```

### Passo 2: Rode a aplicacao

```bash
# Instale as dependencias (ou use: pip install -r requirements.txt)
pip install fastapi uvicorn aiohttp

# Rode o servidor (1 worker = 1 pizzaiolo)
uvicorn labs.lab_00_monolito:app --host 0.0.0.0 --port 8000 --workers 1
```

### Passo 3: Teste de carga — quebre o monolito!

```python
# arquivo: labs/lab_00_load_test.py
"""
LOAD TEST: Bombardeando o Monolito
===================================
Vamos simular 100 clientes pedindo pizza ao mesmo tempo.
Observe: latencia sobe, requests falham, sistema engasga.
"""

import asyncio
import aiohttp
import time
import random


async def fazer_pedido(session, url, pedido_num):
    """Faz um pedido e retorna o resultado individual."""
    pizzas = ["Margherita", "Calabresa", "Quatro Queijos", "Portuguesa"]
    pizza = pizzas[pedido_num % len(pizzas)]

    inicio = time.time()
    try:
        async with session.post(
            f"{url}/pedido/{pizza}",
            timeout=aiohttp.ClientTimeout(total=10)
        ) as response:
            duracao = time.time() - inicio
            return {"sucesso": response.status == 200, "latencia": duracao}

    except Exception:
        duracao = time.time() - inicio
        return {"sucesso": False, "latencia": duracao}


async def load_test(url, num_clientes, pedidos_por_cliente):
    """Executa o teste de carga."""
    total_pedidos = num_clientes * pedidos_por_cliente

    print(f"\n{'='*60}")
    print(f"  LOAD TEST: Pizzaria Monolito")
    print(f"  {num_clientes} clientes x {pedidos_por_cliente} pedidos cada")
    print(f"  Total: {total_pedidos} pedidos simultaneos")
    print(f"{'='*60}\n")

    inicio = time.time()

    async with aiohttp.ClientSession() as session:
        tasks = [
            fazer_pedido(session, url, i)
            for i in range(total_pedidos)
        ]
        resultados = await asyncio.gather(*tasks)

    duracao_total = time.time() - inicio

    # Agrega resultados (sem race condition!)
    latencias = [r["latencia"] for r in resultados]
    sucesso = sum(1 for r in resultados if r["sucesso"])
    falha = len(resultados) - sucesso

    # Relatorio
    print(f"\n{'='*60}")
    print(f"  RESULTADO DO LOAD TEST")
    print(f"{'='*60}")
    print(f"  Total de requests:     {len(resultados)}")
    print(f"  Sucesso:               {sucesso}")
    print(f"  Falha:                 {falha}")
    print(f"  Taxa de erro:          {falha/len(resultados)*100:.1f}%")
    print(f"  Duracao total:         {duracao_total:.2f}s")
    print(f"  Throughput:            {len(resultados)/duracao_total:.1f} req/s")
    print(f"  Latencia media:        {sum(latencias)/len(latencias)*1000:.0f}ms")
    print(f"  Latencia minima:       {min(latencias)*1000:.0f}ms")
    print(f"  Latencia maxima:       {max(latencias)*1000:.0f}ms")
    latencias_sorted = sorted(latencias)
    print(f"  Latencia p50:          {latencias_sorted[len(latencias)//2]*1000:.0f}ms")
    print(f"  Latencia p99:          {latencias_sorted[int(len(latencias)*0.99)]*1000:.0f}ms")
    print(f"{'='*60}")

    if falha > 0:
        print(f"\n  PROBLEMAS DETECTADOS!")
        print(f"  O monolito nao aguentou a carga.")
        print(f"  Isso e EXATAMENTE o que System Design resolve.")
    else:
        print(f"\n  Monolito aguentou! Tente com mais clientes.")


if __name__ == "__main__":
    import sys
    url = "http://localhost:8000"
    clientes = int(sys.argv[1]) if len(sys.argv) > 1 else 10
    pedidos = int(sys.argv[2]) if len(sys.argv) > 2 else 5

    asyncio.run(load_test(url, clientes, pedidos))
```

### Passo 4: Execute e observe

```bash
# Teste 1: 10 clientes (tranquilo)
python labs/lab_00_load_test.py 10 5

# Teste 2: 50 clientes (comeca a sofrer)
python labs/lab_00_load_test.py 50 5

# Teste 3: 200 clientes (vai quebrar!)
python labs/lab_00_load_test.py 200 5
```

### O que observar:

1. **Com 10 clientes:** Tudo funciona, latencia baixa
2. **Com 50 clientes:** Latencia sobe, alguns timeouts
3. **Com 200 clientes:** Falhas em cascata, throughput despenca

**Esse e o EXATO momento em que System Design se torna critico.**

---

## Desafio 0: Diagnostique e Proponha

Agora que voce SENTIU o monolito quebrar, responda:

> **Missao:** Sem escrever codigo, crie um documento (`exercicios/desafio_00_diagnostico.md`)
> que responda:
>
> 1. **Qual foi o gargalo?** (CPU? I/O? Banco de dados? Rede?)
> 2. **O que aconteceria se o servidor caisse?** (Disponibilidade)
> 3. **Como voce distribuiria a carga?** (Desenhe com ASCII art)
> 4. **Que servico AWS resolveria cada problema?**
>
> Use este template:

```markdown
# Diagnostico: Pizzaria Monolito

## 1. Gargalo Identificado
<!-- Descreva o gargalo e como voce o identificou -->

## 2. Analise de Disponibilidade
<!-- O que acontece se o unico servidor cai? -->
<!-- Qual o impacto financeiro de 1h de downtime? -->

## 3. Proposta de Arquitetura
<!-- Desenhe em ASCII art como voce distribuiria -->

## 4. Mapeamento AWS
| Problema | Servico AWS | Por que? |
|---|---|---|
| <!-- ex: servidor unico --> | <!-- ex: ELB + EC2 --> | <!-- porque... --> |

## 5. Reflexao Feynman
<!-- Explique System Design em 1 frase para uma crianca de 12 anos -->
```

---

## Reflexao da Fase 0

Antes de seguir para a Fase 1, responda em **uma frase**:

> "Por que nao basta simplesmente comprar um servidor mais potente?"

Se voce respondeu algo como *"Porque existe um limite fisico para o quanto um unico
servidor pode crescer, e ele ainda e um ponto unico de falha"*, voce entendeu o
principio fundamental de System Design.

---

## Conexao com o Livro

| Topico desta fase | Referencia no livro |
|---|---|
| O que e System Design | Cap. 1 - System Design Trade-offs and Guidelines, p. 1 |
| Os 7 conceitos fundamentais | Cap. 1 - System Design Concepts, p. 2 |
| Por que System Design importa | Foreword, p. vii-viii |

---

**Proximo:** [Fase 1 - A Conversa](../fase-01-a-conversa/README.md) - Como sistemas falam entre si sem se perder

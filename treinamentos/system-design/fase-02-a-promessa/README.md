# Fase 2: A Promessa

> **Pergunta Gatilho:** Se voce transfere R$1.000 da sua conta no app do banco e,
> ao mesmo tempo, sua esposa consulta o saldo em outro celular, ela ve o saldo
> atualizado ou o antigo? E se os dois apps mostrarem valores DIFERENTES do seu
> dinheiro, quem esta certo?

---

## A Analogia Feynman: A Conta Conjunta

Imagine que voce e sua esposa tem uma **conta conjunta** no banco. O saldo e R$5.000.

**Cenario 1: Agencia unica (consistencia forte)**

```
Voce e sua esposa vao na MESMA agencia.
Voce saca R$1.000. O caixa atualiza o saldo para R$4.000.
Sua esposa, no caixa ao lado, consulta: R$4.000.
Ambos veem o MESMO valor. Sem surpresas.
```

**Cenario 2: Agencias diferentes (consistencia eventual)**

```
Voce saca R$1.000 na agencia do Centro.
Sua esposa consulta na agencia do Bairro.
O sistema do Bairro AINDA nao recebeu a atualizacao.
Ela ve: R$5.000 (valor ANTIGO!)
Ela saca R$4.500, achando que tem saldo.

10 minutos depois, os sistemas sincronizam.
Saldo real: R$5.000 - R$1.000 - R$4.500 = -R$500
ESTOUROU O LIMITE. O banco tomou prejuizo.
```

```
CONSISTENCIA FORTE                     CONSISTENCIA EVENTUAL
(Uma agencia)                          (Duas agencias)

+--------+    +--------+              +--------+    +--------+
| Caixa  |    | Caixa  |              | Agencia|    | Agencia|
|   A    |    |   B    |              | Centro |    | Bairro |
+---+----+    +---+----+              +---+----+    +---+----+
    |              |                      |              |
    +------+-------+                      |              |
           |                              |   sync a     |
     +-----+------+                  +----+----+    +----+----+
     | SALDO UNICO|                  |Saldo    |    |Saldo    |
     |  R$4.000   |                  |R$4.000  |    |R$5.000! |
     +------------+                  +---------+    +---------+
                                          |              |
  Todos veem o mesmo                      +------+-------+
  valor, SEMPRE.                                 |
                                          (eventualmente
                                           sincronizam)
```

**Feynman diria:** *"A pergunta nao e SE seus dados vao ficar consistentes,
mas QUANTO TEMPO voce aceita esperar por isso — e o que pode dar errado
nesse intervalo."*

---

## Conceito Core: Consistencia em Sistemas Distribuidos

### Por que consistencia e um problema?

Em um sistema com um unico servidor, consistencia e trivial. So existe UMA
copia dos dados. Mas no momento em que voce replica dados (para performance,
disponibilidade ou tolerancia a falhas), surge A PERGUNTA:

> **Qual copia e a "verdade"?**

```
UM SERVIDOR (facil):             TRES REPLICAS (problema):

+----------+                     +----------+  +----------+  +----------+
| Servidor |                     | Replica  |  | Replica  |  | Replica  |
|          |                     |    A     |  |    B     |  |    C     |
| saldo:   |                     | saldo:   |  | saldo:   |  | saldo:   |
| R$4.000  |                     | R$4.000  |  | R$4.000  |  | R$5.000! |
+----------+                     +----------+  +----------+  +----------+
                                                                  ^
Sem ambiguidade.                  Replica C ainda nao recebeu
                                  a atualizacao. QUAL E O SALDO?
```

### Consistencia em Sistemas Distribuidos

Quando voce distribui dados entre multiplos nos, tres desafios surgem:

#### 1. Replicacao de Dados

Copiar dados entre nos para garantir que todos tenham a mesma informacao.

```
REPLICACAO SINCRONA                REPLICACAO ASSINCRONA

Cliente --> Lider                  Cliente --> Lider
              |                                 |
              +--> Replica A (espera ACK)        +--> Replica A (fire & forget)
              +--> Replica B (espera ACK)        +--> Replica B (fire & forget)
              +--> Replica C (espera ACK)        +--> Replica C (fire & forget)
              |                                 |
              v                                 v
         Responde ao cliente              Responde ao cliente
         DEPOIS de todos                  ANTES de todos
         confirmarem                      confirmarem

Tempo: ~150ms (espera o mais lento)  Tempo: ~5ms (so espera o lider)
Garantia: FORTE                      Garantia: EVENTUAL
```

#### 2. Protocolos de Consenso

Como os nos "concordam" sobre qual e o valor correto?

```
PROTOCOLO DE CONSENSO (simplificado):

1. Cliente envia: "saldo = R$4.000"
2. Lider propoe para todos os nos
3. Maioria (quorum) precisa concordar:

   No A: "Aceito!"    \
   No B: "Aceito!"     } --> 3 de 5 = MAIORIA --> COMMIT!
   No C: "Aceito!"    /
   No D: (sem resposta)
   No E: "Rejeito!"

Algoritmos reais: Paxos, Raft, Zab (ZooKeeper)
AWS usa variantes desses em DynamoDB, Aurora, S3.
```

#### 3. Resolucao de Conflitos

Quando dois nos aceitam escritas diferentes ao mesmo tempo:

```
CONFLITO DE ESCRITA:

Timestamp T1: Cliente A escreve no No 1: saldo = R$4.000
Timestamp T1: Cliente B escreve no No 2: saldo = R$3.500

Ambos acham que estao certos. Quem vence?

ESTRATEGIAS:
+------------------------+------------------------------------------+
| Estrategia             | Como funciona                            |
+------------------------+------------------------------------------+
| Last Writer Wins (LWW) | O timestamp mais recente vence           |
| Merge automatico       | Combina as operacoes (CRDT)              |
| Resolucao do cliente   | Devolve os conflitos para o app resolver |
| Locking pessimista     | Trava o recurso antes de escrever        |
+------------------------+------------------------------------------+

DynamoDB usa LWW por padrao.
S3 usa resolucao por versao (versionamento de objetos).
```

### Consistencia em Armazenamento de Dados

Dentro de um UNICO no, como garantimos que os dados estao corretos?

#### Write-Ahead Logging (WAL)

```
SEM WAL:                          COM WAL:

1. Escreve no disco                1. Escreve no LOG primeiro
2. Sistema cai no meio!            2. Escreve no disco
3. Dado corrompido :(              3. Sistema cai no meio!
                                   4. Ao reiniciar, le o LOG
                                   5. Refaz as operacoes pendentes
                                   6. Dado integro :)

+----------+     +--------+
| Operacao | --> |  WAL   | --> | Disco |
| "saldo = |     | (log)  |     | (dado)|
|  R$4000" |     +--------+     +-------+
+----------+
  Se cair aqui,    Se cair aqui,
  nada acontece.   o WAL tem a prova.

Aurora, RDS, DynamoDB - todos usam WAL internamente.
```

#### Locking (Bloqueio)

```
SEM LOCK:                         COM LOCK:

Thread A: le saldo (R$5.000)      Thread A: TRAVA saldo
Thread B: le saldo (R$5.000)      Thread A: le (R$5.000)
Thread A: saldo = 5000 - 1000     Thread A: saldo = 5000 - 1000
Thread B: saldo = 5000 - 500      Thread A: escreve (R$4.000)
Thread A: escreve (R$4.000)       Thread A: DESTRAVA
Thread B: escreve (R$4.500)       Thread B: TRAVA saldo
                                  Thread B: le (R$4.000)  <-- valor correto!
Resultado: R$4.500 (ERRADO!)      Thread B: saldo = 4000 - 500
Perdemos R$500!                   Thread B: escreve (R$3.500)
                                  Thread B: DESTRAVA
                                  Resultado: R$3.500 (CORRETO!)
```

#### Versionamento de Dados

```
VERSIONAMENTO (Optimistic Locking):

1. Le o dado com versao:    {saldo: R$5.000, versao: 7}
2. Modifica localmente:     {saldo: R$4.000, versao: 7}
3. Tenta escrever:          "Atualize SE versao == 7"
4. Banco verifica:
   - Se versao ainda e 7 --> SUCESSO (atualiza para versao 8)
   - Se versao ja e 8    --> FALHA (alguem escreveu antes!)
5. Em caso de falha:        Releia e tente de novo.

DynamoDB suporta isso nativamente com "ConditionExpression".
```

### O Espectro da Consistencia

Consistencia NAO e binaria. Existe um ESPECTRO:

```
FORTE <-----------------------------------------------------> FRACA

+----------------+----------------+----------------+----------------+----------------+
| STRONG         | MONOTONIC      | MONOTONIC      | CAUSAL         | EVENTUAL       |
| CONSISTENCY    | READ           | WRITE          | CONSISTENCY    | CONSISTENCY    |
+----------------+----------------+----------------+----------------+----------------+
| Todos veem o   | Uma vez que    | Escritas de um | Se A causou B, | Todos vao ver  |
| mesmo valor    | voce leu v2,   | cliente sao    | todos veem A   | o mesmo valor  |
| ao mesmo tempo | nunca mais     | aplicadas na   | antes de B.    | EVENTUALMENTE. |
|                | ve v1.         | ordem correta. | Mas eventos    | Sem garantia   |
|                |                |                | independentes  | de quando.     |
|                |                |                | podem variar.  |                |
+----------------+----------------+----------------+----------------+----------------+
| Ex: Saldo      | Ex: Feed de    | Ex: Posts de   | Ex: Comentario | Ex: DNS,       |
| bancario       | noticias       | um blog        | e resposta     | cache CDN,     |
|                | (nao "desver") | (ordem importa)| (causa-efeito) | likes em post  |
+----------------+----------------+----------------+----------------+----------------+
| Custo: ALTO    |                                                  | Custo: BAIXO   |
| Latencia: ALTA |                                                  | Latencia: BAIXA|
| Dispon.: MENOR |                                                  | Dispon.: MAIOR |
+----------------+----------------+----------------+----------------+----------------+

                    <-- mais garantias    menos garantias -->
                    <-- mais lento        mais rapido -->
                    <-- menos disponivel  mais disponivel -->
```

### Strong vs Eventual: Na Pratica

| Aspecto | Strong Consistency | Eventual Consistency |
|---|---|---|
| **Quando usar** | Transacoes financeiras, estoque | Likes, views, cache |
| **Latencia** | Alta (espera todas as replicas) | Baixa (responde imediato) |
| **Disponibilidade** | Menor (precisa de quorum) | Maior (qualquer replica serve) |
| **Custo AWS** | Mais caro (mais I/O, mais CPU) | Mais barato |
| **Exemplo AWS** | DynamoDB consistent read, RDS, S3 (desde 2020) | DynamoDB eventually consistent, ElastiCache replicas |
| **Analogia** | Agencia unica do banco | WhatsApp "dois tiques azuis" |

**Exemplos praticos:**

```
PRECISA DE STRONG CONSISTENCY:
- Saldo bancario (nao pode mostrar valor errado)
- Estoque de produto (nao pode vender o que nao tem)
- Reserva de assento (dois clientes no mesmo lugar)
- Transacao de pagamento (cobrar duas vezes = processo!)

EVENTUAL CONSISTENCY E SUFICIENTE:
- Contador de likes (1.000 vs 1.001 ninguem percebe)
- Timeline de rede social (post aparece 2s depois, ok)
- Metricas de dashboard (dados de 5 min atras servem)
- Catalogo de produtos (preco atualiza em segundos)
- Historico de logs (ordem aproximada basta)
```

### Mapeamento AWS

| Servico AWS | Consistencia Padrao | Opcao Forte? | Custo da Opcao Forte |
|---|---|---|---|
| DynamoDB | Eventual | Sim (ConsistentRead=True) | 2x o custo de leitura |
| S3 | Strong (desde 2020!) | Ja e o padrao | Sem custo extra |
| ElastiCache (Redis) | Eventual (replicas) | Nao nativamente | N/A |
| Aurora | Strong (writer) | Eventual (read replicas) | Replica lag |
| RDS | Strong (single node) | Depende da config | Multi-AZ = mais caro |

---

## Lab 2: Consistencia Forte vs Eventual na Pratica

**Objetivo:** Construir um key-value store distribuido em DUAS versoes
e comparar o comportamento sob carga. Voce vai VER a diferenca entre
consistencia forte e eventual.

### Opcao Go

Arquivos equivalentes:
- `../labs-golang/lab_02_strong_consistency.go`
- `../labs-golang/lab_02_eventual_consistency.go`
- `../labs-golang/lab_02_comparacao.go`

```bash
cd treinamentos/system-design/labs-golang
go run lab_02_strong_consistency.go
go run lab_02_eventual_consistency.go
go run lab_02_comparacao.go
```

### Versao A: Key-Value Store com Consistencia Forte

```python
# arquivo: labs/lab_02_strong_consistency.py
"""
LAB 2A: Key-Value Store com Consistencia Forte
================================================
Cada escrita SO retorna depois que TODAS as replicas confirmaram.
O cliente espera mais, mas tem GARANTIA de que o dado esta em todos os nos.

Feynman diria: "E como depositar dinheiro e esperar o recibo de TODOS os caixas."
"""

from fastapi import FastAPI, HTTPException
import time
import threading
import random
import uuid

app = FastAPI(title="KV Store - Strong Consistency")

# Simula 3 replicas (em prod, seriam servidores separados)
replicas = {
    "replica_a": {},
    "replica_b": {},
    "replica_c": {},
}

# Lock para coordenar escritas
write_lock = threading.Lock()

# Metricas
metricas = {
    "total_writes": 0,
    "total_reads": 0,
    "write_latencies": [],
    "read_latencies": [],
    "write_errors": 0,
    "inconsistencies": 0,
}


def replicar_sincrono(key: str, value: str, version: int) -> bool:
    """
    Replica o dado para TODAS as replicas de forma SINCRONA.
    So retorna True quando TODAS confirmaram.
    """
    resultados = []
    for nome, store in replicas.items():
        # Simula latencia de rede entre replicas (10-50ms)
        latencia = random.uniform(0.01, 0.05)
        time.sleep(latencia)

        # Simula falha de replica (5% de chance)
        if random.random() < 0.05:
            print(f"  [FALHA] {nome} nao respondeu!")
            resultados.append(False)
        else:
            store[key] = {"value": value, "version": version, "timestamp": time.time()}
            resultados.append(True)
            print(f"  [OK] {nome} confirmou: {key}={value} (v{version})")

    # Quorum: precisa de pelo menos 2 de 3 (maioria)
    confirmacoes = sum(resultados)
    return confirmacoes >= 2


@app.post("/set/{key}/{value}")
def set_value_strong(key: str, value: str):
    """
    Escrita com consistencia forte.
    Bloqueia ate que a maioria das replicas confirme.
    """
    inicio = time.time()

    with write_lock:  # Apenas uma escrita por vez (serializacao)
        version = int(time.time() * 1000)
        print(f"\n[WRITE-STRONG] {key}={value} (v{version})")

        sucesso = replicar_sincrono(key, value, version)

        latencia = time.time() - inicio
        metricas["total_writes"] += 1
        metricas["write_latencies"].append(latencia)

        if not sucesso:
            metricas["write_errors"] += 1
            raise HTTPException(status_code=503, detail="Falha no quorum")

    return {
        "modo": "strong_consistency",
        "key": key,
        "value": value,
        "version": version,
        "latencia_ms": f"{latencia*1000:.1f}",
        "replicas_confirmadas": "quorum atingido",
    }


@app.get("/get/{key}")
def get_value_strong(key: str):
    """
    Leitura com consistencia forte.
    Le de TODAS as replicas e retorna o valor com a versao mais recente.
    Verifica se ha inconsistencia.
    """
    inicio = time.time()

    valores = {}
    for nome, store in replicas.items():
        if key in store:
            dados = store[key]
            valores[nome] = dados

    latencia = time.time() - inicio
    metricas["total_reads"] += 1
    metricas["read_latencies"].append(latencia)

    if not valores:
        raise HTTPException(status_code=404, detail=f"Chave '{key}' nao encontrada")

    # Verifica consistencia entre replicas
    versoes = {nome: dados["version"] for nome, dados in valores.items()}
    versoes_unicas = set(versoes.values())

    if len(versoes_unicas) > 1:
        metricas["inconsistencies"] += 1
        print(f"  [WARN] Inconsistencia detectada para '{key}': {versoes}")

    # Retorna o valor com a versao MAIS RECENTE (quorum read)
    mais_recente = max(valores.items(), key=lambda x: x[1]["version"])

    return {
        "modo": "strong_consistency",
        "key": key,
        "value": mais_recente[1]["value"],
        "version": mais_recente[1]["version"],
        "replicas_consultadas": len(valores),
        "consistente": len(versoes_unicas) <= 1,
        "latencia_ms": f"{latencia*1000:.1f}",
    }


@app.get("/metricas")
def ver_metricas():
    """Retorna metricas do sistema."""
    write_lats = metricas["write_latencies"]
    read_lats = metricas["read_latencies"]
    return {
        "modo": "strong_consistency",
        "total_writes": metricas["total_writes"],
        "total_reads": metricas["total_reads"],
        "write_errors": metricas["write_errors"],
        "inconsistencies": metricas["inconsistencies"],
        "avg_write_latency_ms": f"{(sum(write_lats)/len(write_lats)*1000):.1f}" if write_lats else "N/A",
        "avg_read_latency_ms": f"{(sum(read_lats)/len(read_lats)*1000):.1f}" if read_lats else "N/A",
        "p99_write_latency_ms": f"{sorted(write_lats)[int(len(write_lats)*0.99)]*1000:.1f}" if len(write_lats) > 1 else "N/A",
    }
```

### Versao B: Key-Value Store com Consistencia Eventual

```python
# arquivo: labs/lab_02_eventual_consistency.py
"""
LAB 2B: Key-Value Store com Consistencia Eventual
===================================================
Escrita retorna IMEDIATAMENTE apos gravar no lider.
Replicacao acontece em background (assincrona).

Feynman diria: "E como postar no Instagram - voce ve na hora,
seus amigos veem quando o feed atualizar."
"""

from fastapi import FastAPI, HTTPException
import time
import threading
import random
import uuid
from collections import deque

app = FastAPI(title="KV Store - Eventual Consistency")

# Simula 3 replicas
replicas = {
    "replica_a": {},  # LIDER - recebe as escritas
    "replica_b": {},
    "replica_c": {},
}

# Fila de replicacao (simula o log de replicacao)
fila_replicacao = deque()

# Metricas
metricas = {
    "total_writes": 0,
    "total_reads": 0,
    "write_latencies": [],
    "read_latencies": [],
    "replication_lag_ms": [],
    "stale_reads": 0,
}


def worker_replicacao():
    """
    Worker que replica dados do lider para as outras replicas.
    Roda em background - NAO bloqueia as escritas.
    Em producao, seria DynamoDB Streams ou CDC.
    """
    while True:
        if fila_replicacao:
            operacao = fila_replicacao.popleft()
            key = operacao["key"]
            value = operacao["value"]
            version = operacao["version"]
            timestamp_escrita = operacao["timestamp"]

            for nome in ["replica_b", "replica_c"]:
                # Simula latencia de rede (50-200ms - mais lenta que sincrona!)
                latencia = random.uniform(0.05, 0.2)
                time.sleep(latencia)

                replicas[nome][key] = {
                    "value": value,
                    "version": version,
                    "timestamp": time.time()
                }

                lag = (time.time() - timestamp_escrita) * 1000
                metricas["replication_lag_ms"].append(lag)
                print(f"  [REPL] {nome} atualizado: {key}={value} (lag: {lag:.0f}ms)")
        else:
            time.sleep(0.01)


# Inicia worker de replicacao
t = threading.Thread(target=worker_replicacao, daemon=True)
t.start()
print("[INIT] Worker de replicacao iniciado!")


@app.post("/set/{key}/{value}")
def set_value_eventual(key: str, value: str):
    """
    Escrita com consistencia eventual.
    Grava APENAS no lider e retorna IMEDIATAMENTE.
    Replicacao acontece em background.
    """
    inicio = time.time()

    version = int(time.time() * 1000)

    # Grava APENAS no lider (replica_a)
    replicas["replica_a"][key] = {
        "value": value,
        "version": version,
        "timestamp": time.time()
    }

    # Coloca na fila de replicacao (assincrono!)
    fila_replicacao.append({
        "key": key,
        "value": value,
        "version": version,
        "timestamp": time.time()
    })

    latencia = time.time() - inicio
    metricas["total_writes"] += 1
    metricas["write_latencies"].append(latencia)

    print(f"\n[WRITE-EVENTUAL] {key}={value} (v{version}) - {latencia*1000:.1f}ms")

    return {
        "modo": "eventual_consistency",
        "key": key,
        "value": value,
        "version": version,
        "latencia_ms": f"{latencia*1000:.1f}",
        "aviso": "Replicacao em andamento (assincrona)",
    }


@app.get("/get/{key}")
def get_value_eventual(key: str):
    """
    Leitura com consistencia eventual.
    Le de uma replica ALEATORIA (simula load balancing).
    Pode retornar dado DESATUALIZADO!
    """
    inicio = time.time()

    # Escolhe uma replica aleatoria (round-robin em prod)
    nome_replica = random.choice(list(replicas.keys()))
    store = replicas[nome_replica]

    latencia = time.time() - inicio
    metricas["total_reads"] += 1
    metricas["read_latencies"].append(latencia)

    if key not in store:
        # Tenta no lider como fallback
        if key in replicas["replica_a"]:
            metricas["stale_reads"] += 1
            return {
                "modo": "eventual_consistency",
                "key": key,
                "value": replicas["replica_a"][key]["value"],
                "fonte": "replica_a (fallback - outras replicas ainda nao tem)",
                "stale": True,
                "latencia_ms": f"{latencia*1000:.1f}",
            }
        raise HTTPException(status_code=404, detail=f"Chave '{key}' nao encontrada")

    # Verifica se o valor esta atualizado comparando com o lider
    valor_lider = replicas["replica_a"].get(key, {}).get("version", 0)
    valor_replica = store[key]["version"]
    is_stale = valor_replica < valor_lider

    if is_stale:
        metricas["stale_reads"] += 1

    return {
        "modo": "eventual_consistency",
        "key": key,
        "value": store[key]["value"],
        "version": store[key]["version"],
        "fonte": nome_replica,
        "stale": is_stale,
        "latencia_ms": f"{latencia*1000:.1f}",
    }


@app.get("/metricas")
def ver_metricas():
    """Retorna metricas do sistema."""
    write_lats = metricas["write_latencies"]
    read_lats = metricas["read_latencies"]
    rep_lags = metricas["replication_lag_ms"]
    return {
        "modo": "eventual_consistency",
        "total_writes": metricas["total_writes"],
        "total_reads": metricas["total_reads"],
        "stale_reads": metricas["stale_reads"],
        "stale_read_pct": f"{metricas['stale_reads']/max(metricas['total_reads'],1)*100:.1f}%",
        "avg_write_latency_ms": f"{(sum(write_lats)/len(write_lats)*1000):.1f}" if write_lats else "N/A",
        "avg_read_latency_ms": f"{(sum(read_lats)/len(read_lats)*1000):.1f}" if read_lats else "N/A",
        "avg_replication_lag_ms": f"{sum(rep_lags)/len(rep_lags):.0f}" if rep_lags else "N/A",
        "max_replication_lag_ms": f"{max(rep_lags):.0f}" if rep_lags else "N/A",
    }
```

### Passo 3: Compare com load test

```python
# arquivo: labs/lab_02_comparacao.py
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
```

### Como rodar:

```bash
# Instale dependencias
pip install fastapi uvicorn aiohttp

# Terminal 1: KV Store com Strong Consistency
uvicorn labs.lab_02_strong_consistency:app --port 8001 --workers 1

# Terminal 2: KV Store com Eventual Consistency
uvicorn labs.lab_02_eventual_consistency:app --port 8002 --workers 1

# Terminal 3: Comparacao
python labs/lab_02_comparacao.py
```

### Resultado esperado:

```
STRONG:   ~15 writes/s,  p99 ~150ms,   0% stale reads
EVENTUAL: ~500 writes/s, p99 ~5ms,     10-30% stale reads

+----------------------------------------------------------------+
|                    TRADE-OFF VISUAL                              |
|                                                                  |
|  STRONG:    [====LATENCIA====]  [THROUGHPUT]   [STALE: 0%  ]    |
|  EVENTUAL:  [LAT]               [=====THROUGHPUT=====]  [ST:20%]|
|                                                                  |
|  Voce ganha velocidade, mas perde garantia de leitura fresca.   |
+----------------------------------------------------------------+
```

---

## Desafio 2: Implemente com DynamoDB Real

> **Missao:** Refatore o key-value store para usar DynamoDB de verdade,
> testando os dois modos de consistencia nativos.
> Use LocalStack para nao gastar dinheiro.

```python
# arquivo: exercicios/desafio_02_dynamodb.py
"""
DESAFIO 2: Key-Value Store com DynamoDB - Strong vs Eventual
==============================================================
Instrucoes:
1. Suba o LocalStack: docker run -p 4566:4566 localstack/localstack
2. Crie uma tabela DynamoDB
3. Implemente SET e GET usando:
   - GET com ConsistentRead=False (eventual - padrao)
   - GET com ConsistentRead=True (strong)
4. Faca load test e compare latencia e custo
5. BONUS: Implemente versionamento com ConditionExpression

Comandos uteis:
  aws --endpoint-url=http://localhost:4566 dynamodb create-table \
    --table-name kv-store \
    --attribute-definitions AttributeName=key,AttributeType=S \
    --key-schema AttributeName=key,KeyType=HASH \
    --billing-mode PAY_PER_REQUEST

  aws --endpoint-url=http://localhost:4566 dynamodb list-tables
"""

import boto3

# TODO: Configure o cliente DynamoDB apontando para LocalStack
# dynamodb = boto3.resource('dynamodb', endpoint_url='http://localhost:4566', ...)
# table = dynamodb.Table('kv-store')

# TODO: Implemente a funcao SET (put_item)
# def set_value(key: str, value: str):
#     table.put_item(Item={'key': key, 'value': value, 'version': int(time.time()*1000)})

# TODO: Implemente GET com consistencia eventual
# def get_eventual(key: str):
#     response = table.get_item(Key={'key': key}, ConsistentRead=False)
#     return response.get('Item')

# TODO: Implemente GET com consistencia forte
# def get_strong(key: str):
#     response = table.get_item(Key={'key': key}, ConsistentRead=True)
#     return response.get('Item')

# TODO: BONUS - Implemente escrita com optimistic locking
# def set_value_versioned(key: str, value: str, expected_version: int):
#     try:
#         table.put_item(
#             Item={'key': key, 'value': value, 'version': expected_version + 1},
#             ConditionExpression='attribute_not_exists(version) OR version = :v',
#             ExpressionAttributeValues={':v': expected_version}
#         )
#     except ClientError as e:
#         if e.response['Error']['Code'] == 'ConditionalCheckFailedException':
#             print("CONFLITO! Alguem escreveu antes de voce. Tente de novo.")

# TODO: Faca load test comparando get_eventual vs get_strong
```

---

## Reflexao da Fase 2

Antes de seguir, responda em **uma frase**:

> "Quando eu deveria pagar o preco da consistencia forte e quando a consistencia eventual e suficiente?"

Se voce respondeu algo como *"Consistencia forte quando o custo de um dado errado
e maior que o custo da latencia (transacoes financeiras), e eventual quando o
sistema tolera dados levemente desatualizados (likes, metricas)"*, voce internalizou
o conceito.

---

## Conexao com o Livro

| Topico desta fase | Referencia no livro |
|---|---|
| Consistencia em sistemas distribuidos | Cap. 1 - Consistency, p. 4-5 |
| Strong vs Eventual consistency | Cap. 1 - Strong vs Eventual, p. 5-6 |
| Trade-offs de consistencia | Cap. 1 - System Design Trade-offs, p. 7-8 |
| Replicacao de dados | Cap. 1 - Data Replication, p. 6-7 |

---

**Proximo:** [Fase 3 - O Escudo](../fase-03-o-escudo/README.md) - O que acontece quando seu servidor mais importante morre as 3h da manha?

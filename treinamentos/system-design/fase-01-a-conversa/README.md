# Fase 1: A Conversa

> **Pergunta Gatilho:** Quando voce pede comida no iFood, o app fica travado esperando
> o restaurante confirmar? Ou voce pode continuar navegando? Por que isso importa quando
> seu sistema tem 1 milhao de usuarios?

---

## A Analogia Feynman: Telefone vs WhatsApp

**Comunicacao sincrona** e como uma ligacao telefonica:
- Voce liga, a pessoa atende, voces conversam em tempo real
- Se a pessoa nao atende, voce fica ESPERANDO
- Voce NAO pode fazer outra coisa enquanto espera

**Comunicacao assincrona** e como uma mensagem no WhatsApp:
- Voce manda a mensagem e continua sua vida
- A pessoa responde quando puder
- Voce pode mandar 10 mensagens para 10 pessoas ao mesmo tempo

```
SINCRONO (Telefone)                ASSINCRONO (WhatsApp)
+--------+     +--------+         +--------+     +--------+
|Cliente |---->|Servidor|         |Cliente |---->|  Fila  |---->|Servidor|
|        |     |        |         |        |     |        |     |        |
|ESPERANDO|<---|Resposta|         |CONTINUA|     |Guarda  |     |Processa|
|.........|     |        |         |VIVENDO |     |a msg   |     |depois  |
+--------+     +--------+         +--------+     +--------+     +--------+

Tempo total: 5 segundos            Tempo para o cliente: 0.1 segundo
(cliente travado 5s)               (servidor processa depois)
```

**Feynman diria:** *"Se voce pode mandar um WhatsApp ao inves de ligar, por que
faria seu sistema 'ligar' para cada request?"*

---

## Conceito Core: Comunicacao em Sistemas Distribuidos

### Comunicacao Sincrona

O emissor **bloqueia e espera** a resposta. A aplicacao NAO continua ate receber o retorno.

**Quando usar:**
- Login de usuario (precisa saber se deu certo AGORA)
- Consulta de saldo (o cliente quer a resposta imediata)
- Validacao de dados em formulario

**Problemas:**
- Se o receptor demorar, o emissor fica travado
- Se o receptor cair, o emissor recebe erro
- Nao escala bem sob carga pesada

### Comunicacao Assincrona

O emissor **manda a mensagem e segue em frente**. Um callback e executado quando a resposta chega.

**Quando usar:**
- Envio de email de confirmacao (nao precisa ser instantaneo)
- Processamento de pagamento (pode demorar uns segundos)
- Geracao de relatorios (pode levar minutos)
- Upload de imagens (processamento em background)

**Vantagens:**
- O emissor nunca fica travado
- Se o receptor cair, a mensagem fica na fila
- Escala naturalmente (basta adicionar mais consumidores)

### A Regra de Ouro

```
PRECISA DE RESPOSTA IMEDIATA?
     |
     +-- SIM --> Sincrono (HTTP request-response, gRPC)
     |
     +-- NAO --> Assincrono (Filas: SQS, SNS, EventBridge)
     |
     +-- DEPENDE --> Hibrido (aceita o pedido sync, processa async)
```

### Mapeamento AWS

| Padrao | Servico AWS | Analogia |
|---|---|---|
| Sincrono | API Gateway + Lambda | Telefone direto |
| Assincrono (fila) | SQS (Simple Queue Service) | Caixa de correio |
| Assincrono (evento) | SNS (Simple Notification Service) | Grupo de WhatsApp |
| Assincrono (evento) | EventBridge | Correios inteligentes |
| Stream | Kinesis | Esteira de fabrica |

---

## Conceito Core: Semantica de Entrega e Correção

Em sistema distribuido real, nao basta dizer "vai para uma fila". Voce precisa saber o que acontece
quando a mensagem duplica, atrasa, reordena, falha ou volta do dead letter.

### 1. Delivery Semantics

| Semantica | Garantia | Risco principal | Uso tipico |
|---|---|---|---|
| At-most-once | No maximo uma entrega | Pode perder mensagem | Telemetria descartavel |
| At-least-once | Pelo menos uma entrega | Pode duplicar | Processamento resiliente |
| Effectively-once | Efeito final sem duplicacao visivel | Exige idempotencia e dedup | Pedido, pagamento, workflow |

Regra pratica:
- perda aceitavel -> at-most-once
- perda inaceitavel, duplicacao toleravel -> at-least-once
- duplicacao inaceitavel -> effectively-once via aplicacao

### 2. Idempotencia

Idempotencia e a capacidade de repetir uma operacao sem mudar o resultado final.

```
POST /checkout
  1a tentativa -> cria pedido 123
  retry        -> retorna o mesmo pedido 123
```

Use quando:
- checkout
- criacao de pedido
- confirmacao de pagamento
- webhooks de terceiros

Tecnicas:
- `idempotency_key`
- `message_id` unico
- `unique constraint`
- optimistic locking

### 3. Deduplicacao

Mensagens duplicam. O consumidor deve ser preparado para isso.

```
Mensagem original: order-123
Duplicata:         order-123
Resultado:         processa uma vez e ignora o resto
```

Padroes:
- registrar mensagens processadas
- dedup por janela de tempo
- chave composta por `tenant_id + event_id`

### 4. Ordering

Ordem importa quando a sequencia altera o estado final.

Exemplos:
- `pedido_criado` antes de `pedido_pago`
- `estoque_reservado` antes de `estoque_liberado`
- `comentario_criado` antes de `comentario_editado`

Ordem geralmente nao importa para:
- analytics
- contadores
- notificacao por email

Trade-off:
- mais ordem = menos paralelismo
- mais ordem = maior chance de hot partition

### 5. Retries, Backoff e Jitter

Retry sem estrategia transforma falha temporaria em tempestade.

```
falha -> retry imediato -> mais carga -> mais falha -> colapso
```

Padrao correto:
- timeout curto
- exponential backoff
- jitter
- limite de tentativas

Exemplo:

```
1s -> 2s -> 4s -> 8s -> 16s
```

O jitter evita que milhares de clientes re-tentem no mesmo instante.

### 6. Dead Letter Queue

DLQ e a quarentena de mensagens que falham repetidamente.

Use quando:
- o payload e valido, mas o processamento quebra
- o erro e persistente
- voce quer investigar depois

DLQ nao e lixao de producao. Se encher, ha uma falha estrutural.

### 7. Poison Messages

Poison message e a mensagem que quebra qualquer consumidor.

Sintomas:
- falha sempre no mesmo payload
- retry infinito
- fila presa

Tratamento:
- validar payload cedo
- mover para DLQ apos N tentativas
- registrar causa raiz
- criar ferramenta de reprocessamento

### 8. Backpressure

Se o produtor gera mais do que o consumidor suporta, o sistema precisa desacelerar.

```
Produtor -> Fila -> Consumidor
    |                  |
    +-- produz rapido --+-- processa lento
```

Sem backpressure:
- fila cresce
- latencia explode
- memoria some

Com backpressure:
- produtor reduz ritmo
- consumidor limita concorrencia
- escalonamento fica previsivel

### 9. Consumer Groups, Partitions e Rebalancing

Em um sistema tipo Kafka, a unidade importante e a particao.

```
Topic pedidos
  partition 0 -> consumer A
  partition 1 -> consumer B
  partition 2 -> consumer C
```

Regras:
- uma particao por consumer ativo dentro do grupo
- mais particoes = mais paralelismo
- menos particoes = mais simplicidade de ordering

Rebalancing acontece quando:
- um consumer entra
- um consumer sai
- a distribuicao precisa mudar

Trade-off:
- rebalance melhora uso de capacidade
- rebalance pode criar pausa e duplicacao temporaria

### 10. Fila vs Pub/Sub vs Stream

| Padrao | Melhor para | Vantagem | Limite |
|---|---|---|---|
| Fila | Trabalho unico por mensagem | Desacopla produtor e consumidor | Nao e ideal para fan-out amplo |
| Pub/Sub | Broadcast para varios consumidores | Simples para notificacao | Menos controle de replay |
| Stream | Eventos duraveis com replay | Ordem, retencao e reprocessamento | Mais complexo de operar |

Regra pratica:
- um trabalho por evento -> fila
- varios consumidores para o mesmo evento -> pub/sub
- replay, auditoria e consumer groups -> stream

---

## Tabela de Trade-offs Reais

| Decisao | Ganho | Perda |
|---|---|---|
| At-least-once | Nao perde mensagem com facilidade | Duplicacao precisa ser tratada |
| Idempotencia | Retry seguro | Mais estado e mais logica |
| DLQ | Isola falhas persistentes | Exige operacao e reprocessamento |
| Ordering por particao | Sequencia previsivel | Menos paralelismo |
| Backoff com jitter | Menos tempestade de retries | Recuperacao pode ficar mais lenta |
| Stream | Replay e auditoria | Mais complexidade operacional |

## Lab 1: Sincrono vs Assincrono na Pratica

**Objetivo:** Construir o MESMO sistema de duas formas e medir a diferenca.

### Opcao Go

Arquivos equivalentes:
- `../labs-golang/lab_01_sincrono.go`
- `../labs-golang/lab_01_assincrono.go`
- `../labs-golang/lab_01_comparacao.go`

```bash
cd treinamentos/system-design/labs-golang
go run lab_01_sincrono.go
go run lab_01_assincrono.go
go run lab_01_comparacao.go
```

### Versao 1: Pizzaria Sincrona (o gargalo)

```python
# arquivo: labs/lab_01_sincrono.py
"""
LAB 1A: Pizzaria Sincrona
==========================
Cada pedido BLOQUEIA o servidor enquanto a pizza e preparada.
Simula o pior cenario: um pizzaiolo para todos os clientes.
"""

from fastapi import FastAPI
import time
import random

app = FastAPI(title="Pizzaria Sincrona")

# Simula "preparar pizza" (operacao lenta)
def preparar_pizza(pizza: str) -> dict:
    """Simula o tempo de preparo - BLOQUEIA o thread!"""
    tempo = random.uniform(1.0, 3.0)
    time.sleep(tempo)  # BLOQUEANTE!
    return {
        "pizza": pizza,
        "tempo_preparo": f"{tempo:.1f}s",
        "status": "pronta"
    }


@app.post("/pedido/{pizza}")
def fazer_pedido_sync(pizza: str):
    """
    Fluxo sincrono:
    1. Recebe pedido
    2. ESPERA a pizza ficar pronta (bloqueia!)
    3. Retorna para o cliente

    Problema: cliente fica travado esperando
    """
    print(f"[SYNC] Pedido recebido: {pizza}")
    resultado = preparar_pizza(pizza)  # BLOQUEIA AQUI
    print(f"[SYNC] Pizza pronta: {pizza}")
    return {"modo": "sincrono", **resultado}
```

### Versao 2: Pizzaria Assincrona (a solucao)

```python
# arquivo: labs/lab_01_assincrono.py
"""
LAB 1B: Pizzaria Assincrona
=============================
Pedido vai para uma FILA. Cliente recebe confirmacao instantanea.
Pizzas sao preparadas em background por workers independentes.
"""

from fastapi import FastAPI
import asyncio
import random
import uuid
from collections import deque
from threading import Thread
import time

app = FastAPI(title="Pizzaria Assincrona")

# Simula uma fila de mensagens (em prod, seria SQS)
fila_pedidos = deque()
pedidos_status = {}


def worker_pizzaiolo():
    """
    Worker que consome a fila de pedidos.
    Em producao, seria uma Lambda ou ECS task consumindo SQS.
    """
    while True:
        if fila_pedidos:
            pedido = fila_pedidos.popleft()
            pedido_id = pedido["id"]
            pizza = pedido["pizza"]

            print(f"[WORKER] Preparando: {pizza} (ID: {pedido_id})")
            pedidos_status[pedido_id] = "preparando"

            # Simula preparo (mas NAO bloqueia o servidor web!)
            tempo = random.uniform(1.0, 3.0)
            time.sleep(tempo)

            pedidos_status[pedido_id] = "pronta"
            print(f"[WORKER] Pronta: {pizza} (ID: {pedido_id}) em {tempo:.1f}s")
        else:
            time.sleep(0.1)  # Polling da fila


# Inicia 3 workers (3 pizzaiolos!)
for i in range(3):
    t = Thread(target=worker_pizzaiolo, daemon=True)
    t.start()
    print(f"[INIT] Pizzaiolo {i+1} pronto!")


@app.post("/pedido/{pizza}")
async def fazer_pedido_async(pizza: str):
    """
    Fluxo assincrono:
    1. Recebe pedido
    2. Coloca na FILA (instantaneo!)
    3. Retorna ID para o cliente acompanhar

    Cliente NAO espera a pizza ficar pronta.
    """
    pedido_id = str(uuid.uuid4())[:8]

    # Coloca na fila (em prod: sqs.send_message())
    fila_pedidos.append({"id": pedido_id, "pizza": pizza})
    pedidos_status[pedido_id] = "na_fila"

    print(f"[ASYNC] Pedido {pedido_id} na fila: {pizza}")

    return {
        "modo": "assincrono",
        "pedido_id": pedido_id,
        "pizza": pizza,
        "status": "na_fila",
        "mensagem": "Acompanhe em /status/{pedido_id}"
    }


@app.get("/status/{pedido_id}")
async def consultar_status(pedido_id: str):
    """Cliente consulta o status quando quiser (polling)."""
    status = pedidos_status.get(pedido_id, "nao_encontrado")
    return {"pedido_id": pedido_id, "status": status}


@app.get("/fila")
async def ver_fila():
    """Mostra o tamanho da fila."""
    return {
        "pedidos_na_fila": len(fila_pedidos),
        "total_processados": len(pedidos_status)
    }
```

### Passo 3: Compare com load test

```python
# arquivo: labs/lab_01_comparacao.py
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
```

### Como rodar:

```bash
# Terminal 1: Servidor sincrono
uvicorn labs.lab_01_sincrono:app --port 8001 --workers 1

# Terminal 2: Servidor assincrono
uvicorn labs.lab_01_assincrono:app --port 8002 --workers 1

# Terminal 3: Comparacao
python labs/lab_01_comparacao.py
```

### Resultado esperado:

```
SINCRONO:    ~5 req/s,   p99 ~3000ms,  falhas sob carga
ASSINCRONO:  ~500 req/s, p99 ~50ms,    zero falhas
```

**A diferenca e de 100x.** Esse e o poder da comunicacao assincrona.

---

## Desafio 1: Implemente com SQS Real

> **Missao:** Refatore a versao assincrona para usar AWS SQS de verdade.
> Use LocalStack para nao gastar dinheiro.

```python
# arquivo: exercicios/desafio_01_sqs.py
"""
DESAFIO 1: Pizzaria com SQS Real
==================================
Instrucoes:
1. Suba o LocalStack: docker run -p 4566:4566 localstack/localstack
2. Crie uma fila SQS
3. O endpoint /pedido envia para a fila SQS
4. Um worker consome da fila SQS
5. BONUS: Adicione uma Dead Letter Queue para pedidos que falharem 3x

Comandos uteis:
  aws --endpoint-url=http://localhost:4566 sqs create-queue --queue-name pizzaria-pedidos
  aws --endpoint-url=http://localhost:4566 sqs list-queues
"""

import boto3

# TODO: Configure o cliente SQS apontando para LocalStack
# sqs = boto3.client('sqs', endpoint_url='http://localhost:4566', ...)

# TODO: Crie o endpoint que envia para a fila

# TODO: Crie o worker que consome da fila

# TODO: BONUS - Configure Dead Letter Queue
# TODO: BONUS - Adicione idempotency key no pedido
# TODO: BONUS - Registre `message_id` processado para deduplicacao
# TODO: BONUS - Use retry com exponential backoff + jitter
```

---

## Desafio 1B: Torne o consumo robusto

Nivel Staff exige que voce responda e implemente:

1. O que acontece se o worker cair no meio do processamento?
2. Como voce evita processar a mesma mensagem duas vezes?
3. Quando a mensagem deve ir para a DLQ?
4. Como voce protege o sistema de um pico de mensagens?
5. Quando fila e melhor que pub/sub ou stream?

---

## Checklist de Entrevista

Antes de seguir, responda em uma frase cada:

1. Quando eu aceito duplicacao?
2. Quando eu preciso de idempotencia?
3. Quando ordering importa de verdade?
4. Quando eu prefiro DLQ em vez de retry infinito?
5. Quando eu escolho fila, pub/sub ou stream?

Se suas respostas forem vagas, a arquitetura tambem vai ser.

---

## Reflexao da Fase 1

Antes de seguir, responda em **uma frase**:

> "Quando eu deveria usar comunicacao sincrona e quando assincrona?"

Se voce respondeu algo como *"Sincrono quando o cliente precisa da resposta imediata,
assincrono quando o processamento pode acontecer em background"*, voce internalizou
o conceito.

---

## Conexao com o Livro

| Topico desta fase | Referencia no livro |
|---|---|
| Comunicacao sincrona | Cap. 1 - Communication, p. 2-3 |
| Comunicacao assincrona | Cap. 1 - Asynchronous communication, p. 4 |
| Escolha sync vs async | Cap. 1 - System Design Concepts, p. 2 |

---

**Proximo:** [Fase 2 - A Promessa](../fase-02-a-promessa/README.md) - Quando os dados mentem: consistencia em sistemas distribuidos

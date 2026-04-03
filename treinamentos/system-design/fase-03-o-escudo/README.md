# Fase 3: O Escudo

> **Pergunta Gatilho:** Se a Amazon ficar fora do ar por 1 hora, ela perde aproximadamente
> $34 milhoes. Como eles garantem 99.99% de disponibilidade?

---

## A Analogia Feynman: O Hospital

Imagine um hospital de emergencia. Ele NUNCA pode fechar. Como eles garantem isso?

1. **Geradores de backup** - Se a energia cair, o gerador liga em segundos. O paciente
   na mesa de cirurgia nem percebe. Isso e **redundancia**.

2. **Multiplos medicos** - Se um medico passa mal, outro assume. Nenhum paciente fica
   sem atendimento. Isso e **tolerancia a falhas**.

3. **Triagem** - A enfermeira na entrada direciona cada paciente para o medico certo.
   Se um consultorio lota, ela manda para outro. Isso e **balanceamento de carga**.

```
HOSPITAL (Sistema de Alta Disponibilidade)
==========================================

                    +------------------+
                    |    TRIAGEM       |   <-- Load Balancer
                    | (Enfermeira)     |
                    +--------+---------+
                             |
              +--------------+--------------+
              |              |              |
        +-----+----+  +-----+----+  +------+---+
        | MEDICO 1 |  | MEDICO 2 |  | MEDICO 3 |   <-- App Servers
        | (Ativo)  |  | (Ativo)  |  | (Standby)|
        +-----+----+  +-----+----+  +------+---+
              |              |              |
        +-----+----+  +-----+----+  +------+---+
        |GERADOR 1 |  |GERADOR 2 |  |GERADOR 3 |   <-- Redundancia
        | (Backup) |  | (Backup) |  | (Backup) |
        +----------+  +----------+  +----------+

Se o Medico 1 cai --> Triagem redireciona para Medico 2
Se a energia cai  --> Gerador assume automaticamente
Se TUDO lota      --> Medico 3 (standby) entra em acao
```

**Feynman diria:** *"Um hospital que depende de um unico medico nao e um hospital,
e uma roleta russa. Seu sistema e a mesma coisa."*

---

## Conceito Core: Disponibilidade, Confiabilidade e Tolerancia a Falhas

### 1. Disponibilidade (Availability)

Disponibilidade e a porcentagem de tempo que um sistema esta **operacional e acessivel**.

**A formula:**

```
Disponibilidade = Tempo de Operacao / (Tempo de Operacao + Tempo de Inatividade)

Ou seja:

A = Uptime / (Uptime + Downtime)
```

#### A Tabela dos Nines

Quando alguem fala "tres nines" ou "cinco nines", esta falando disso:

```
+----------+------------------+---------------------+--------------------+
| Nines    | Disponibilidade  | Downtime por ANO    | Downtime por MES   |
+----------+------------------+---------------------+--------------------+
| 1 nine   | 90%              | 36.5 dias           | 3 dias             |
| 2 nines  | 99%              | 3.65 dias           | 7.3 horas          |
| 3 nines  | 99.9%            | 8.76 horas          | 43.8 minutos       |
| 4 nines  | 99.99%           | 52.6 minutos        | 4.38 minutos       |
| 5 nines  | 99.999%          | 5.26 minutos        | 26.3 segundos      |
| 6 nines  | 99.9999%         | 31.5 segundos       | 2.63 segundos      |
+----------+------------------+---------------------+--------------------+
```

**Para contextualizar:**
- A maioria dos SLAs de cloud e 99.9% a 99.99%
- 99.99% = voce pode ficar fora do ar no MAXIMO 52 minutos por ano
- Cada "nine" extra custa EXPONENCIALMENTE mais caro

#### Disponibilidade em Sequencia (Series)

Quando componentes estao em SERIE, a disponibilidade DIMINUI. Se um falha, tudo falha.

```
Cliente --> [Servidor Web] --> [App Server] --> [Banco de Dados]
               99.9%             99.9%             99.9%

Disponibilidade total = A1 x A2 x A3
                      = 0.999 x 0.999 x 0.999
                      = 0.997 (99.7%)

Ou seja: 3 componentes de "tres nines" viram "dois nines e meio"!
Downtime: de 8.76h para 26.3h por ano. TRIPLICOU.
```

```
SEQUENCIA (cada componente e um ponto de falha):

+--------+     +--------+     +--------+
|  Web   |---->|  App   |---->|   DB   |
| 99.9%  |     | 99.9%  |     | 99.9%  |
+--------+     +--------+     +--------+

Total = 99.9% x 99.9% x 99.9% = 99.7%  (PIOR!)
```

#### Disponibilidade em Paralelo

Quando componentes estao em PARALELO, a disponibilidade AUMENTA. Ambos precisam falhar
ao mesmo tempo para o sistema cair.

```
                    +--------+
              +---->|  App1  |
              |     | 99.9%  |
Cliente ----->+     +--------+
              |     +--------+
              +---->|  App2  |
                    | 99.9%  |
                    +--------+

Disponibilidade = 1 - (1 - A1) x (1 - A2)
                = 1 - (1 - 0.999) x (1 - 0.999)
                = 1 - 0.001 x 0.001
                = 1 - 0.000001
                = 0.999999 (99.9999% = SEIS nines!)
```

**Resumo das formulas:**

```
SEQUENCIA:  A_total = A1 x A2 x A3 x ... x An
PARALELO:   A_total = 1 - (1-A1) x (1-A2) x ... x (1-An)
```

### 2. Como Garantir Disponibilidade

#### Redundancia

Ter multiplas copias do mesmo componente. Se um cai, outro assume.

```
SEM REDUNDANCIA:                COM REDUNDANCIA:
+--------+                      +--------+  +--------+
|Servidor| <-- unico            |Server 1|  |Server 2|
+--------+     ponto            +--------+  +--------+
               de falha              |            |
Se cair = GAME OVER             Se 1 cair = outro assume
```

#### Tolerancia a Falhas (Fault Tolerance)

O sistema CONTINUA funcionando mesmo quando componentes falham.
Nao e so ter backup - e ter o mecanismo AUTOMATICO de troca.

#### Balanceamento de Carga (Load Balancing)

Distribui o trafego entre multiplas instancias. Se uma cai, para de receber trafego.

### 3. Padroes de Disponibilidade

#### Active-Active Failover

TODOS os servidores processam trafego o tempo todo. Se um cai, os outros absorvem a carga.

```
ACTIVE-ACTIVE:

              +----------------+
              | Load Balancer  |
              +-------+--------+
                      |
         +------------+------------+
         |            |            |
   +-----+----+ +----+-----+ +----+-----+
   | Server 1 | | Server 2 | | Server 3 |
   | (ATIVO)  | | (ATIVO)  | | (ATIVO)  |
   | 33% carga| | 33% carga| | 33% carga|
   +----------+ +----------+ +----------+

Se Server 2 cai:

   +-----+----+              +----+-----+
   | Server 1 |              | Server 3 |
   | (ATIVO)  |              | (ATIVO)  |
   | 50% carga|              | 50% carga|
   +----------+              +----------+

Vantagem: usa todos os recursos o tempo todo
Desafio: precisa de sincronizacao entre servidores
```

#### Active-Passive Failover

Apenas um servidor processa trafego. O outro fica em STANDBY, pronto para assumir.

```
ACTIVE-PASSIVE:

              +----------------+
              | Load Balancer  |
              +-------+--------+
                      |
         +------------+------------+
         |                         |
   +-----+----+             +-----+----+
   | Server 1 |             | Server 2 |
   | (ATIVO)  |             | (STANDBY)|
   | 100% carg|    sync     | 0% carga |
   |    a      |<---------->|  espera  |
   +----------+             +----------+

Se Server 1 cai:

                        +-----+----+
                        | Server 2 |
                        | (ATIVO!) |
                        | 100% carg|
                        |    a     |
                        +----------+

Vantagem: mais simples, sem conflitos de dados
Desafio: recurso "desperdicado" em standby
```

### 4. Padroes de Replicacao

#### Single-Leader Replication

Um unico lider recebe TODAS as escritas. Os followers recebem copias.

```
SINGLE-LEADER:

                Escritas
                   |
                   v
            +------+------+
            |   LEADER    |
            | (leitura +  |
            |  escrita)   |
            +------+------+
                   |
          replicacao (sync ou async)
                   |
         +---------+---------+
         |                   |
   +-----+------+     +-----+------+
   | FOLLOWER 1 |     | FOLLOWER 2 |
   | (so leitura|     | (so leitura|
   |  )         |     |  )         |
   +------------+     +------------+

Vantagens:
- Sem conflito de escrita (so 1 escreve)
- Consistencia mais facil de garantir

Desvantagens:
- Leader e ponto unico de falha (ate fazer failover)
- Todas as escritas passam por 1 no
```

#### Multi-Leader Replication

Multiplos lideres aceitam escritas. Precisam sincronizar entre si.

```
MULTI-LEADER:

   Escritas          Escritas          Escritas
      |                 |                 |
      v                 v                 v
+-----+------+   +-----+------+   +-----+------+
|  LEADER 1  |<->|  LEADER 2  |<->|  LEADER 3  |
| (leitura + |   | (leitura + |   | (leitura + |
|  escrita)  |   |  escrita)  |   |  escrita)  |
+------------+   +------------+   +------------+
  Regiao A         Regiao B         Regiao C

Vantagens:
- Sem ponto unico de falha
- Escritas em qualquer regiao (baixa latencia)

Desvantagens:
- CONFLITOS de escrita (2 leaders escrevem a mesma coisa)
- Resolucao de conflitos e COMPLEXA
  (last-write-wins? merge? manual?)
```

### Resiliencia Operacional: Como Falhar Sem Destruir o Sistema

Alta disponibilidade e apenas o comeco. Em producao, o desafio real e:

- o sistema nao cair em cascata
- proteger o caminho critico
- degradar com controle
- recuperar sem causar uma segunda falha

#### Graceful Degradation

Quando o sistema entra em estresse, voce NAO deve tratar todas as features como iguais.

Exemplo de ordem de degradacao num e-commerce:

1. desligar recomendacoes
2. desligar ordenacoes caras e filtros secundarios
3. servir catalogo com cache stale
4. atrasar emails e webhooks
5. colocar dashboards admin em modo eventual
6. proteger checkout e pagamento
7. se a consistencia estiver em risco, recusar checkout antes de corromper pedido

**Principio:** degrade experiencia opcional antes de degradar corretude de negocio.

#### Load Shedding e Admission Control

Aceitar todo trafego durante sobrecarga parece "alta disponibilidade", mas na pratica derruba tudo.

Ferramentas:
- limite de concorrencia por endpoint
- fila com tamanho maximo
- rate limiting por usuario, tenant ou API key
- classes de prioridade (`checkout > login > browse > analytics`)
- fast fail (`429`/`503`) quando o sistema esta saturado

```
ERRADO:
aceita tudo -> threads lotam -> timeouts sobem -> retries explodem -> sistema inteiro sofre

CERTO:
rejeita cedo trafego de baixa prioridade -> preserva o caminho critico
```

#### Retry Storms

Retry ajuda em falha transiente. Retry cego cria tempestade.

Exemplo de amplificacao:
- cliente tenta 3x
- API tenta 3x
- worker tenta 3x
- uma unica falha vira ate 27 chamadas

Boas praticas:
- retries so para operacoes idempotentes ou protegidas por chave de idempotencia
- timeout curto e coerente com o SLO
- exponential backoff + jitter
- limite de tentativas
- um "dono" do retry por camada
- retry budget para nao transformar incidente pequeno em outage grande

#### Cascading Failure

Cascata geralmente comeca com lentidao, nao com crash.

Exemplo:
1. pagamento externo fica lento
2. threads de checkout ficam bloqueadas
3. pool de conexoes satura
4. fila interna cresce
5. clientes fazem retry
6. banco sofre lock contention
7. endpoints sem relacao direta tambem degradam

Mitigacoes:
- circuit breaker
- bulkhead entre componentes
- timeout agressivo
- fallback claro
- shed de trafego nao essencial
- isolamento de pools e filas por fluxo

#### Queue Overload e Recuperacao

Fila nao e buraco negro infinito. Se o consumidor cai por 20 minutos, a recuperacao pode ser pior que a falha original.

Voce precisa monitorar:
- tamanho da fila
- idade da mensagem mais antiga
- taxa de entrada vs saida
- DLQ growth
- tempo estimado para zerar backlog

Na volta do consumidor:
- nao reprocese tudo com concorrencia maxima
- use replay controlado
- proteja DB e APIs externas
- trate poison messages cedo
- priorize eventos criticos se o negocio permitir

#### Partial Failures

A maioria dos incidentes reais e parcial:
- uma AZ lenta
- uma replica atrasada
- uma dependencia com 20% de erro
- um shard quente
- um tenant abusando do sistema

Perguntas obrigatorias:
1. O que continua funcionando?
2. O que fica stale?
3. O que entra em modo read-only?
4. O que deve falhar rapido?
5. O que pode ser enfileirado para depois?

#### Dois Cenarios Reais

##### Cenario 1: Retry storm no gateway de pagamento

O gateway externo sobe de 300ms para 8s.
O checkout espera demais, o cliente faz retry, o worker de confirmacao tambem.

Resultado ruim:
- threads bloqueadas
- conexoes abertas por muito tempo
- duplicacao de tentativas
- latencia explode em servicos que nem chamam pagamento diretamente

Resposta correta:
- timeout menor que o timeout do cliente
- circuit breaker apos limiar de falha
- idempotency key obrigatoria
- "pagamento pendente" para fluxos que suportam reconciliacao
- retry em uma camada so

##### Cenario 2: Worker volta e derruba o sistema

O worker de estoque ficou fora do ar 25 minutos. Quando volta, tenta consumir backlog inteiro no maximo.

Resultado ruim:
- replica lag dispara
- lock contention no banco
- cache invalida em massa
- checkout, que estava bem, comeca a falhar

Resposta correta:
- throttling de replay
- limites por consumidor
- prioridade para eventos mais sensiveis
- medicao de backlog age e tempo de drenagem
- liberar concorrencia gradualmente conforme saturacao real

---

### 5. Confiabilidade (Reliability)

Confiabilidade e a probabilidade de um sistema **funcionar CORRETAMENTE** por um
periodo de tempo, sob condicoes normais.

**Metricas chave:**

```
MTBF = Mean Time Between Failures (Tempo Medio Entre Falhas)
     = Tempo total de operacao / Numero de falhas

MTTR = Mean Time To Repair (Tempo Medio Para Reparo)
     = Tempo total de reparo / Numero de reparos

Exemplo:
  Sistema rodou 1000 horas, teve 2 falhas, levou 4 horas para consertar cada

  MTBF = 1000 / 2 = 500 horas entre falhas
  MTTR = 8 / 2    = 4 horas para consertar

  Disponibilidade = MTBF / (MTBF + MTTR)
                   = 500 / (500 + 4)
                   = 99.2%
```

#### Confiabilidade vs Disponibilidade

**Nao sao a mesma coisa e NAO sao mutuamente exclusivas!**

```
+---------------------------------------------+----------------------------------+
| Cenario                                     | Disponibilidade | Confiabilidade |
+---------------------------------------------+----------------------------------+
| Sistema cai 1x/ano por 5min e               |                 |                |
| conserta rapido                             | ALTA (99.99%)   | BAIXA (cai)    |
+---------------------------------------------+----------------------------------+
| Sistema nunca cai, mas retorna              |                 |                |
| dados errados 10% do tempo                 | ALTA (100%)     | BAIXA (erros)  |
+---------------------------------------------+----------------------------------+
| Sistema nunca cai e sempre                  |                 |                |
| retorna dados corretos                      | ALTA            | ALTA           |
+---------------------------------------------+----------------------------------+
| Sistema cai frequentemente e               |                 |                |
| quando funciona, da dados errados          | BAIXA           | BAIXA          |
+---------------------------------------------+----------------------------------+
```

**Resumo:**
- **Disponibilidade** = "O sistema esta no ar?"
- **Confiabilidade** = "O sistema funciona CORRETAMENTE?"

Um sistema pode estar disponivel mas nao ser confiavel (retorna lixo).
Um sistema confiavel tende a ser disponivel, mas nao necessariamente.

### 6. Tolerancia a Falhas (Fault Tolerance)

A capacidade de um sistema continuar operando quando componentes falham.

#### Replicacao

Manter copias dos dados em multiplos nos.

```
REPLICACAO SINCRONA:

  Cliente --> Leader --> | ESPERA | --> Follower confirma --> Cliente recebe OK
                         |       |
                         +-------+
                         Garantia: dado esta em 2 lugares ANTES de confirmar
                         Custo: mais lento (precisa esperar follower)

REPLICACAO ASSINCRONA:

  Cliente --> Leader --> Cliente recebe OK (imediato!)
                    |
                    +--> Follower recebe depois (eventualmente)

                    Garantia: NENHUMA de que o follower tem o dado
                    Vantagem: mais rapido para o cliente
```

#### Checkpointing

Salvar o estado do sistema periodicamente. Se falhar, volta para o ultimo checkpoint.

```
CHECKPOINTING:

  Estado 1 --> Estado 2 --> Estado 3 --> FALHA!
     |            |            |
  [Save]       [Save]       [Save]
     |            |            |
  Checkpoint   Checkpoint   Checkpoint
     1            2            3

  Recuperacao: volta para Checkpoint 3 (perde ZERO ou minimo de dados)
```

### 7. RTO e RPO

Dois conceitos fundamentais para planejamento de recuperacao:

```
                      FALHA AQUI
                          |
  |------RPO------|-------+--------RTO--------|
  |               |       |                   |
  v               v       v                   v
Ultimo         Ultimo   Sistema            Sistema
Backup         Dado     Caiu               Voltou
Completo       Salvo

RPO = Recovery Point Objective (Objetivo de Ponto de Recuperacao)
    = Quanta DADOS voce aceita perder?
    = "Qual o maximo de dados que posso perder?"

RTO = Recovery Time Objective (Objetivo de Tempo de Recuperacao)
    = Quanto TEMPO voce aceita ficar fora do ar?
    = "Qual o maximo de tempo para voltar a funcionar?"

Exemplos:
+------------------+--------+--------+
| Sistema          | RPO    | RTO    |
+------------------+--------+--------+
| Blog pessoal     | 24h    | 48h    |
| E-commerce       | 1h     | 4h     |
| Banco digital    | 0s     | 30s    |
| Bolsa de valores | 0s     | 0s     |
+------------------+--------+--------+
```

---

## Lab 3: Sistema Resiliente com Health Checks e Failover

**Objetivo:** Construir um sistema com 3 servidores de aplicacao, um load balancer
com health checks, matar um servidor e observar o failover automatico. Medir a
disponibilidade antes e depois de adicionar redundancia.

### Opcao Go

Arquivo equivalente:
- `../labs-golang/lab_03_escudo.go`

```bash
cd treinamentos/system-design/labs-golang
go run lab_03_escudo.go
```

### Parte 1: O Sistema Completo

```python
# arquivo: labs/lab_03_escudo.py
"""
LAB 3: O Escudo - Disponibilidade e Failover
==============================================
Simula um sistema com:
- 3 servidores de aplicacao (threads)
- 1 load balancer com health checks
- Mecanismo de failover automatico
- Medicao de disponibilidade em tempo real
"""

import threading
import time
import random
import statistics
from dataclasses import dataclass, field
from typing import Optional


# =============================================================
# PARTE 1: Servidor de Aplicacao
# =============================================================

@dataclass
class AppServer:
    """Simula um servidor de aplicacao."""
    name: str
    port: int
    is_healthy: bool = True
    is_running: bool = True
    requests_handled: int = 0
    requests_failed: int = 0
    total_response_time: float = 0.0
    _lock: threading.Lock = field(default_factory=threading.Lock)

    def handle_request(self, request_id: int) -> dict:
        """Processa uma requisicao."""
        with self._lock:
            if not self.is_running or not self.is_healthy:
                self.requests_failed += 1
                return {
                    "server": self.name,
                    "request_id": request_id,
                    "status": "ERROR",
                    "message": f"{self.name} esta fora do ar!"
                }

            # Simula tempo de processamento (10ms a 100ms)
            process_time = random.uniform(0.01, 0.1)
            time.sleep(process_time)

            self.requests_handled += 1
            self.total_response_time += process_time

            return {
                "server": self.name,
                "request_id": request_id,
                "status": "OK",
                "response_time_ms": f"{process_time*1000:.1f}ms"
            }

    def health_check(self) -> bool:
        """Retorna True se o servidor esta saudavel."""
        return self.is_running and self.is_healthy

    def kill(self):
        """Simula uma falha no servidor."""
        self.is_running = False
        print(f"\n  [FALHA] {self.name} CAIU! (simulando crash)")

    def revive(self):
        """Reinicia o servidor."""
        self.is_running = True
        self.is_healthy = True
        print(f"\n  [RECOVERY] {self.name} voltou!")

    def get_stats(self) -> dict:
        """Retorna estatisticas do servidor."""
        total = self.requests_handled + self.requests_failed
        avg_time = (self.total_response_time / self.requests_handled * 1000
                    if self.requests_handled > 0 else 0)
        return {
            "name": self.name,
            "status": "UP" if self.health_check() else "DOWN",
            "handled": self.requests_handled,
            "failed": self.requests_failed,
            "avg_response_ms": f"{avg_time:.1f}ms"
        }


# =============================================================
# PARTE 2: Load Balancer com Health Checks
# =============================================================

class LoadBalancer:
    """
    Load Balancer simples com:
    - Round-robin entre servidores saudaveis
    - Health checks periodicos
    - Failover automatico
    """

    def __init__(self, servers: list[AppServer], health_check_interval: float = 1.0):
        self.servers = servers
        self.healthy_servers: list[AppServer] = list(servers)
        self.current_index = 0
        self.health_check_interval = health_check_interval
        self._lock = threading.Lock()
        self._running = True

        # Metricas do LB
        self.total_requests = 0
        self.successful_requests = 0
        self.failed_requests = 0
        self.failover_events = 0

        # Inicia thread de health check
        self._health_thread = threading.Thread(
            target=self._run_health_checks,
            daemon=True
        )
        self._health_thread.start()

    def _run_health_checks(self):
        """Thread que verifica a saude dos servidores periodicamente."""
        while self._running:
            with self._lock:
                previously_healthy = set(s.name for s in self.healthy_servers)
                self.healthy_servers = [s for s in self.servers if s.health_check()]
                currently_healthy = set(s.name for s in self.healthy_servers)

                # Detecta failover
                removed = previously_healthy - currently_healthy
                added = currently_healthy - previously_healthy

                for name in removed:
                    print(f"  [HEALTH CHECK] {name} removido do pool (UNHEALTHY)")
                    self.failover_events += 1
                for name in added:
                    print(f"  [HEALTH CHECK] {name} adicionado ao pool (HEALTHY)")

            time.sleep(self.health_check_interval)

    def route_request(self, request_id: int) -> dict:
        """Roteia uma requisicao para o proximo servidor saudavel."""
        with self._lock:
            self.total_requests += 1

            if not self.healthy_servers:
                self.failed_requests += 1
                return {
                    "status": "ERROR",
                    "message": "TODOS os servidores estao fora do ar!",
                    "request_id": request_id
                }

            # Round-robin
            server = self.healthy_servers[self.current_index % len(self.healthy_servers)]
            self.current_index += 1

        # Processa fora do lock (nao bloqueia outras requests)
        result = server.handle_request(request_id)

        with self._lock:
            if result["status"] == "OK":
                self.successful_requests += 1
            else:
                self.failed_requests += 1

        return result

    def get_availability(self) -> float:
        """Calcula a disponibilidade atual."""
        if self.total_requests == 0:
            return 100.0
        return (self.successful_requests / self.total_requests) * 100

    def stop(self):
        """Para o load balancer."""
        self._running = False


# =============================================================
# PARTE 3: Gerador de Carga
# =============================================================

def generate_load(lb: LoadBalancer, requests_per_second: int,
                  duration_seconds: int, results: list):
    """Gera carga constante no load balancer."""
    interval = 1.0 / requests_per_second
    request_id = 0

    end_time = time.time() + duration_seconds
    while time.time() < end_time:
        request_id += 1
        result = lb.route_request(request_id)
        results.append(result)
        time.sleep(interval)

    return results


# =============================================================
# PARTE 4: Cenarios de Teste
# =============================================================

def print_separator(title: str):
    print(f"\n{'='*60}")
    print(f"  {title}")
    print(f"{'='*60}")


def print_server_stats(servers: list[AppServer]):
    print(f"\n  {'Server':<12} {'Status':<8} {'Handled':<10} {'Failed':<10} {'Avg Time'}")
    print(f"  {'-'*12} {'-'*8} {'-'*10} {'-'*10} {'-'*10}")
    for s in servers:
        stats = s.get_stats()
        print(f"  {stats['name']:<12} {stats['status']:<8} "
              f"{stats['handled']:<10} {stats['failed']:<10} {stats['avg_response_ms']}")


def cenario_1_sem_redundancia():
    """Cenario 1: Servidor unico - sem redundancia."""
    print_separator("CENARIO 1: Servidor Unico (Sem Redundancia)")
    print("  Um unico servidor. Se cair, tudo para.\n")

    server = AppServer(name="Server-Solo", port=8001)
    lb = LoadBalancer([server], health_check_interval=0.5)
    results = []

    # Fase 1: trafego normal por 3 segundos
    print("  [Fase 1] Trafego normal por 3s...")
    t = threading.Thread(
        target=generate_load,
        args=(lb, 10, 3, results)
    )
    t.start()
    t.join()

    print(f"  Disponibilidade apos fase 1: {lb.get_availability():.2f}%")

    # Fase 2: servidor cai, trafego continua por 3 segundos
    server.kill()
    print("  [Fase 2] Servidor caiu! Trafego continua por 3s...")

    t = threading.Thread(
        target=generate_load,
        args=(lb, 10, 3, results)
    )
    t.start()
    t.join()

    print(f"\n  Disponibilidade FINAL: {lb.get_availability():.2f}%")
    print_server_stats([server])
    lb.stop()

    return lb.get_availability()


def cenario_2_com_redundancia():
    """Cenario 2: 3 servidores com load balancer e failover."""
    print_separator("CENARIO 2: 3 Servidores (Com Redundancia + Failover)")
    print("  Tres servidores atras de um Load Balancer.")
    print("  Se um cair, os outros assumem automaticamente.\n")

    servers = [
        AppServer(name="Server-1", port=8001),
        AppServer(name="Server-2", port=8002),
        AppServer(name="Server-3", port=8003),
    ]
    lb = LoadBalancer(servers, health_check_interval=0.5)
    results = []

    # Fase 1: trafego normal por 3 segundos
    print("  [Fase 1] Trafego normal por 3s (3 servidores ativos)...")
    t = threading.Thread(
        target=generate_load,
        args=(lb, 10, 3, results)
    )
    t.start()
    t.join()

    print(f"  Disponibilidade apos fase 1: {lb.get_availability():.2f}%")

    # Fase 2: mata 1 servidor, trafego continua
    servers[1].kill()
    time.sleep(1)  # Espera health check detectar

    print("  [Fase 2] Server-2 caiu! Trafego continua por 3s...")
    t = threading.Thread(
        target=generate_load,
        args=(lb, 10, 3, results)
    )
    t.start()
    t.join()

    print(f"  Disponibilidade apos fase 2: {lb.get_availability():.2f}%")

    # Fase 3: mata mais 1 servidor
    servers[2].kill()
    time.sleep(1)

    print("  [Fase 3] Server-3 tambem caiu! So Server-1 resta. Trafego por 3s...")
    t = threading.Thread(
        target=generate_load,
        args=(lb, 10, 3, results)
    )
    t.start()
    t.join()

    print(f"\n  Disponibilidade FINAL: {lb.get_availability():.2f}%")
    print_server_stats(servers)
    lb.stop()

    return lb.get_availability()


def cenario_3_failover_e_recovery():
    """Cenario 3: Failover + Recovery automatico."""
    print_separator("CENARIO 3: Failover + Recovery")
    print("  Servidor cai, trafego redistribui, servidor volta.\n")

    servers = [
        AppServer(name="Primary", port=8001),
        AppServer(name="Secondary", port=8002),
        AppServer(name="Tertiary", port=8003),
    ]
    lb = LoadBalancer(servers, health_check_interval=0.5)
    results = []

    # Fase 1: tudo normal
    print("  [Fase 1] Tudo normal por 2s...")
    t = threading.Thread(target=generate_load, args=(lb, 10, 2, results))
    t.start()
    t.join()

    # Fase 2: mata Primary
    servers[0].kill()
    time.sleep(1)
    print("  [Fase 2] Primary caiu! Trafego por 2s com 2 servidores...")
    t = threading.Thread(target=generate_load, args=(lb, 10, 2, results))
    t.start()
    t.join()

    # Fase 3: Primary volta
    servers[0].revive()
    time.sleep(1)
    print("  [Fase 3] Primary voltou! Trafego por 2s com 3 servidores...")
    t = threading.Thread(target=generate_load, args=(lb, 10, 2, results))
    t.start()
    t.join()

    print(f"\n  Disponibilidade FINAL: {lb.get_availability():.2f}%")
    print(f"  Eventos de failover: {lb.failover_events}")
    print_server_stats(servers)
    lb.stop()

    return lb.get_availability()


# =============================================================
# PARTE 5: Comparacao Final
# =============================================================

def main():
    print("\n" + "=" * 60)
    print("  LAB 3: O ESCUDO")
    print("  Disponibilidade, Redundancia e Failover")
    print("=" * 60)

    # Roda os 3 cenarios
    avail_1 = cenario_1_sem_redundancia()
    print()
    avail_2 = cenario_2_com_redundancia()
    print()
    avail_3 = cenario_3_failover_e_recovery()

    # Comparacao final
    print_separator("COMPARACAO FINAL")
    print(f"""
  +-----------------------------------+-------------------+
  | Cenario                           | Disponibilidade   |
  +-----------------------------------+-------------------+
  | 1 servidor (sem redundancia)      | {avail_1:>15.2f}%  |
  +-----------------------------------+-------------------+
  | 3 servidores (com failover)       | {avail_2:>15.2f}%  |
  +-----------------------------------+-------------------+
  | 3 servidores (failover+recovery)  | {avail_3:>15.2f}%  |
  +-----------------------------------+-------------------+

  Conclusao:
  - Sem redundancia, uma falha = downtime TOTAL
  - Com redundancia + failover, o sistema sobrevive a falhas
  - Com recovery, a disponibilidade se mantem proxima de 100%

  Isso e o poder do "Escudo": REDUNDANCIA + HEALTH CHECKS + FAILOVER
    """)


if __name__ == "__main__":
    main()
```

### Como rodar:

```bash
python labs/lab_03_escudo.py
```

### Resultado esperado:

```
==============================================================
  COMPARACAO FINAL
==============================================================

  +-----------------------------------+-------------------+
  | Cenario                           | Disponibilidade   |
  +-----------------------------------+-------------------+
  | 1 servidor (sem redundancia)      |           50.00%  |
  +-----------------------------------+-------------------+
  | 3 servidores (com failover)       |          ~98.00%  |
  +-----------------------------------+-------------------+
  | 3 servidores (failover+recovery)  |          ~99.50%  |
  +-----------------------------------+-------------------+
```

**O que voce aprendeu:**
1. Health checks detectam falhas automaticamente
2. O load balancer remove servidores doentes do pool
3. Redundancia transforma um problema catastrofico em um inconveniente menor
4. Recovery automatico traz a disponibilidade de volta para perto de 100%

---

## Desafio 3: Deploy com ELB + EC2 na AWS

> **Missao:** Implemente o sistema de alta disponibilidade na AWS (ou LocalStack).
> Use ELB + 2 instancias EC2 + health checks. Implemente failover active-passive.

```python
# arquivo: exercicios/desafio_03_elb.py
"""
DESAFIO 3: Alta Disponibilidade com ELB + EC2
===============================================
Instrucoes:
1. Suba o LocalStack: docker run -p 4566:4566 localstack/localstack
2. Crie 2 instancias EC2 (simuladas)
3. Crie um Application Load Balancer (ALB)
4. Configure health checks no ALB
5. Mate uma instancia e observe o failover

Alternativa: Use AWS Free Tier com t2.micro

Comandos uteis (LocalStack):
  # Criar instancias
  aws --endpoint-url=http://localhost:4566 ec2 run-instances \
      --image-id ami-12345 --count 2 --instance-type t2.micro

  # Criar Load Balancer
  aws --endpoint-url=http://localhost:4566 elbv2 create-load-balancer \
      --name meu-alb --type application --subnets subnet-1 subnet-2

  # Criar Target Group com health check
  aws --endpoint-url=http://localhost:4566 elbv2 create-target-group \
      --name meu-tg --protocol HTTP --port 80 \
      --health-check-path /health \
      --health-check-interval-seconds 10 \
      --healthy-threshold-count 2 \
      --unhealthy-threshold-count 3

  # Registrar instancias no Target Group
  aws --endpoint-url=http://localhost:4566 elbv2 register-targets \
      --target-group-arn <arn> \
      --targets Id=<instance-id-1> Id=<instance-id-2>
"""

import boto3

# TODO: Configure o cliente EC2 e ELBv2 apontando para LocalStack
# ec2 = boto3.client('ec2', endpoint_url='http://localhost:4566', ...)
# elbv2 = boto3.client('elbv2', endpoint_url='http://localhost:4566', ...)

# TODO: Crie 2 instancias EC2

# TODO: Crie um ALB com health checks

# TODO: Registre as instancias no ALB

# TODO: Implemente active-passive failover
#   - Uma instancia e a "primaria" (recebe todo o trafego)
#   - A outra e "standby" (so recebe se a primaria cair)
#   - Use weighted target groups ou Route 53 failover routing

# TODO: Teste matando a instancia primaria e verificando
#   que o trafego vai para a standby

# BONUS: Implemente alarmes CloudWatch para notificar quando
#   ocorre um failover
```

---

## Reflexao da Fase 3

Antes de seguir, responda em **uma frase**:

> "Qual a diferenca entre disponibilidade e confiabilidade?"

Se voce respondeu algo como *"Disponibilidade e o sistema estar no ar, confiabilidade
e o sistema funcionar corretamente - um sistema pode estar disponivel mas nao ser
confiavel"*, voce internalizou o conceito.

---

## Conexao com o Livro

| Topico desta fase | Referencia no livro |
|---|---|
| Disponibilidade e os Nines | Cap. 1 - Availability, p. 9-14 |
| Confiabilidade (MTBF, MTTR) | Cap. 1 - Reliability, p. 15-16 |
| Tolerancia a Falhas (Replicacao, Checkpointing) | Cap. 1 - Fault Tolerance, p. 18-20 |

---

**Proximo:** [Fase 4 - O Crescimento](../fase-04-o-crescimento/README.md) - Quando milhoes de usuarios chegam: escalabilidade horizontal e vertical

# Fase 5: A Balanca

> **Pergunta Gatilho:** Por que o Google escolheu consistencia eventual para o Gmail
> mas consistencia forte para o Google Docs? Nao sao ambos "dados do usuario"?

---

## A Analogia Feynman: A Gangorra do Playground

Imagine uma gangorra no parquinho. De um lado, voce tem **velocidade**. Do outro,
**seguranca**. Se voce empurra um lado pra baixo, o outro sobe.

```
                    TRADE-OFF
                       |
            Velocidade | Seguranca
                  _____|_____
                 /     |     \
                /      |      \
    [RAPIDO]===|=======O=======|===[SEGURO]
                \      |      /
                 \_____|_____/
                       |
                   PIVO (voce decide
                    onde equilibrar)

    Gmail: pivo mais pra esquerda (velocidade)
    Google Docs: pivo mais pra direita (seguranca)
```

No Gmail, se voce manda um email e seu amigo demora 2 segundos pra ver na caixa
de entrada, tudo bem. Ninguem morre.

No Google Docs, se voce e seu colega estao editando o MESMO paragrafo e um sobrescreve
o outro, voce perde trabalho. Isso e inaceitavel.

**Feynman diria:** *"Nao existe sistema perfeito. Existe sistema que sabe ONDE
colocar o pivo da gangorra."*

---

## Conceito Core: Trade-offs e Falacias da Computacao Distribuida

### As 8 Falacias da Computacao Distribuida

Em 1994, L. Peter Deutsch (e mais tarde James Gosling) documentaram 8 suposicoes
que todo programador faz quando comeca a trabalhar com sistemas distribuidos.
**Todas estao ERRADAS.**

```
+-------------------------------------------------------------------+
|          AS 8 FALACIAS DA COMPUTACAO DISTRIBUIDA                  |
|              (L. Peter Deutsch, 1994)                             |
|                                                                   |
|   1. A rede e confiavel                                           |
|   2. A latencia e zero                                            |
|   3. A largura de banda e infinita                                |
|   4. A rede e segura                                              |
|   5. A topologia nao muda                                         |
|   6. Existe um unico administrador                                |
|   7. O custo de transporte e zero                                 |
|   8. A rede e homogenea                                           |
|                                                                   |
|   Quem assume qualquer uma dessas como verdade                    |
|   VAI ter problemas em producao.                                  |
+-------------------------------------------------------------------+
```

Vamos ver cada uma em detalhe:

---

#### Falacia 1: A rede e confiavel

**O que significa:** "Minha requisicao sempre vai chegar no destino."

**Exemplo real:** Em 2017, um erro de configuracao no S3 da AWS na regiao us-east-1
derrubou metade da internet. Slack, Trello, IFTTT, tudo fora. A rede NAO e confiavel.

**Como se proteger:**
- Implementar retries com exponential backoff
- Usar circuit breakers (disjuntores)
- Projetar para falha: o que acontece se essa chamada falhar?

```python
# ERRADO: assumindo rede confiavel
response = requests.get("http://servico-b/dados")
dados = response.json()

# CERTO: tratando falha de rede
import tenacity

@tenacity.retry(
    stop=tenacity.stop_after_attempt(3),
    wait=tenacity.wait_exponential(multiplier=1, min=1, max=10),
    retry=tenacity.retry_if_exception_type(requests.ConnectionError)
)
def buscar_dados():
    response = requests.get("http://servico-b/dados", timeout=5)
    response.raise_for_status()
    return response.json()
```

---

#### Falacia 2: A latencia e zero

**O que significa:** "A chamada de rede e tao rapida quanto uma chamada local."

**Exemplo real:** Uma chamada de funcao local leva ~1 nanossegundo. Uma chamada
de rede na mesma regiao AWS leva ~1 milissegundo. Isso e 1.000.000x mais lento.
Entre regioes? 50-300ms.

**Como se proteger:**
- Usar cache agressivamente (ElastiCache, CloudFront)
- Preferir chamadas em batch ao inves de uma por uma
- Manter servicos que conversam muito na mesma regiao/AZ

```
Chamada local:        ~1 ns      (1 nanossegundo)
Mesma maquina (IPC):  ~10 us     (10 microssegundos)
Mesma AZ na AWS:      ~0.5 ms    (500 microssegundos)
Mesma regiao AWS:     ~1-2 ms    (1-2 milissegundos)
Cross-region AWS:     ~50-300 ms (50-300 milissegundos)
Sao Paulo -> Virginia:~120 ms    (120 milissegundos)
```

---

#### Falacia 3: A largura de banda e infinita

**O que significa:** "Posso transferir qualquer quantidade de dados sem problema."

**Exemplo real:** Voce tem um microservico que retorna uma lista de produtos.
No dev, com 10 produtos, funciona lindo. Em producao, com 500.000 produtos,
o payload de 200MB mata o servico e a rede.

**Como se proteger:**
- Paginacao SEMPRE
- Compressao (gzip)
- Retornar apenas os campos necessarios (GraphQL, campos seletivos)
- Monitorar tamanho de payloads

---

#### Falacia 4: A rede e segura

**O que significa:** "Meus dados estao seguros trafegando pela rede."

**Exemplo real:** Em 2013, a NSA interceptava trafego entre datacenters do Google.
O trafego INTERNO entre servidores nao era criptografado. Depois disso, o Google
criptografou tudo.

**Como se proteger:**
- TLS em TODA comunicacao (inclusive interna)
- mTLS entre microservicos (AWS App Mesh, Service Mesh)
- VPC endpoints para servicos AWS
- Security Groups como firewall

---

#### Falacia 5: A topologia nao muda

**O que significa:** "A infraestrutura de rede vai ficar como esta."

**Exemplo real:** Voce hardcodou o IP de um servico. O time de infra migra para
outra subnet. Tudo quebra na sexta-feira as 18h.

**Como se proteger:**
- Service Discovery (AWS Cloud Map, Route 53)
- DNS ao inves de IPs fixos
- Load balancers como ponto de entrada
- Infraestrutura como codigo (CloudFormation, Terraform)

---

#### Falacia 6: Existe um unico administrador

**O que significa:** "Uma pessoa/time controla toda a rede."

**Exemplo real:** Seu sistema depende de uma API de pagamento (Stripe), um CDN
(CloudFront), um provedor de email (SendGrid), e um banco gerenciado (RDS). Cada
um tem seu proprio time, suas proprias regras, seus proprios SLAs.

**Como se proteger:**
- Definir SLAs e SLOs claros
- Monitorar dependencias externas
- Ter fallbacks para servicos terceiros
- Documentar pontos de contato

---

#### Falacia 7: O custo de transporte e zero

**O que significa:** "Mandar dados pela rede e de graca."

**Exemplo real:** Na AWS, trafego de SAIDA (egress) custa dinheiro. Um servico
chatty que faz 1 milhao de requests por hora entre regioes pode custar milhares
de dolares por mes SO em trafego de rede.

**Como se proteger:**
- VPC Endpoints (trafego fica na rede AWS, mais barato)
- Monitorar custos de Data Transfer
- Cache para reduzir chamadas repetidas
- Compactar dados antes de transferir

```
AWS Data Transfer Costs (estimativa):
+-------------------------------+------------------+
| Tipo                          | Custo/GB         |
+-------------------------------+------------------+
| Dentro da mesma AZ            | Gratis           |
| Entre AZs (mesma regiao)      | $0.01/GB         |
| Entre regioes                 | $0.02/GB         |
| Para a internet               | $0.09/GB         |
| Via NAT Gateway               | $0.045/GB + hora |
+-------------------------------+------------------+
```

---

#### Falacia 8: A rede e homogenea

**O que significa:** "Todos os componentes da rede usam a mesma tecnologia."

**Exemplo real:** Seu backend e em Python, o servico de ML e em Go, o legado e
em Java, o frontend faz chamadas REST, o servico interno usa gRPC, e o sistema
de eventos usa Kafka com Protobuf.

**Como se proteger:**
- APIs bem definidas e versionadas
- Formatos padrao de serializacao (JSON, Protobuf)
- API Gateway como camada de traducao
- Contratos de API (OpenAPI/Swagger)

---

### Mapeamento: Falacias vs AWS Well-Architected Framework

O AWS Well-Architected Framework tem 6 pilares que enderecam DIRETAMENTE as falacias:

```
+--------------------+-------------------------------+---------------------------+
| Falacia            | Pilar Well-Architected        | Servico AWS               |
+--------------------+-------------------------------+---------------------------+
| Rede confiavel     | Reliability                   | Route 53, ELB, Multi-AZ   |
| Latencia zero      | Performance Efficiency        | ElastiCache, CloudFront   |
| Banda infinita     | Performance Efficiency        | API Gateway throttling    |
| Rede segura        | Security                      | VPC, WAF, ACM, KMS        |
| Topologia fixa     | Operational Excellence        | Cloud Map, Service Disc.  |
| Admin unico        | Operational Excellence        | CloudWatch, X-Ray         |
| Custo zero         | Cost Optimization             | VPC Endpoints, PrivateLink|
| Rede homogenea     | Operational Excellence        | API Gateway, App Mesh     |
+--------------------+-------------------------------+---------------------------+
```

---

### Os Grandes Trade-offs em System Design

Todo sistema distribuido e uma colecao de trade-offs. Voce NUNCA tem tudo.
A arte esta em escolher quais sacrificios fazer.

---

#### Trade-off 1: Tempo vs Espaco

**A ideia:** Voce pode trocar MEMORIA por VELOCIDADE e vice-versa.

```
TEMPO (rapido)                    ESPACO (pouca memoria)
     |                                 |
     |   Cache em memoria              |   Calcular on-the-fly
     |   Pre-computar resultados       |   Comprimir dados
     |   Indices de banco              |   Lazy loading
     |   Denormalizacao                |   Normalizacao
     |                                 |
     v                                 v
   USA MAIS MEMORIA               USA MAIS CPU
```

**Exemplo classico:** Indice de banco de dados.
- SEM indice: busca sequencial, O(n), usa pouca memoria
- COM indice: busca por B-tree, O(log n), usa mais disco/memoria

---

#### Trade-off 2: Latencia vs Throughput

**A ideia:** Voce pode otimizar para responder RAPIDO (latencia baixa) ou para
processar MUITAS requisicoes (throughput alto), mas otimizar um geralmente prejudica
o outro.

```
Formulas fundamentais:

  Response Time = Latencia + Processing Time

  Throughput = Requisicoes Completadas / Tempo

  Latencia != Response Time (latencia e so o tempo de "viagem")
```

**Percentis - A metrica que importa:**

Media e ENGANOSA. Use percentis!

```
Exemplo: 100 requisicoes, tempos de resposta:

  p50 (mediana):  50% das requests sao mais rapidas que este valor
  p90:            90% das requests sao mais rapidas que este valor
  p95:            95% das requests sao mais rapidas que este valor
  p99:            99% das requests sao mais rapidas que este valor

  +----------------------------------------------------------+
  | Percentil |   Significado              |  Valor exemplo   |
  +----------------------------------------------------------+
  | p50       | "caso tipico"              |   45ms           |
  | p90       | "maioria dos usuarios"     |   120ms          |
  | p95       | "quase todo mundo"         |   250ms          |
  | p99       | "pior caso (quase)"        |   1200ms         |
  | p99.9     | "aquele usuario azarado"   |   5000ms         |
  +----------------------------------------------------------+

  IMPORTANTE: Amazon descobriu que cada 100ms a mais de latencia
  no p99 custava 1% em vendas. Netflix otimiza o p99.9.

  Distribuicao visual:
  |
  |##
  |####
  |######
  |#########
  |############
  |################
  |######################                    <-- p50 (45ms)
  |##############################
  |#####################################    <-- p90 (120ms)
  |##########################################-- p99 (1200ms)
  +-------------------------------------------> tempo (ms)
  0    50   100  200  500  1000  2000  5000
```

---

#### Trade-off 3: Performance vs Escalabilidade

**A ideia:**
- **Performance** = quao rapido para UM usuario
- **Escalabilidade** = quao rapido para UM MILHAO de usuarios

```
Um Ferrari e rapido (performance), mas so leva 2 pessoas.
Um onibus e lento (menos performance), mas leva 50 pessoas (escalavel).

Performance:      "Meu sistema responde em 10ms"
Escalabilidade:   "Meu sistema responde em 10ms para 100.000 usuarios simultaneos"

+--------------------------------------------------+
|            Performance vs Escalabilidade          |
+--------------------------------------------------+
|                                                   |
|  Vertical Scaling (Scale Up):                     |
|    - Maquina maior, mais RAM, mais CPU            |
|    - Melhora performance por request              |
|    - Tem LIMITE fisico                            |
|    - Ex: RDS db.r5.xlarge -> db.r5.24xlarge       |
|                                                   |
|  Horizontal Scaling (Scale Out):                  |
|    - Mais maquinas                                |
|    - Melhora escalabilidade (throughput)           |
|    - Pode piorar latencia (coordenacao)           |
|    - Ex: 1 instancia EC2 -> 50 instancias + ALB   |
|                                                   |
+--------------------------------------------------+
```

---

#### Trade-off 4: Consistencia vs Disponibilidade

Este e O trade-off. O mais fundamental de todos em sistemas distribuidos.
E aqui que entra o famoso **Teorema CAP**.

---

### Teorema CAP

Formulado por Eric Brewer em 2000, provado por Gilbert e Lynch em 2002.

**Em um sistema distribuido, voce so pode ter 2 de 3:**

```
                      Consistency (C)
                           /\
                          /  \
                         /    \
                        / CP   \
                       /  zone  \
                      /          \
                     /     CA     \
                    /    zone      \
                   /   (so funciona \
                  /   sem particao)  \
                 /                    \
                /         AP           \
               /        zone            \
              /____________________________\
    Availability (A)              Partition
                                  Tolerance (P)

    C = Consistency (Consistencia)
        Toda leitura recebe a escrita mais recente ou um erro.

    A = Availability (Disponibilidade)
        Toda requisicao recebe uma resposta (sem garantia de ser a mais recente).

    P = Partition Tolerance (Tolerancia a Particao)
        O sistema continua operando mesmo que mensagens entre nos
        sejam perdidas ou atrasadas.
```

**O que o CAP REALMENTE diz:**

A maioria das pessoas interpreta errado. Vamos descomplicar:

1. **Particoes de rede VAO acontecer.** Isso nao e opcional. A Falacia #1 ja disse:
   a rede NAO e confiavel. Entao P nao e uma escolha, e uma REALIDADE.

2. Se P e obrigatorio, a escolha REAL e: **C ou A durante uma particao.**

3. Quando NAO tem particao (99.99% do tempo), voce pode ter C E A.

```
A VERDADE sobre o CAP:

  +---------------------------------------------------------+
  | Situacao          | O que acontece                       |
  +---------------------------------------------------------+
  | Rede OK           | Voce tem C + A + P. Tudo lindo.     |
  | (sem particao)    |                                      |
  +---------------------------------------------------------+
  | Particao acontece | AGORA voce escolhe:                  |
  |                   |                                      |
  |                   |   CP: Retorna erro se nao consegue   |
  |                   |       garantir consistencia          |
  |                   |       Ex: DynamoDB (strongly consist)|
  |                   |           ZooKeeper, etcd            |
  |                   |                                      |
  |                   |   AP: Retorna dados (possivelmente   |
  |                   |       desatualizados) mas NAO falha  |
  |                   |       Ex: DynamoDB (eventually cons) |
  |                   |           Cassandra, DNS             |
  +---------------------------------------------------------+
```

**Exemplos AWS:**

| Servico | Escolha CAP | Por que? |
|---|---|---|
| DynamoDB (strongly consistent) | CP | Garante leitura mais recente, pode falhar em particao |
| DynamoDB (eventually consistent) | AP | Sempre responde, pode retornar dado stale |
| RDS Multi-AZ | CP | Failover automatico, mas pode ter downtime durante switch |
| ElastiCache (Redis Cluster) | AP | Sempre responde, replica pode estar atrasada |
| S3 | CP | Strong consistency desde Dez/2020 para todos os ops (PUT/GET/HEAD/LIST). 11 nines de durabilidade |
| Aurora Global DB | CP | Consistencia forte na regiao primaria |

---

### Teorema PACELC

O CAP so fala do que acontece DURANTE uma particao. E no dia-a-dia, quando
tudo esta funcionando? Entra o PACELC (Daniel Abadi, 2012).

**PACELC = se Partition, escolha A ou C; Else (senao), escolha L ou C**

```
                    +-------------------+
                    | Ha uma particao   |
                    | de rede?          |
                    +--------+----------+
                             |
                  +----------+----------+
                  |                     |
                 SIM                   NAO
                  |                     |
           +------+------+      +------+------+
           | Escolha:    |      | Escolha:    |
           |             |      |             |
           |  A ou C     |      |  L ou C     |
           |             |      |             |
           | (igual CAP) |      | Latencia ou |
           |             |      | Consistencia|
           +------+------+      +------+------+
                  |                     |
         +-------+-------+     +-------+-------+
         |               |     |               |
       PA/PC           PA/PC  EL/EC          EL/EC
    (part+avail)   (part+cons)  (else+lat)  (else+cons)
         |               |     |               |
         v               v     v               v

  Exemplos completos:

  +------------------+------------------------------------------+
  | Sistema          | Classificacao PACELC                     |
  +------------------+------------------------------------------+
  | DynamoDB (event) | PA / EL  (disponivel + baixa latencia)   |
  | DynamoDB (strong)| PC / EC  (consistente sempre)            |
  | Cassandra        | PA / EL  (otimizado para velocidade)     |
  | MongoDB          | PA / EC  (disponivel, mas consistente    |
  |                  |           no dia-a-dia)                   |
  | Aurora           | PC / EC  (consistencia acima de tudo)    |
  | Redis Cluster    | PA / EL  (cache = velocidade maxima)     |
  +------------------+------------------------------------------+
```

**Feynman diria:** *"O CAP te diz o que acontece quando o barco afunda.
O PACELC te diz como o barco navega no dia ensolarado tambem."*

---

### Diretrizes de System Design

Essas sao regras que os melhores engenheiros seguem. Nao sao leis da fisica,
mas ignora-las e pedir pra sofrer.

#### 1. Build Modularly (Construa Modularmente)

```
ERRADO: Monolito onde tudo depende de tudo
+----------------------------------------+
|  Auth + Pagamento + Email + Relatorio  |
|  + Notificacao + Upload + Analytics    |
|  TUDO NO MESMO DEPLOY                 |
+----------------------------------------+
Muda o email? Faz deploy de tudo. Quebrou pagamento? Tudo cai.

CERTO: Modulos com interfaces claras
+--------+  +----------+  +-------+
|  Auth  |->| Pagamento|->| Email |
+--------+  +----------+  +-------+
     |           |             |
     v           v             v
  (independentes, deploy separado, falha isolada)
```

#### 2. KISS (Keep It Simple, Stupid)

A solucao mais simples que resolve o problema e a melhor. Microservicos para
um CRUD de 3 telas? Nao.

```
Complexidade Necessaria:   BOA (resolver problemas reais)
Complexidade Acidental:    RUIM (resolver problemas que voce criou)

Regra: Se voce nao consegue explicar a arquitetura em 5 minutos
       no quadro branco, ela e complexa demais.
```

#### 3. Metrics Don't Lie (Metricas Nao Mentem)

Nunca tome decisoes de arquitetura baseado em "eu acho". Meça.

```
"Eu acho que o banco ta lento"     -> ERRADO
"O p99 de query subiu de 50ms      -> CERTO
 pra 800ms nas ultimas 2 horas"

Use: CloudWatch Metrics, X-Ray traces, Custom dashboards
```

#### 4. TINSTAAFL (There Is No Such Thing As A Free Lunch)

Ou, em bom portugues: **nao existe almoco gratis.**

Cada decisao tem um custo. Cache melhora latencia? Sim, mas agora voce tem
que lidar com invalidacao de cache (um dos 2 problemas mais dificeis da
computacao). Microservicos dao independencia? Sim, mas agora voce tem
comunicacao de rede, tracing distribuido, e 47 pipelines de CI/CD.

#### 5. It Always Depends (Sempre Depende)

A resposta certa para QUALQUER pergunta de System Design e: **depende.**

```
"Devo usar SQL ou NoSQL?"           -> Depende dos padroes de acesso.
"Devo usar Lambda ou ECS?"          -> Depende do workload.
"Devo usar SQS ou Kinesis?"         -> Depende se precisa de ordering.
"Devo usar microservicos?"          -> Depende do tamanho do time e dominio.

Nunca confie em quem te da uma resposta definitiva sem
perguntar sobre o contexto.
```

#### 6. Good Enough vs Ideal

Staff engineer nao ganha pontos por propor a arquitetura mais bonita.
Ganha pontos por propor a arquitetura certa para **este momento do negocio**.

Exemplo:

| Contexto | Solucao correta | Por que |
|---|---|---|
| Startup com 8 engenheiros, SLA 99.9%, prazo de 3 meses | Single region + Multi-AZ + servicos gerenciados | Entrega mais rapida, menor risco operacional |
| Empresa global com receita forte em multiplos continentes, RTO contratual baixo | Multi-region seletivo nos fluxos criticos | O custo maior se justifica pelo risco de negocio |

**Regra pratica:** nao pague o imposto de `active-active`, service mesh e 12 bancos diferentes antes de provar que o negocio precisa disso.

#### 7. Custo e Variavel de Arquitetura

Em entrevista de Staff, "custo importa" e insuficiente. Voce precisa explicar **onde** o dinheiro vai embora.

Perguntas obrigatorias:
- o maior custo esta em compute, storage, cache ou data transfer?
- multi-region aumenta custo em quanto, aproximadamente?
- este custo reduz risco real ou so deixa o diagrama sofisticado?
- quem opera essa complexidade depois?

Custos que candidatos ignoram com frequencia:
- trafego cross-region
- cache quente em varias regioes
- redundancia em standby
- observabilidade em alto volume
- on-call e tempo de investigacao

#### 8. Impacto Organizacional e Operacional

Arquitetura tambem e funcao do time:

| Realidade do time | Escolha mais sensata |
|---|---|
| Equipe pequena, on-call imaturo | Menos componentes, mais gerenciado |
| Time grande de plataforma | Pode justificar componentes especializados |
| Prazo curto | Solucao simples com caminho claro para evolucao |
| Dominio altamente regulado | Mais rigor em isolamento, auditoria e failover |

Se a equipe nao consegue operar o sistema as 3 da manha, a arquitetura esta acima da capacidade da organizacao.

#### 9. Evolucao por Fases: v1 -> v2 -> v3

Bom design nao e so "onde chegar", mas "como chegar sem reescrever tudo".

Exemplo de evolucao:

| Versao | Arquitetura | Gatilho para evoluir |
|---|---|---|
| v1 | Single region, DB principal, Redis, fila, CDN | PMF, carga moderada, time pequeno |
| v2 | Read replicas, isolamento de filas, melhores SLOs, warm standby regional | Crescimento de trafego, RTO mais exigente |
| v3 | Multi-region seletivo, ownership por dado, failover ensaiado | Receita global, compliance, custo de outage alto |

**Erro comum:** pular para v3 quando o negocio ainda esta em v1.

#### Dois Cenarios Onde a Melhor Solucao Tecnica Nao e a Correta

##### Cenario 1: Active-active cedo demais

Contexto:
- startup B2B
- 6 engenheiros
- clientes quase todos nos EUA
- SLA 99.9%
- runway curta

Solucao "tecnicamente impressionante":
- microservicos
- Kafka para tudo
- active-active multi-region
- bancos separados por servico

Por que esta errada:
- risco de entrega alto
- on-call dificil
- custo operacional e cognitivo excessivo
- quase nenhum ganho de negocio imediato

Solucao Staff-level:
- modular monolith ou poucos servicos
- single region + Multi-AZ
- Postgres gerenciado, Redis, fila
- observabilidade forte
- criterio explicito para evoluir

##### Cenario 2: Single region barato demais

Contexto:
- marketplace global com receita relevante na APAC
- parceiros exigem recuperacao rapida
- outage regional custa caro em reputacao e contrato

Solucao "mais barata":
- tudo numa regiao so

Por que esta errada:
- reduz custo de infra, mas aumenta risco comercial
- nao atende RTO/RPO real
- falha regional derruba receita e confianca

Solucao Staff-level:
- multi-region seletivo
- leituras e catalogo replicados globalmente
- caminho de pedido com estrategia de failover clara
- gasto maior apenas onde a indisponibilidade e economicamente inaceitavel

---

## Lab 5: O Teorema CAP na Pratica

**Objetivo:** Construir um key-value store distribuido com 3 nos, simular
particoes de rede, e OBSERVAR o CAP em acao.

### Opcao Go

Arquivos equivalentes:
- `../labs-golang/lab_05_cap_theorem.go`
- `../labs-golang/lab_05_cap_test.go`

```bash
cd treinamentos/system-design/labs-golang
go run lab_05_cap_theorem.go CP
go run lab_05_cap_test.go
```

### Arquitetura do Lab

```
                    +----------+
                    |  Cliente  |
                    +----+-----+
                         |
            +------------+------------+
            |            |            |
       +----v----+  +----v----+  +----v----+
       |  No 1   |  |  No 2   |  |  No 3   |
       | (porta  |  | (porta  |  | (porta  |
       |  8001)  |  |  8002)  |  |  8003)  |
       +----+----+  +----+----+  +----+----+
            |            |            |
            +-----SYNC---+----SYNC----+
            (replicacao entre nos)

    Particao simulada: bloquear comunicacao entre nos
    usando uma flag que impede a replicacao.
```

### Implementacao Completa

```python
# arquivo: labs/lab_05_cap_theorem.py
"""
LAB 5: Teorema CAP na Pratica
==============================
Um key-value store distribuido com 3 nos que demonstra
o teorema CAP quando uma particao de rede acontece.

Voce vai ver COM SEUS PROPRIOS OLHOS:
- Modo CP: rejeita escritas quando nao consegue replicar (consistente, mas indisponivel)
- Modo AP: aceita escritas mesmo sem replicar (disponivel, mas inconsistente)

Requisitos:
    pip install fastapi uvicorn httpx
"""

from fastapi import FastAPI, HTTPException
from pydantic import BaseModel
import httpx
import asyncio
import time
import statistics
import random
from typing import Optional
from collections import defaultdict
import threading
import uvicorn
import sys
import json


# =============================================================
# CONFIGURACAO DO CLUSTER
# =============================================================

class NodeConfig:
    """Configuracao de um no do cluster."""
    def __init__(self, node_id: int, port: int, peers: list[tuple[int, int]]):
        self.node_id = node_id
        self.port = port
        self.peers = peers  # lista de (node_id, porta)


# =============================================================
# KEY-VALUE STORE DISTRIBUIDO
# =============================================================

class DistributedKVStore:
    """
    Key-Value Store distribuido que demonstra o teorema CAP.

    Dois modos de operacao:
    - CP (Consistent + Partition-tolerant): rejeita escrita se nao
      consegue replicar para a maioria dos nos
    - AP (Available + Partition-tolerant): aceita escrita mesmo sem
      conseguir replicar, resultando em inconsistencia temporaria
    """

    def __init__(self, config: NodeConfig, mode: str = "CP"):
        self.config = config
        self.mode = mode  # "CP" ou "AP"
        self.data: dict[str, dict] = {}
        self.version_clock: dict[str, int] = defaultdict(int)

        # Simulacao de particao de rede
        self.blocked_peers: set[int] = set()

        # Metricas
        self.metrics = {
            "writes_total": 0,
            "writes_success": 0,
            "writes_failed": 0,
            "reads_total": 0,
            "reads_consistent": 0,
            "reads_stale": 0,
            "replication_success": 0,
            "replication_failed": 0,
            "latencies": [],
        }

    def block_peer(self, peer_id: int):
        """Simula particao de rede: bloqueia comunicacao com um peer."""
        self.blocked_peers.add(peer_id)
        print(f"[NO {self.config.node_id}] PARTICAO: comunicacao com No {peer_id} BLOQUEADA")

    def unblock_peer(self, peer_id: int):
        """Remove particao de rede simulada."""
        self.blocked_peers.discard(peer_id)
        print(f"[NO {self.config.node_id}] RECUPERACAO: comunicacao com No {peer_id} RESTAURADA")

    def unblock_all(self):
        """Remove todas as particoes."""
        self.blocked_peers.clear()
        print(f"[NO {self.config.node_id}] TODAS as particoes removidas")

    async def put(self, key: str, value: str) -> dict:
        """
        Escreve um valor.
        - Modo CP: so confirma se conseguiu replicar para maioria
        - Modo AP: confirma sempre, replica em background
        """
        start_time = time.time()
        self.metrics["writes_total"] += 1

        # Incrementa version clock
        self.version_clock[key] += 1
        version = self.version_clock[key]

        entry = {
            "value": value,
            "version": version,
            "timestamp": time.time(),
            "origin_node": self.config.node_id,
        }

        if self.mode == "CP":
            result = await self._put_cp(key, entry)
        else:
            result = await self._put_ap(key, entry)

        latency = (time.time() - start_time) * 1000  # em ms
        self.metrics["latencies"].append(latency)
        return result

    async def _put_cp(self, key: str, entry: dict) -> dict:
        """
        Modo CP: Consistency + Partition tolerance.
        Requer que a MAIORIA dos nos confirme antes de retornar sucesso.
        Se nao conseguir -> REJEITA a escrita (perde disponibilidade).
        """
        # Salva localmente
        self.data[key] = entry

        # Tenta replicar para os peers
        total_nodes = len(self.config.peers) + 1  # peers + eu
        quorum = (total_nodes // 2) + 1  # maioria
        acks = 1  # eu mesmo ja confirmei

        for peer_id, peer_port in self.config.peers:
            if peer_id in self.blocked_peers:
                print(f"[NO {self.config.node_id}] CP: No {peer_id} BLOQUEADO (particao)")
                self.metrics["replication_failed"] += 1
                continue

            try:
                async with httpx.AsyncClient(timeout=2.0) as client:
                    resp = await client.post(
                        f"http://localhost:{peer_port}/internal/replicate",
                        json={"key": key, "entry": entry}
                    )
                    if resp.status_code == 200:
                        acks += 1
                        self.metrics["replication_success"] += 1
            except Exception as e:
                print(f"[NO {self.config.node_id}] CP: Falha ao replicar para No {peer_id}: {e}")
                self.metrics["replication_failed"] += 1

        if acks >= quorum:
            self.metrics["writes_success"] += 1
            return {
                "status": "ok",
                "mode": "CP",
                "key": key,
                "version": entry["version"],
                "acks": acks,
                "quorum": quorum,
                "message": f"Escrita confirmada por {acks}/{total_nodes} nos (quorum={quorum})"
            }
        else:
            # Rollback local (nao atingiu quorum)
            del self.data[key]
            self.version_clock[key] -= 1
            self.metrics["writes_failed"] += 1
            raise HTTPException(
                status_code=503,
                detail={
                    "status": "error",
                    "mode": "CP",
                    "key": key,
                    "acks": acks,
                    "quorum": quorum,
                    "message": f"ESCRITA REJEITADA: apenas {acks}/{total_nodes} nos confirmaram "
                               f"(necessario {quorum}). Consistencia > Disponibilidade."
                }
            )

    async def _put_ap(self, key: str, entry: dict) -> dict:
        """
        Modo AP: Availability + Partition tolerance.
        SEMPRE aceita a escrita localmente. Tenta replicar, mas nao exige.
        Se nao conseguir replicar -> dados ficam INCONSISTENTES entre nos.
        """
        # Salva localmente SEMPRE
        self.data[key] = entry
        self.metrics["writes_success"] += 1

        # Tenta replicar (best effort)
        replicated_to = []
        for peer_id, peer_port in self.config.peers:
            if peer_id in self.blocked_peers:
                print(f"[NO {self.config.node_id}] AP: No {peer_id} BLOQUEADO, "
                      f"dado ficara INCONSISTENTE")
                self.metrics["replication_failed"] += 1
                continue

            try:
                async with httpx.AsyncClient(timeout=2.0) as client:
                    resp = await client.post(
                        f"http://localhost:{peer_port}/internal/replicate",
                        json={"key": key, "entry": entry}
                    )
                    if resp.status_code == 200:
                        replicated_to.append(peer_id)
                        self.metrics["replication_success"] += 1
            except Exception:
                self.metrics["replication_failed"] += 1

        return {
            "status": "ok",
            "mode": "AP",
            "key": key,
            "version": entry["version"],
            "replicated_to": replicated_to,
            "warning": "Dado aceito localmente. Pode estar INCONSISTENTE em outros nos."
                       if len(replicated_to) < len(self.config.peers) else None,
            "message": f"Escrita aceita! Replicada para {len(replicated_to)}/{len(self.config.peers)} peers."
        }

    def get(self, key: str) -> dict:
        """Le um valor do store local."""
        self.metrics["reads_total"] += 1

        if key not in self.data:
            raise HTTPException(status_code=404, detail=f"Chave '{key}' nao encontrada")

        entry = self.data[key]
        return {
            "key": key,
            "value": entry["value"],
            "version": entry["version"],
            "origin_node": entry["origin_node"],
            "served_by": self.config.node_id,
            "mode": self.mode,
        }

    def replicate(self, key: str, entry: dict):
        """Recebe replicacao de outro no."""
        current = self.data.get(key)

        # Last-write-wins baseado em version
        if current is None or entry["version"] > current["version"]:
            self.data[key] = entry
            return True
        return False

    def get_percentiles(self) -> dict:
        """Calcula percentis de latencia."""
        lats = sorted(self.metrics["latencies"])
        if not lats:
            return {"p50": 0, "p90": 0, "p95": 0, "p99": 0}

        def percentile(data, p):
            k = (len(data) - 1) * (p / 100)
            f = int(k)
            c = f + 1 if f + 1 < len(data) else f
            d = k - f
            return data[f] + d * (data[c] - data[f])

        return {
            "p50": round(percentile(lats, 50), 2),
            "p90": round(percentile(lats, 90), 2),
            "p95": round(percentile(lats, 95), 2),
            "p99": round(percentile(lats, 99), 2),
            "min": round(min(lats), 2),
            "max": round(max(lats), 2),
            "count": len(lats),
        }


# =============================================================
# API REST PARA CADA NO
# =============================================================

def create_node_app(config: NodeConfig, mode: str = "CP") -> FastAPI:
    """Cria a aplicacao FastAPI para um no do cluster."""

    app = FastAPI(title=f"KV Store - No {config.node_id} ({mode})")
    store = DistributedKVStore(config, mode)

    class PutRequest(BaseModel):
        value: str

    class ReplicateRequest(BaseModel):
        key: str
        entry: dict

    @app.post("/kv/{key}")
    async def put_value(key: str, req: PutRequest):
        """Escreve um valor no store distribuido."""
        return await store.put(key, req.value)

    @app.get("/kv/{key}")
    def get_value(key: str):
        """Le um valor do store local."""
        return store.get(key)

    @app.get("/kv")
    def list_all():
        """Lista todos os dados locais."""
        return {
            "node_id": config.node_id,
            "mode": mode,
            "data": {
                k: {"value": v["value"], "version": v["version"]}
                for k, v in store.data.items()
            }
        }

    @app.post("/internal/replicate")
    def receive_replication(req: ReplicateRequest):
        """Endpoint interno para receber replicacoes."""
        success = store.replicate(req.key, req.entry)
        return {"replicated": success}

    # ---- Controle de particao (simulacao) ----

    @app.post("/partition/block/{peer_id}")
    def block_peer(peer_id: int):
        """Simula particao de rede com um peer."""
        store.block_peer(peer_id)
        return {"status": f"No {peer_id} BLOQUEADO para No {config.node_id}"}

    @app.post("/partition/unblock/{peer_id}")
    def unblock_peer(peer_id: int):
        """Remove particao simulada."""
        store.unblock_peer(peer_id)
        return {"status": f"No {peer_id} DESBLOQUEADO para No {config.node_id}"}

    @app.post("/partition/unblock-all")
    def unblock_all():
        """Remove todas as particoes."""
        store.unblock_all()
        return {"status": "Todas as particoes removidas"}

    # ---- Metricas ----

    @app.get("/metrics")
    def get_metrics():
        """Retorna metricas do no."""
        return {
            "node_id": config.node_id,
            "mode": mode,
            "metrics": {
                "writes_total": store.metrics["writes_total"],
                "writes_success": store.metrics["writes_success"],
                "writes_failed": store.metrics["writes_failed"],
                "reads_total": store.metrics["reads_total"],
                "replication_success": store.metrics["replication_success"],
                "replication_failed": store.metrics["replication_failed"],
            },
            "latency_percentiles_ms": store.get_percentiles(),
        }

    @app.post("/mode/{new_mode}")
    def change_mode(new_mode: str):
        """Muda o modo entre CP e AP em runtime."""
        if new_mode not in ("CP", "AP"):
            raise HTTPException(status_code=400, detail="Modo deve ser CP ou AP")
        store.mode = new_mode
        return {"status": f"Modo alterado para {new_mode}", "node_id": config.node_id}

    return app


# =============================================================
# INICIALIZACAO DO CLUSTER (3 NOS)
# =============================================================

def start_cluster(mode: str = "CP"):
    """
    Inicia um cluster com 3 nos nas portas 8001, 8002, 8003.
    """
    nodes = [
        NodeConfig(1, 8001, [(2, 8002), (3, 8003)]),
        NodeConfig(2, 8002, [(1, 8001), (3, 8003)]),
        NodeConfig(3, 8003, [(1, 8001), (2, 8002)]),
    ]

    threads = []
    for node_config in nodes:
        app = create_node_app(node_config, mode)

        def run_node(a=app, p=node_config.port):
            uvicorn.run(a, host="0.0.0.0", port=p, log_level="warning")

        t = threading.Thread(target=run_node, daemon=True)
        t.start()
        threads.append(t)
        print(f"[CLUSTER] No {node_config.node_id} iniciado na porta {node_config.port} (modo {mode})")

    return threads


if __name__ == "__main__":
    mode = sys.argv[1].upper() if len(sys.argv) > 1 else "CP"
    print(f"\n{'='*60}")
    print(f"  CLUSTER KEY-VALUE STORE - MODO {mode}")
    print(f"  3 nos: http://localhost:8001, :8002, :8003")
    print(f"{'='*60}\n")

    threads = start_cluster(mode)

    # Mantém o processo principal rodando
    try:
        while True:
            time.sleep(1)
    except KeyboardInterrupt:
        print("\n[CLUSTER] Encerrando...")
```

### Script de Teste: Observando o CAP em Acao

```python
# arquivo: labs/lab_05_cap_test.py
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
```

### Como Rodar o Lab

```bash
# Instalar dependencias
pip install fastapi uvicorn httpx pydantic

# Terminal 1: Iniciar o cluster (modo CP)
python labs/lab_05_cap_theorem.py CP

# Terminal 2: Rodar os testes
python labs/lab_05_cap_test.py

# Para testar modo AP, reinicie o cluster:
python labs/lab_05_cap_theorem.py AP
```

### Resultado Esperado

```
==========================================================
  CENARIO 2: Modo CP - Particao de Rede
==========================================================

[2] Tentando escrever 'usuario:2' = 'Bob' no No 1 (isolado)...
    Resultado: {
      "status": "error",
      "mode": "CP",
      "acks": 1,
      "quorum": 2,
      "message": "ESCRITA REJEITADA: apenas 1/3 nos confirmaram (necessario 2)"
    }

==========================================================
  CENARIO 3: Modo AP - Particao de Rede
==========================================================

[4] Lendo 'config:tema' de todos os nos...
    No 1: valor='escuro'  versao=1
    No 2: valor='claro'   versao=1
    No 3: valor='claro'   versao=1

    MODO AP: INCONSISTENCIA! No 1 tem 'escuro', Nos 2 e 3 tem 'claro'.
```

---

## Desafio 5: Matriz de Trade-offs

> **Missao:** Pegue um sistema existente (por exemplo, um encurtador de URLs como
> o bit.ly) e documente TODOS os trade-offs. Para cada decisao, explique o que voce
> ganha e o que voce perde. Crie uma matriz de decisao.

### Template: Matriz de Trade-offs

```
+---------------------------------------------------------------------+
|                 MATRIZ DE TRADE-OFFS: URL SHORTENER                 |
+---------------------------------------------------------------------+

Decisao 1: Banco de Dados
+-----------------+---------------------+---------------------+
| Opcao           | Ganha               | Perde               |
+-----------------+---------------------+---------------------+
| DynamoDB        | Latencia <10ms      | Queries flexiveis   |
|                 | Escala automatica   | Custo se mal config.|
|                 | Sem admin de banco  | Vendor lock-in      |
+-----------------+---------------------+---------------------+
| PostgreSQL(RDS) | Queries SQL ricas   | Escala manual       |
|                 | Sem lock-in         | Latencia maior      |
|                 | ACID completo       | Precisa de DBA      |
+-----------------+---------------------+---------------------+
| Decisao final:  DynamoDB                                    |
| Justificativa:  Padrao de acesso simples (key->value).      |
|                 Latencia e prioridade.                       |
+-----------------+-------------------------------------------+

Decisao 2: Geracao de ID curto
+-----------------+---------------------+---------------------+
| Opcao           | Ganha               | Perde               |
+-----------------+---------------------+---------------------+
| Hash (MD5/SHA)  | Determinisico       | Colisoes possiveis  |
|                 | Sem coordenacao     | URL mais longo      |
+-----------------+---------------------+---------------------+
| Contador seq.   | Sem colisao         | Single point of     |
|                 | Mais curto          | failure, gargalo    |
+-----------------+---------------------+---------------------+
| Snowflake ID    | Distribuido         | Mais complexo       |
|                 | Ordenavel           | Mais longo          |
+-----------------+---------------------+---------------------+
| Decisao final:  Base62 encode de Snowflake ID               |
| Justificativa:  Distribuido + curto o suficiente.            |
+-----------------+-------------------------------------------+

Decisao 3: Cache
+-----------------+---------------------+---------------------+
| Opcao           | Ganha               | Perde               |
+-----------------+---------------------+---------------------+
| Sem cache       | Simplicidade        | Latencia alta       |
|                 | Consistencia sempre | Mais carga no DB    |
+-----------------+---------------------+---------------------+
| Redis cache     | Latencia <1ms       | Consistencia event. |
|                 | Menos carga no DB   | Mais um componente  |
|                 |                     | Invalidacao cache   |
+-----------------+---------------------+---------------------+
| CloudFront CDN  | Cache global        | TTL fixo            |
|                 | Proximo do usuario  | Custo de invalidacao|
+-----------------+---------------------+---------------------+
| Decisao final:  Redis + CloudFront (dois niveis de cache)    |
| Justificativa:  URLs curtas sao lidas 100x mais que escritas.|
|                 Read-heavy = cache agressivo.                |
+-----------------+-------------------------------------------+

Decisao 4: Consistencia da Leitura
+-----------------+---------------------+---------------------+
| Opcao           | Ganha               | Perde               |
+-----------------+---------------------+---------------------+
| Strongly cons.  | Leitura sempre      | Latencia maior      |
|                 | atualizada          | Menos throughput    |
+-----------------+---------------------+---------------------+
| Eventually cons.| Latencia minima     | Pode retornar stale |
|                 | Throughput alto     | (URL antiga)        |
+-----------------+---------------------+---------------------+
| Decisao final:  Eventually consistent                        |
| Justificativa:  Se a URL demora 500ms pra propagar, ninguem  |
|                 percebe. Trade-off aceitavel.                |
+-----------------+-------------------------------------------+

Decisao 5: Disponibilidade vs Custo
+-----------------+---------------------+---------------------+
| Opcao           | Ganha               | Perde               |
+-----------------+---------------------+---------------------+
| Single region   | Custo baixo         | Se a regiao cai,    |
|                 | Simples             | tudo cai            |
+-----------------+---------------------+---------------------+
| Multi region    | 99.99% uptime       | Custo 3x maior      |
|                 | Baixa latencia      | Complexidade alta   |
|                 | global              | Sincronizacao       |
+-----------------+---------------------+---------------------+
| Decisao final:  Multi-region (DynamoDB Global Tables)        |
| Justificativa:  URL shortener com 99.9% uptime nao serve.   |
|                 Se o link nao resolve, o usuario perde       |
|                 confianca.                                   |
+-----------------+-------------------------------------------+
```

### Exercicio

Repita a matriz acima para UM dos seguintes sistemas:
1. Sistema de notificacoes push (tipo Firebase)
2. Feed de rede social (tipo Twitter/X)
3. Sistema de chat em tempo real (tipo Slack)
4. Plataforma de streaming de video (tipo Netflix)

Para CADA decisao de design, preencha:
- As opcoes consideradas
- O que ganha com cada opcao
- O que perde com cada opcao
- A decisao final e justificativa

---

## Reflexao da Fase 5

Antes de seguir, responda em **uma frase**:

> "O que o teorema CAP realmente diz? (Dica: nao e o que a maioria pensa)"

Se voce respondeu algo como *"O CAP diz que, durante uma particao de rede (que e
inevitavel), voce deve escolher entre consistencia e disponibilidade - mas no
dia-a-dia sem particao, voce pode ter ambos"*, voce internalizou o conceito.

A maioria das pessoas acha que CAP significa "escolha 2 de 3". Na verdade, P nao
e opcional (redes falham), entao a escolha real e **C ou A durante uma falha de rede**.
E mais: essa escolha pode ser diferente POR OPERACAO, nao precisa ser global pro
sistema inteiro.

---

## Conexao com o Livro

| Topico desta fase | Referencia no livro |
|---|---|
| Falacias da computacao distribuida | Cap. 1 - Fallacies of distributed computing, p. 20-22 |
| Trade-offs em system design | Cap. 1 - Trade-offs, p. 22-26 |
| Guidelines de design | Cap. 1 - System Design Guidelines, p. 27-30 |

---

**Anterior:** [Fase 4 - O Crescimento](../fase-04-o-crescimento/README.md) - Escalabilidade: vertical, horizontal e alem

**Proximo:** [Fase 6 - O Acelerador](../fase-06-o-acelerador/README.md) - Performance: cache, CDN e otimizacao

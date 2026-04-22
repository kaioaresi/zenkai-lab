# System Design on AWS: De Zero a Arquiteto de Sistemas Distribuidos

> *"O que eu nao consigo criar, eu nao entendo."* - Richard Feynman

**Baseado no livro:**
- *System Design on AWS: Building and Scaling Enterprise Solutions* - Jayanth Kumar & Mandeep Singh (O'Reilly, 2025)

---

## A Filosofia deste Curso

Imagine que voce quer construir uma casa. Voce nao comeca pelo telhado -- comeca pelo alicerce.
Mas e se eu te dissesse que a MAIORIA dos engenheiros comeca pelo telhado? Eles querem logo
colocar o sistema no ar, sem pensar na fundacao.

Este curso segue o caminho do Feynman: **entenda os principios fundamentais tao profundamente
que voce consiga explicar para uma crianca de 12 anos.** Depois, construa. Depois, quebre.
Depois, reconstrua melhor.

**30% teoria. 70% pratica. 100% hands-on na AWS.**

Cada fase comeca com uma **pergunta que voce NAO sabe responder**, passa por uma **analogia
do mundo real**, e termina com voce **construindo infraestrutura real na AWS**.

Este nao e um curso de definicoes. Toda resposta precisa virar uma decisao arquitetural:
contexto real, numeros aproximados, restricoes, alternativa rejeitada e trade-off explicito.
Resposta sem decisao e considerada incompleta.

---

## Mapa da Jornada

![Mapa visual da jornada do treinamento](assets/diagrams/course-map.svg)

```
    FASE 0                FASE 1              FASE 2
 Fundamentos           Comunicacao        Consistencia e
 dos 7 Pilares         entre sistemas      Modelagem
     |                    |                    |
     v                    v                    v
 [Pilares]        [Async correto]    [Dados corretos]
     |                    |                    |
     +--------------------+--------------------+
                          | 
                    VOCE ESTA AQUI:
                  Entende os fundamentos
                          |
     +--------------------+--------------------+
     |                    |                    |
     v                    v                    v
    FASE 3              FASE 4              FASE 5
 Disponibilidade,     Escalabilidade      Trade-offs e
 Confiabilidade       e crescimento       Manutenibilidade
 e Falhas
     |                    |                    |
     +--------------------+--------------------+
                          |
                    VOCE ESTA AQUI:
                  Sabe projetar sistemas
                          |
     +--------------------+--------------------+
     |                    |                    |
     v                    v                    v
    FASE 6              FASE 7              FASE 8
 Performance         Distribuicao       Seguranca e
 e Cache             Global             Fronteiras
     |                    |                    |
     +--------------------+--------------------+
                          |
                       FASE 9
              Observabilidade e Operacao
                          |
                    DESAFIO FINAL
                    "O Arquiteto"
                  Projete um sistema
                  completo na AWS
```

---

## Alinhamento com os 7 Pilares

A nomenclatura das fases segue a estrutura de conceitos do material de referencia em
`~/Documentos/livros/livros/system-design-e-arquitetura`, especialmente
*System Design on AWS*, que organiza os fundamentos em comunicacao, consistencia,
disponibilidade, confiabilidade, escalabilidade, manutenibilidade e tolerancia a falhas.

| Pilar | Onde aparece no curso |
|---|---|
| Comunicacao | [Fase 1 - Comunicacao](./fase-01-comunicacao/README.md) |
| Consistencia | [Fase 2 - Consistencia e Modelagem de Dados](./fase-02-consistencia/README.md) |
| Disponibilidade | [Fase 3 - Disponibilidade, Confiabilidade e Tolerancia a Falhas](./fase-03-disponibilidade-confiabilidade-tolerancia-falhas/README.md) |
| Confiabilidade | [Fase 3 - Disponibilidade, Confiabilidade e Tolerancia a Falhas](./fase-03-disponibilidade-confiabilidade-tolerancia-falhas/README.md) |
| Escalabilidade | [Fase 4 - Escalabilidade](./fase-04-escalabilidade/README.md) |
| Manutenibilidade | [Fase 5 - Trade-offs e Manutenibilidade](./fase-05-trade-offs-manutenibilidade/README.md) e [Fase 9 - Observabilidade e Operacao](./fase-09-observabilidade-operacao/README.md) |
| Tolerancia a Falhas | [Fase 3 - Disponibilidade, Confiabilidade e Tolerancia a Falhas](./fase-03-disponibilidade-confiabilidade-tolerancia-falhas/README.md) |

As fases 6, 7 e 8 aprofundam estrategias de producao que atravessam os pilares:
performance/cache, distribuicao global e seguranca nas fronteiras de confianca.

## Como Evitar Redundancia no Estudo

Alguns conceitos aparecem mais de uma vez porque sistemas reais tambem misturam esses temas.
A regra do curso e: **a primeira aparicao define o vocabulario; a fase dedicada aprofunda a operacao**.

| Conceito | Introducao | Aprofundamento | Uso pratico |
|---|---|---|---|
| SLI, SLO, SLA e error budget | Fase 0 | Fase 9 | Alertas, dashboards, incident response |
| CAP | Fase 0 | Fase 2 | Consistencia, quorum, replication lag |
| PACELC | - | Fase 5 | Defesa de trade-offs em design review/entrevista |
| Circuit breaker e bulkhead | Fase 1 | Fase 3 | Contencao de falhas e blast radius |
| Back-of-envelope estimation | Fase 0 | Fase 5 e Guia Staff | Estimativas para escolher arquitetura |
| Cache e hierarquia de memoria | Fase 0 | Fase 6 | Hit ratio, TTL, invalidacao e Redis/Memcached |
| CDN, edge cache e rate limiting | Fase 7 | Fase 8 | Protecao de borda e fronteiras de confianca |
| Logs, metricas e traces | Fase 0 | Fase 9 | Operacao continua e diagnostico |

---

## Estrutura de Cada Fase

| Componente | Tempo | Descricao |
|---|---|---|
| Pergunta Gatilho | 2 min | Uma pergunta que voce NAO consegue responder ainda |
| Analogia Feynman | 5 min | O conceito explicado como se fosse para uma crianca |
| Conceito Core (30%) | 15 min | A teoria minima necessaria |
| Lab Guiado (40%) | 30 min | Construa algo funcional com objetivo, hipotese, metricas e conclusao |
| Desafio Guiado (20%) | 20 min | Resolva um problema novo usando evidencias, numeros e trade-offs |
| Resposta de Entrevista (10%) | 5 min | Explique a decisao em 20-40 segundos |

## Padrao Obrigatorio: Labs e Exercicios Guiados

Labs e exercicios nao sao tarefas soltas. Cada lab e cada desafio deve guiar raciocinio
arquitetural, nao apenas execucao de comandos.

Todo lab deve declarar:

- objetivo arquitetural
- cenario real usado como referencia
- hipotese antes da execucao
- comandos minimos para reproduzir
- metricas esperadas e metricas coletadas
- gargalo ou falha provavel
- conclusao em formato de trade-off

Todo exercicio/desafio deve exigir:

- escala aproximada: usuarios, QPS, volume de dados, latencia alvo ou RTO/RPO
- restricao dominante: latencia, consistencia, disponibilidade, custo, seguranca ou operacao
- decisao arquitetural principal
- alternativa rejeitada e motivo
- trade-off no formato: `Estou aceitando [custo] em troca de [beneficio]`
- uma fala final de entrevista com 20-40 segundos

Se a resposta nao tiver numeros, contexto real e decisao, ela ainda esta no nivel conceitual.

## Padrao de Resposta Entrevista-Ready

Use este checklist no final de cada fase:

| Item | Pergunta de controle |
|---|---|
| Contexto | Qual sistema real estou projetando ou diagnosticando? |
| Escala | Qual ordem de grandeza guia a decisao? |
| Restricao | O que manda mais: latencia, consistencia, disponibilidade, custo ou seguranca? |
| Decisao | O que eu escolheria agora? |
| Nao decisao | O que eu evitaria agora? |
| Trade-off | Estou aceitando qual custo em troca de qual beneficio? |
| Falha provavel | Onde isso quebra primeiro? |
| Observabilidade | Qual metrica prova que a decisao funcionou? |

Resposta boa nao lista ferramentas. Resposta boa conecta problema, escala, escolha e risco.

---

## Quick Start

```bash
# 1. Clone e entre no diretorio
cd treinamentos/system-design

# 2. Verifique seu ambiente e instale dependencias
chmod +x setup.sh && ./setup.sh

# 3. Comece pela Fase 0
# Abra fase-00-fundamentos-7-pilares/README.md e siga as instrucoes

# 4. Opcional: rode a trilha Go
cd labs-golang
go run ./lab_00_monolito
```

---

## Pre-requisitos

- **Python 3.10+** (obrigatorio para a trilha original dos labs)
- **Go 1.26+** (opcional, para a trilha equivalente em `labs-golang/`)
- **Docker + Docker Compose** (obrigatorio a partir da Fase 4)
- **Conta AWS Free Tier** (opcional - pode usar LocalStack para 90% dos labs)
- **AWS CLI** (necessario para desafios com LocalStack/AWS)
- Conhecimento basico de redes (IP, HTTP, DNS)
- Curiosidade > Medo de errar

> **Nota:** Este material usa ASCII puro (sem acentos) intencionalmente para
> compatibilidade maxima com terminais, editores e ambientes variados.

---

## Stack Tecnologico

| Ferramenta | Para que | Obrigatorio? |
|---|---|---|
| Python 3.10+ | Trilha original dos labs | Sim |
| Go 1.26+ | Trilha alternativa dos labs | Opcional |
| Docker + Compose | Containerizacao (Fase 4+) | Sim |
| Redis | Cache distribuido (Fase 6+) | Via Docker |
| Nginx | Load balancer (Fase 4+) | Via Docker |
| LocalStack | Simulacao AWS local (Desafios) | Recomendado |
| AWS CLI | Interacao com AWS/LocalStack | Recomendado |
| Terraform | Infra como codigo (Desafios) | Opcional |

---

## Trilhas de Codigo

O curso continua com a trilha principal em Python, mas agora os artefatos de codigo tambem
tem equivalentes em Go em [`./labs-golang/`](./labs-golang/README.md).

| Trilha | Onde esta | Quando usar |
|---|---|---|
| Python | [`./labs/`](./labs/) | Seguir o material exatamente como escrito hoje |
| Go | [`./labs-golang/`](./labs-golang/README.md) | Repetir os mesmos conceitos usando a stack Go |

---

## Fases do Curso

### Ato 1: Os Fundamentos (Fases 0-2)
*De "o que e System Design?" ate "eu entendo como modelar dados e consistencia"*

- [Fase 0 - Fundamentos dos 7 Pilares](./fase-00-fundamentos-7-pilares/README.md) - O que diabos e System Design e por que eu deveria me importar?
- [Desafio 00 - Diagnostico da Pizzaria Monolito](./exercicios/desafio_00_diagnostico.md) - Diagnostique gargalo, disponibilidade e primeira evolucao arquitetural
- [Fase 1 - Comunicacao](./fase-01-comunicacao/README.md) - Como sistemas falam entre si sem se perder, duplicar ou afogar consumidores
- [Fase 2 - Consistencia e Modelagem de Dados](./fase-02-consistencia/README.md) - Consistencia, transacoes, access patterns, indices e particionamento

### Ato 2: A Arquitetura (Fases 3-5)
*De "entendo os conceitos" ate "sei projetar sistemas resilientes"*

- [Fase 3 - Disponibilidade, Confiabilidade e Tolerancia a Falhas](./fase-03-disponibilidade-confiabilidade-tolerancia-falhas/README.md) - Disponibilidade, confiabilidade e tolerancia a falhas
- [Fase 4 - Escalabilidade](./fase-04-escalabilidade/README.md) - Escalabilidade: quando seu sistema precisa crescer
- [Fase 5 - Trade-offs e Manutenibilidade](./fase-05-trade-offs-manutenibilidade/README.md) - Trade-offs, falacias e as regras do jogo

### Ato 3: A Performance (Fases 6-7)
*De "sistema funcional" ate "sistema rapido e global"*

- [Fase 6 - Performance e Cache](./fase-06-performance-cache/README.md) - Caching: a arte de lembrar para nao perguntar de novo
- [Fase 7 - Distribuicao Global](./fase-07-distribuicao-global/README.md) - CDNs, Redis, Memcached e o mundo real

### Ato 4: Seguranca e Fronteiras (Fase 8)
*De "sistema rapido" ate "sistema confiavel e defensavel em producao"*

- [Fase 8 - Seguranca e Fronteiras de Confianca](./fase-08-seguranca-fronteiras-confianca/README.md) - Seguranca arquitetural: auth, authz, rate limiting e multi-tenancy

### Ato 5: A Operacao (Fase 9)
*De "sistema no ar" ate "sistema observavel e operavel"*

- [Fase 9 - Observabilidade e Operacao](./fase-09-observabilidade-operacao/README.md) - Logs, metrics, traces, SLOs e resposta a incidentes

### Guia de Entrevista

- [Guia de Entrevista Staff](./guia-entrevista-staff/README.md) - Estrutura de resposta, estimativas, defesa de trade-offs e postura de Staff
- [Referencias do Curso](./REFERENCIAS.md) - Siglas e caminhos locais dos PDFs usados nos aprofundamentos

### Trilha Staff+ de Review Arquitetural

Depois das fases principais, refaca os desafios como revisao de arquitetura existente:

- **Architecture Review:** identifique gargalo, SPOF, acoplamento e decisao fraca.
- **Design Critique:** critique uma proposta que usa ferramenta demais para problema pequeno.
- **Incident Review:** explique degradacao usando metricas, logs, traces e linha do tempo.
- **Migration Plan:** proponha evolucao incremental sem big bang rewrite.
- **Cost/Latency Review:** defenda onde gastar mais e onde simplificar.
- **Scaling Bottleneck Review:** mostre qual componente quebra primeiro e qual metrica confirma.

Formato obrigatorio da revisao:

```text
Contexto:
Escala:
Restricao dominante:
Problema principal:
Decisao recomendada:
Alternativa rejeitada:
Trade-off: Estou aceitando [custo] em troca de [beneficio].
Primeira metrica para validar:
Risco que permanece:
```

### O Grande Desafio
- [Desafio Final - O Arquiteto](./desafio-final/README.md) - Projete e implemente um sistema completo na AWS

---

## Cobertura Reforcada

Os topicos abaixo foram incorporados ao roteiro para fechar lacunas comuns em entrevistas e arquitetura de producao:

| Topico | Onde estudar |
|---|---|
| Protocolos de rede, TCP/UDP, TLS, DNS, MTU e diagnostico de latencia | [Fase 0](./fase-00-fundamentos-7-pilares/README.md) |
| Load balancers L4/L7, reverse proxies, algoritmos de balanceamento e sticky sessions | [Fase 0](./fase-00-fundamentos-7-pilares/README.md) |
| API Gateway, BFF, RPC, modular monolith vs microservicos e Event Sourcing | [Fase 1](./fase-01-comunicacao/README.md) |
| RAID, IOPS, throughput, latencia de disco e write penalty | [Fase 2](./fase-02-consistencia/README.md) |
| Scale Cube, teoria das filas, Little's Law e governanca de feature flags | [Fase 4](./fase-04-escalabilidade/README.md) |
| Cases de core banking, votacao em massa, notificacoes omnichannel e e-commerce com Saga | [Fase 5](./fase-05-trade-offs-manutenibilidade/README.md) |
| Service mesh, data plane, control plane, mTLS e traffic shifting | [Fase 8](./fase-08-seguranca-fronteiras-confianca/README.md) |
| Testes de carga, estresse, spike e soak | [Fase 9](./fase-09-observabilidade-operacao/README.md) |

---

## Desafio Final: "O E-Commerce que Escala"

Ao final do curso, voce tera projetado e implementado um **sistema de e-commerce** na AWS que inclui:

- Arquitetura de microsservicos com comunicacao sync e async
- Semantica assincrona robusta com idempotencia, DLQ e backpressure
- Banco de dados com replicacao e consistencia eventual
- Modelagem de dados guiada por access patterns, indices e particionamento
- Load balancer com health checks e failover automatico
- Auto-scaling baseado em metricas reais
- Camada de cache com Redis (ElastiCache)
- CDN com CloudFront para assets estaticos
- Observabilidade completa com CloudWatch
- Autenticacao, autorizacao e rate limiting na borda
- Isolamento arquitetural entre tenants e servicos
- Documentacao de trade-offs e decisoes arquiteturais

**Isso nao e um exercicio academico.** E o mesmo tipo de arquitetura que empresas como
Netflix, Uber e Mercado Livre usam para servir milhoes de usuarios.

---

> *"A natureza usa apenas os fios mais longos para tecer seus padroes, de modo que cada
> pequeno pedaco do tecido revela a organizacao de toda a tapecaria."* - Richard Feynman

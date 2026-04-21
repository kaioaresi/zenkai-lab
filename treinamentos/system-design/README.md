# System Design on AWS: De Zero a Arquiteto de Sistemas Distribuidos

> *"O que eu nao consigo criar, eu nao entendo."* - Richard Feynman

**Baseado no livro:**
- *System Design on AWS: Building and Scaling Enterprise Solutions* - Jayanth Kumar & Mandeep Singh (O'Reilly, 2025)

---

## A Filosofia deste Curso

Imagine que voce quer construir uma casa. Voce nao comeca pelo telhado — comeca pelo alicerce.
Mas e se eu te dissesse que a MAIORIA dos engenheiros comeca pelo telhado? Eles querem logo
colocar o sistema no ar, sem pensar na fundacao.

Este curso segue o caminho do Feynman: **entenda os principios fundamentais tao profundamente
que voce consiga explicar para uma crianca de 12 anos.** Depois, construa. Depois, quebre.
Depois, reconstrua melhor.

**30% teoria. 70% pratica. 100% hands-on na AWS.**

Cada fase comeca com uma **pergunta que voce NAO sabe responder**, passa por uma **analogia
do mundo real**, e termina com voce **construindo infraestrutura real na AWS**.

---

## Mapa da Jornada

![Mapa visual da jornada do treinamento](assets/diagrams/course-map.svg)

```
    FASE 0                FASE 1              FASE 2
 "O Alicerce"          "A Conversa"       "A Promessa"
  O que e              Comunicacao         Consistencia
  System Design?       entre sistemas      dos dados
     |                    |                    |
     v                    v                    v
 [Conceitos]      [Async correto]    [Strong vs Eventual]
     |                    |                    |
     +--------------------+--------------------+
                          |
                    FASE 2.5
               "O Mapa dos Dados"
              Modelagem e acesso
                          |
                    VOCE ESTA AQUI:
                  Entende os fundamentos
                          |
     +--------------------+--------------------+
     |                    |                    |
     v                    v                    v
    FASE 3              FASE 4              FASE 5
 "O Escudo"          "O Crescimento"     "A Balanca"
  Disponibilidade     Escalabilidade      Trade-offs e
  e Tolerancia        e Manutencao        Falacias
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
 "O Acelerador"      "A Rede Global"    "A Fronteira"
  Caching e          CDNs, Redis        Seguranca,
  Estrategias        e Memcached        identidade e isolacao
     |                    |                    |
     +--------------------+--------------------+
                          |
                       FASE 9
              "O Painel de Controle"
                Observabilidade
                          |
                    DESAFIO FINAL
                    "O Arquiteto"
                  Projete um sistema
                  completo na AWS
```

---

## Estrutura de Cada Fase

| Componente | Tempo | Descricao |
|---|---|---|
| Pergunta Gatilho | 2 min | Uma pergunta que voce NAO consegue responder ainda |
| Analogia Feynman | 5 min | O conceito explicado como se fosse para uma crianca |
| Conceito Core (30%) | 15 min | A teoria minima necessaria |
| Lab Guiado (40%) | 30 min | Construa algo funcional na AWS passo a passo |
| Desafio (20%) | 20 min | Modifique o lab para resolver um problema novo |
| Reflexao (10%) | 5 min | O que voce entendeu? Explique em 1 frase |

---

## Quick Start

```bash
# 1. Clone e entre no diretorio
cd treinamentos/system-design

# 2. Verifique seu ambiente e instale dependencias
chmod +x setup.sh && ./setup.sh

# 3. Comece pela Fase 0
# Abra fase-00-o-alicerce/README.md e siga as instrucoes

# 4. Opcional: rode a trilha Go
cd labs-golang
go run lab_00_monolito.go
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

### Ato 1: Os Fundamentos (Fases 0-2.5)
*De "o que e System Design?" ate "eu entendo como modelar dados e consistencia"*

- [Fase 0 - O Alicerce](./fase-00-o-alicerce/README.md) - O que diabos e System Design e por que eu deveria me importar?
- [Fase 1 - A Conversa](./fase-01-a-conversa/README.md) - Como sistemas falam entre si sem se perder, duplicar ou afogar consumidores
- [Fase 2 - A Promessa](./fase-02-a-promessa/README.md) - Quando os dados mentem: consistencia em sistemas distribuidos
- [Fase 2.5 - O Mapa dos Dados](./fase-02-5-o-mapa-dos-dados/README.md) - Modelagem, indices, particionamento e access patterns first

### Ato 2: A Arquitetura (Fases 3-5)
*De "entendo os conceitos" ate "sei projetar sistemas resilientes"*

- [Fase 3 - O Escudo](./fase-03-o-escudo/README.md) - Disponibilidade, confiabilidade e tolerancia a falhas
- [Fase 4 - O Crescimento](./fase-04-o-crescimento/README.md) - Escalabilidade: quando seu sistema precisa crescer
- [Fase 5 - A Balanca](./fase-05-a-balanca/README.md) - Trade-offs, falacias e as regras do jogo

### Ato 3: A Performance (Fases 6-7)
*De "sistema funcional" ate "sistema rapido e global"*

- [Fase 6 - O Acelerador](./fase-06-o-acelerador/README.md) - Caching: a arte de lembrar para nao perguntar de novo
- [Fase 7 - A Rede Global](./fase-07-a-rede-global/README.md) - CDNs, Redis, Memcached e o mundo real

### Ato 4: A Fronteira (Fase 8)
*De "sistema rapido" ate "sistema confiavel e defensavel em producao"*

- [Fase 8 - A Fronteira](./fase-08-a-fronteira/README.md) - Seguranca arquitetural: auth, authz, rate limiting e multi-tenancy

### Ato 5: A Operacao (Fase 9)
*De "sistema no ar" ate "sistema observavel e operavel"*

- [Fase 9 - O Painel de Controle](./fase-09-o-painel-de-controle/README.md) - Logs, metrics, traces, SLOs e resposta a incidentes

### Guia de Entrevista

- [Guia de Entrevista Staff](./guia-entrevista-staff/README.md) - Estrutura de resposta, estimativas, defesa de trade-offs e postura de Staff

### O Grande Desafio
- [Desafio Final - O Arquiteto](./desafio-final/README.md) - Projete e implemente um sistema completo na AWS

---

## Cobertura Reforcada

Os topicos abaixo foram incorporados ao roteiro para fechar lacunas comuns em entrevistas e arquitetura de producao:

| Topico | Onde estudar |
|---|---|
| Protocolos de rede, TCP/UDP, TLS, DNS, MTU e diagnostico de latencia | [Fase 0](./fase-00-o-alicerce/README.md) |
| Load balancers L4/L7, reverse proxies, algoritmos de balanceamento e sticky sessions | [Fase 0](./fase-00-o-alicerce/README.md) |
| API Gateway, BFF, RPC, modular monolith vs microservicos e Event Sourcing | [Fase 1](./fase-01-a-conversa/README.md) |
| RAID, IOPS, throughput, latencia de disco e write penalty | [Fase 2.5](./fase-02-5-o-mapa-dos-dados/README.md) |
| Scale Cube, teoria das filas, Little's Law e governanca de feature flags | [Fase 4](./fase-04-o-crescimento/README.md) |
| Cases de core banking, votacao em massa, notificacoes omnichannel e e-commerce com Saga | [Fase 5](./fase-05-a-balanca/README.md) |
| Service mesh, data plane, control plane, mTLS e traffic shifting | [Fase 8](./fase-08-a-fronteira/README.md) |
| Testes de carga, estresse, spike e soak | [Fase 9](./fase-09-o-painel-de-controle/README.md) |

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

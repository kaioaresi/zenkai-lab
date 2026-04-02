# Desafio Final: O Arquiteto

> **"Qualquer tolo inteligente pode fazer coisas maiores e mais complexas. E preciso um toque
> de genialidade — e muita coragem — para ir na direcao oposta."** - Albert Einstein

---

## A Missao

Voce foi contratado como **Arquiteto de Solucoes** de uma startup de e-commerce chamada
**ZenShop**. A empresa esta crescendo rapido e precisa de uma arquitetura que:

- Aguente **Black Friday** (10x o trafego normal)
- Nunca perca um pedido (mesmo se servidores cairem)
- Mostre precos atualizados (consistencia de dados)
- Carregue paginas em menos de 200ms (performance)
- Custe o minimo possivel (custo-efetivo)

**Voce tem 1 semana para projetar e implementar um MVP.**

---

## Os Requisitos

### Funcionais

```
1. CATALOGO DE PRODUTOS
   - Listar produtos com busca e filtros
   - Detalhe do produto com imagens
   - Precos atualizados em tempo real

2. CARRINHO DE COMPRAS
   - Adicionar/remover itens
   - Calcular total com frete
   - Persistir entre sessoes

3. CHECKOUT
   - Processar pagamento (simulado)
   - Confirmar pedido
   - Enviar notificacao (email simulado)

4. PAINEL ADMIN
   - Atualizar precos e estoque
   - Ver pedidos em tempo real
   - Metricas de performance
```

### Nao-Funcionais

| Requisito | Meta | Como Medir |
|---|---|---|
| Disponibilidade | 99.9% (8.76h downtime/ano) | Health checks + monitoring |
| Latencia p99 | < 200ms para leitura | Load test com percentis |
| Throughput | 1000 req/s no pico | Load test sustentado |
| Consistencia | Eventual para catalogo, forte para pedidos | Testes de replicacao |
| Recuperacao | RTO < 5min, RPO < 1min | Simulacao de falha |
| Escalabilidade | De 10 a 10.000 usuarios sem mudanca de codigo | Auto-scaling |

---

## Fase 1: Projete a Arquitetura (Dia 1-2)

### Entrega: `arquitetura/README.md`

Crie um documento que contenha:

#### 1. Diagrama de Arquitetura

```
Desenhe em ASCII art (ou use draw.io/excalidraw) a arquitetura completa.
Deve incluir:

                     [CloudFront CDN]
                           |
                    [Route 53 DNS]
                           |
                  [Application Load Balancer]
                     /            \
              [EC2/ECS #1]    [EC2/ECS #2]    <-- Auto Scaling Group
                     \            /
                      [ElastiCache]
                        (Redis)
                           |
                    +--------------+
                    |              |
              [RDS Primary]  [RDS Replica]
                    |
               [SQS Queue]
                    |
             [Lambda Worker]
                    |
              [SNS -> Email]
```

#### 2. Tabela de Decisoes e Trade-offs

Para CADA componente, documente:

```markdown
| Componente | Servico AWS | Alternativa | Trade-off | Justificativa |
|---|---|---|---|---|
| CDN | CloudFront | Nenhum | Custo vs Latencia | Reduz latencia de assets de 800ms para 50ms |
| Load Balancer | ALB | NLB | Funcionalidade vs Custo | ALB suporta path-based routing |
| Compute | ECS Fargate | EC2 | Custo vs Simplicidade | Fargate elimina gerenciamento de servidores |
| Cache | ElastiCache Redis | Memcached | Funcionalidade vs Simplicidade | Redis suporta sorted sets para ranking |
| Database | RDS PostgreSQL | DynamoDB | Consistencia vs Escalabilidade | Pedidos precisam de ACID |
| Fila | SQS | SNS | Garantia vs Velocidade | SQS garante processamento at-least-once |
| Notificacao | SNS + SES | Lambda direto | Desacoplamento vs Complexidade | SNS desacopla notificacao do processamento |
```

#### 3. Analise de Disponibilidade

```
Calcule a disponibilidade total do sistema:

Componentes em sequencia (todos precisam funcionar):
  ALB (99.99%) x ECS (99.99%) x RDS (99.95%) = 99.93%

Componente em paralelo (qualquer um serve):
  2 instancias ECS: 1 - (0.0001 x 0.0001) = 99.9999%

Disponibilidade final estimada: ____%
Meta: 99.9%
Atingido? SIM/NAO
```

#### 4. Mapa de Caching

```markdown
| Dado | Estrategia | TTL | Invalidacao | Por que? |
|---|---|---|---|---|
| Lista de produtos | Cache-aside | 5min | On modification | Leitura frequente, mudanca rara |
| Detalhe do produto | Read-through | 2min | TTL | Muitos acessos ao mesmo produto |
| Preco | Write-through | 30s | Ativa | Precisa ser consistente |
| Sessao/Carrinho | Redis direto | 24h | Nenhuma | Dado efemero, alta frequencia |
| Assets (imagens) | CDN Push | 7 dias | Versionamento URL | Raramente mudam |
```

---

## Fase 2: Implemente o MVP (Dia 3-5)

### Estrutura do Projeto

```
desafio-final/
  projeto/
    docker-compose.yml        # Infraestrutura local completa
    nginx/
      nginx.conf              # Load balancer / reverse proxy
    app/
      main.py                 # API principal (FastAPI)
      models.py               # Modelos de dados
      cache.py                # Camada de cache (Redis)
      queue.py                # Produtor de mensagens (simula SQS)
      worker.py               # Consumidor de mensagens
    db/
      init.sql                # Schema inicial
    tests/
      load_test.py            # Teste de carga
      failover_test.py        # Teste de failover
      cache_test.py           # Teste de cache hit ratio
    arquitetura/
      README.md               # Documento de arquitetura
      trade-offs.md           # Decisoes e justificativas
```

### Estrutura Equivalente em Go

Se voce quiser implementar o MVP em Go, mantenha a mesma estrutura e troque apenas
os artefatos de aplicacao:

```text
desafio-final/
  projeto/
    docker-compose.yml
    nginx/
      nginx.conf
    app/
      main.go                 # API principal
      models.go               # Modelos de dados
      cache.go                # Camada de cache (Redis)
      queue.go                # Produtor de mensagens
      worker.go               # Consumidor de mensagens
    tests/
      load_test.go
      failover_test.go
      cache_test.go
```

O importante e preservar os mesmos contratos HTTP, a mesma topologia e os mesmos
trade-offs arquiteturais.

### Requisitos Minimos de Implementacao

```python
# O que PRECISA funcionar:

# 1. API com pelo menos esses endpoints:
GET  /produtos                  # Lista produtos (com cache)
GET  /produtos/{id}             # Detalhe do produto (com cache)
POST /carrinho/{session_id}     # Adiciona item ao carrinho (Redis)
GET  /carrinho/{session_id}     # Ve o carrinho (Redis)
POST /checkout/{session_id}     # Finaliza pedido (DB + Fila)
GET  /pedidos/{pedido_id}       # Status do pedido

# 2. Cache com Redis:
# - Catalogo cacheado com TTL
# - Carrinho armazenado no Redis
# - Cache invalidation quando admin atualiza preco

# 3. Processamento assincrono:
# - Checkout coloca pedido na fila
# - Worker processa pagamento em background
# - Notificacao enviada apos processamento

# 4. Health check e metricas:
GET /health                     # Status de todos os componentes
GET /metricas                   # Cache hit ratio, latencia, throughput
```

### Docker Compose Base

```yaml
# arquivo: projeto/docker-compose.yml

services:
  # Load Balancer (simula ALB)
  nginx:
    image: nginx:alpine
    ports:
      - "80:80"
    volumes:
      - ./nginx/nginx.conf:/etc/nginx/nginx.conf
    depends_on:
      - app1
      - app2

  # App Server 1 (simula ECS Task 1)
  app1:
    build: ./app
    environment:
      - INSTANCE_ID=app-1
      - REDIS_HOST=redis
      - DB_HOST=postgres
    depends_on:
      - redis
      - postgres

  # App Server 2 (simula ECS Task 2)
  app2:
    build: ./app
    environment:
      - INSTANCE_ID=app-2
      - REDIS_HOST=redis
      - DB_HOST=postgres
    depends_on:
      - redis
      - postgres

  # Worker (simula Lambda consumer)
  worker:
    build: ./app
    command: python worker.py
    environment:
      - REDIS_HOST=redis
      - DB_HOST=postgres
    depends_on:
      - redis
      - postgres

  # Cache (simula ElastiCache)
  redis:
    image: redis:7-alpine
    ports:
      - "6379:6379"

  # Database (simula RDS)
  postgres:
    image: postgres:15-alpine
    environment:
      POSTGRES_DB: zenshop
      POSTGRES_USER: admin
      POSTGRES_PASSWORD: admin123
    volumes:
      - ./db/init.sql:/docker-entrypoint-initdb.d/init.sql
    ports:
      - "5432:5432"
```

---

## Fase 3: Teste e Valide (Dia 6-7)

### Testes Obrigatorios

#### Teste 1: Performance Baseline

```python
# arquivo: tests/load_test.py
"""
Teste de carga para validar os requisitos nao-funcionais.
Rode contra o sistema completo via docker-compose.
"""

# TODO: Implemente testes que validem:
# 1. Throughput >= 1000 req/s para GET /produtos
# 2. Latencia p99 < 200ms para GET /produtos (com cache quente)
# 3. Latencia p99 < 500ms para POST /checkout (com processamento async)
# 4. Zero falhas em 10.000 requests consecutivos
```

#### Teste 2: Failover

```python
# arquivo: tests/failover_test.py
"""
Simula falha de componentes e valida recuperacao.
"""

# TODO: Implemente testes que validem:
# 1. Mate app1 -> sistema continua respondendo via app2
# 2. Mate redis -> sistema funciona (mais lento) buscando direto do DB
# 3. Mate worker -> pedidos ficam na fila e sao processados quando worker volta
# 4. Mate postgres replica -> sistema continua lendo do primary
```

#### Teste 3: Cache Effectiveness

```python
# arquivo: tests/cache_test.py
"""
Valida que o cache esta funcionando corretamente.
"""

# TODO: Implemente testes que validem:
# 1. Primeira chamada: cache miss (busca do DB)
# 2. Segunda chamada: cache hit (retorno instantaneo)
# 3. Apos TTL: cache miss novamente
# 4. Apos atualizar preco: cache invalidado
# 5. Cache hit ratio > 80% apos warmup
```

---

## Criterios de Avaliacao

| Criterio | Peso | Descricao |
|---|---|---|
| Arquitetura | 25% | Documento completo com diagramas, trade-offs, e justificativas |
| Implementacao | 30% | Codigo funcional com cache, fila, e load balancer |
| Testes | 20% | Load test, failover test, e cache test passando |
| Trade-offs | 15% | Cada decisao documentada com ganhos e perdas |
| Reflexao Feynman | 10% | Consegue explicar cada decisao em linguagem simples |

---

## A Reflexao Final

Ao terminar, escreva um arquivo `REFLEXAO.md` respondendo:

```markdown
# Reflexao: O que eu aprendi sobre System Design

## 1. A decisao mais dificil que tomei
<!-- Qual trade-off foi mais dificil? Por que? -->

## 2. O que eu faria diferente
<!-- Se comecasse de novo, o que mudaria? -->

## 3. Explique como Feynman
<!-- Explique a arquitetura completa para alguem que nunca
     ouviu falar de AWS, em no maximo 5 frases -->

## 4. O proximo passo
<!-- O que voce estudaria em seguida? -->
```

---

## Nivel Extra: Deploy Real na AWS

Se voce quiser ir alem, faca o deploy real:

```bash
# Opcao 1: Terraform
cd infra/terraform
terraform init
terraform plan
terraform apply

# Opcao 2: AWS CDK
cd infra/cdk
npm install
cdk deploy

# Opcao 3: Manual (Console AWS)
# Siga o guia em infra/manual/DEPLOY.md
```

**Estimativa de custo Free Tier:**
- EC2 t2.micro: $0 (750h/mes gratis)
- RDS db.t3.micro: $0 (750h/mes gratis)
- ElastiCache cache.t3.micro: ~$13/mes (nao tem free tier)
- CloudFront: $0 (1TB/mes gratis)
- SQS: $0 (1M requests/mes gratis)
- **Total estimado: ~$13/mes** (ou $0 se usar LocalStack)

---

## Recapitulando a Jornada

```
Fase 0: Voce entendeu POR QUE System Design existe
Fase 1: Voce aprendeu como sistemas CONVERSAM
Fase 2: Voce entendeu a PROMESSA dos dados consistentes
Fase 3: Voce construiu um ESCUDO de disponibilidade
Fase 4: Voce fez o sistema CRESCER
Fase 5: Voce aprendeu a EQUILIBRAR trade-offs
Fase 6: Voce ACELEROU tudo com cache
Fase 7: Voce levou a performance para o MUNDO inteiro

DESAFIO FINAL: Voce JUNTOU TUDO em um sistema real
```

---

> *"A imaginacao da natureza e muito maior que a do homem, ela nunca vai nos
> deixar relaxar."* - Richard Feynman
>
> Agora voce tem as ferramentas. Va construir sistemas que escalam.

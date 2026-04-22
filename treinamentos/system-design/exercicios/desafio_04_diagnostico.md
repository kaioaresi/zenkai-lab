# Desafio 04: Diagnostico de Escalabilidade em Docker

## Contexto

Voce recebeu uma aplicacao CPU-bound empacotada em Docker. Com uma instancia, o p99 sobe em pico.
Com quatro instancias atras de nginx, o sistema melhora, mas o ganho nao e perfeito.

Seu trabalho e diagnosticar se scale out realmente resolveu o gargalo e qual limite operacional
aparece depois.

## Como Executar

Caminho A: coleta local.

```bash
make lab4-single
make lab4-bench-go REQUESTS=100 CONCURRENCY=20 URL=http://localhost:8080
make lab4-down

cd labs-golang/lab_04_app
docker compose -f lab_04_go.docker-compose-scaled.yml up --build -d
go run ../lab_04_benchmark/main.go 100 20 http://localhost:8080
docker compose -f lab_04_go.docker-compose-scaled.yml down
```

Durante o teste:

```bash
docker compose ps
docker stats
docker compose logs --tail=50
```

Caminho B: analise com evidencias prontas.

```text
exercicios/evidencias/desafio_04_resultados_exemplo.md
```

Use:

```text
exercicios/resposta_desafio_04_template.md
```

## Entrega

Crie `exercicios/resposta_desafio_04.md` respondendo:

### 1. Comparacao Single vs Scaled

- throughput
- p95/p99
- taxa de erro
- distribuicao por instancia
- uso de CPU/memoria dos containers

### 2. Diagnostico de Escalabilidade

Explique:

- se o gargalo era CPU-bound
- por que o ganho nao foi 4x perfeito
- se o load balancer distribuiu bem
- se existe estado local que impediria scale out
- qual dependencia compartilhada poderia virar novo gargalo

### 3. Proposta de Evolucao

Inclua:

- manter app stateless
- externalizar estado
- health checks
- autoscaling por metrica correta
- capacity planning
- quando considerar Kubernetes ou ECS

### 4. Trade-offs

Explique custo de:

- mais containers
- load balancer
- observabilidade por instancia
- cold start/pre-warming

### 5. Reflexao Feynman

Explique em ate 5 frases por que quatro cozinheiros ajudam, mas nao multiplicam exatamente por
quatro se todos usam o mesmo forno.

## Restricoes

- Nao proponha Kubernetes como primeira resposta sem justificar.
- Nao ignore estado local.
- Nao avalie escala apenas por media; use p95/p99.
- Nao confunda requests totais com requests distribuidos saudavelmente.

## Veja Tambem

- `exercicios/resposta_desafio_04_template.md`
- `exercicios/evidencias/desafio_04_resultados_exemplo.md`
- `exercicios/desafio_04_rubrica.md`

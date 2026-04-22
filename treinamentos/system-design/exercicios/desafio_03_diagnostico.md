# Desafio 03: Diagnostico de Falha Parcial

## Contexto

Voce opera um sistema com replicas atras de um balanceador. Em um incidente recente, uma instancia
continuava viva, mas nao conseguia processar requests corretamente. O painel mostrava "healthy",
mas usuarios recebiam erro.

Seu trabalho e diagnosticar disponibilidade real, falha parcial, failover e readiness.

## Como Executar

Caminho A: coleta local.

```bash
make lab3-go
```

Caminho B: analise com evidencias prontas.

```text
exercicios/evidencias/desafio_03_resultados_exemplo.md
```

Use:

```text
exercicios/resposta_desafio_03_template.md
```

## Entrega

Crie `exercicios/resposta_desafio_03.md` respondendo:

### 1. Comparacao dos Cenarios

Compare:

- servidor unico
- redundancia com failover
- failover com recovery

### 2. Diagnostico de Falha Parcial

Explique:

- por que processo vivo nao significa servico pronto
- como readiness difere de liveness
- qual SPOF ainda pode existir mesmo com replicas
- qual blast radius da falha

### 3. RTO/RPO

Estime:

- RTO do servidor unico
- RTO com failover automatico
- RPO esperado se estado estiver local
- RPO esperado se estado estiver em banco replicado

### 4. Proposta de Protecao

Inclua:

- health checks corretos
- remocao automatica do pool
- circuit breaker
- bulkhead quando aplicavel
- runbook de recovery
- metricas e alertas

### 5. Reflexao Feynman

Explique em ate 5 frases por que ter tres atendentes ajuda apenas se o gerente parar de mandar
clientes para o atendente que esta doente.

## Restricoes

- Nao conte apenas quantidade de replicas; explique failover.
- Nao use health check que valida somente processo.
- Nao ignore dependencias compartilhadas.
- Nao prometa 100% de disponibilidade.

## Veja Tambem

- `exercicios/resposta_desafio_03_template.md`
- `exercicios/evidencias/desafio_03_resultados_exemplo.md`
- `exercicios/desafio_03_rubrica.md`

# Modulo 04 - Online Eval e Experimentos

## Contexto

Offline eval nao encerra o problema. Em producao, o comportamento real depende de usuarios, carga, dados novos e contexto do ambiente.

## Conceitos

### Online eval

- medicao em producao ou perto dela
- usa interacao real
- pode envolver A/B test, holdout ou rollout gradual
- mede impacto real no usuario

### Experimentos

- A/B test
- canary release
- shadow mode
- rollout gradual

### Cuidados

- separar efeito do modelo e efeito do contexto
- evitar experimento sem controle
- observar impacto em custo e qualidade

### Rollout seguro: canary e shadow mode

Trocar um modelo em producao sem estrategia de rollout e um risco operacional.

**Canary release:**
- nova versao do modelo recebe uma fracao do trafego real (ex: 1%, 5%, 10%)
- metricas da nova versao sao comparadas com a versao atual em paralelo
- rollout aumenta gradualmente se as metricas ficarem dentro do limite
- rollback imediato se uma metrica critica piorar

```text
trafego total
  -> 95% -> modelo atual
  -> 5%  -> modelo candidato
              -> metricas comparadas
              -> decisao de expandir ou reverter
```

**Shadow mode:**
- toda requisicao e processada pelo modelo atual (resposta real)
- a mesma requisicao e processada em paralelo pelo modelo candidato (sem retornar ao usuario)
- a saida do candidato e avaliada offline
- nenhum usuario e exposto ao modelo candidato ate a validacao

Quando usar cada um:

| Cenario | Abordagem |
|---------|-----------|
| Mudanca de prompt apenas | Canary com % pequena |
| Novo modelo, mesmo comportamento esperado | Shadow mode primeiro, depois canary |
| Mudanca critica em dominio sensivel | Shadow mode ate confianca alta |
| Feature nova com comportamento diferente | Canary com grupo de usuarios voluntarios |

**Metricas criticas para decidir rollout:**
- task success rate
- latencia p50 e p99
- custo por requisicao
- taxa de fallback ativado
- score de qualidade (judge ou humano)

## Mapa mental do fluxo

```text
versao nova
  -> grupo de teste
  -> coleta de sinais
  -> comparacao com controle
  -> analise estatistica
  -> decisao de roll forward ou rollback
```

## Explicacao expandida

### Zenkai Level Zero

Online eval mede o sistema em contato com usuario real. Ela captura distribuicao, comportamento e contexto que o teste offline nao viu.

Mas experimento online exige cuidado:

- nao exponha usuarios a risco desnecessario
- defina metrica primaria antes
- segmente trafego
- monitore seguranca
- tenha rollback

### Modelo operacional

```text
hipotese -> alocacao de trafego -> coleta -> analise -> decisao -> rollout ou rollback
```

Em LLMs, alem de conversao ou clique, observe qualidade, custo, latencia, escalonamento humano e violacoes de politica.

### Padroes de experimento

- A/B test para comparar variantes
- canary para reduzir risco
- shadow mode para avaliar sem impactar usuario
- interleaving quando comparacao direta faz sentido
- holdout para medir efeito de longo prazo

### The Lab

Desenhe um experimento online para trocar o prompt de um assistente. Defina hipotese, grupo controle, grupo tratamento, metricas, tamanho minimo de amostra, rollback e riscos eticos.

## Pratica

### Pratica principal

Desenhe um experimento simples para comparar duas versoes de um sistema e defina:

1. grupo controle
2. grupo teste
3. metricas observadas
4. criterio de sucesso

### Pratica com AI

Use a AI para:

- revisar se o experimento tem viés
- sugerir metricas de guardrail
- indicar riscos de interpretacao

### Entrega do modulo

Escreva um plano de experimento com objetivo, hipoteses, metricas e criterio de parada.

## Falhas comuns

- mudar varias coisas ao mesmo tempo
- medir so comportamento medio
- ignorar guardrails
- confundir volume com qualidade

## Checklist de dominio

- consigo propor um experimento controlado
- consigo escolher metricas principais e secundarias
- consigo evitar conclusoes apressadas

## Referencia do acervo

- `avancado/ai-engineering.pdf`
- `avancado/llm-engineers-handbook.pdf`
- `intermediario/intelligent-workflows-with-llms-mcp-a2a-and-more.pdf`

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

## Mapa mental do fluxo

```text
versao nova
  -> grupo de teste
  -> coleta de sinais
  -> comparacao com controle
  -> analise estatistica
  -> decisao de roll forward ou rollback
```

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

- `avancado/llm-engineers-handbook.pdf`
- `intermediario/intelligent-workflows-with-llms-mcp-a2a-and-more.pdf`

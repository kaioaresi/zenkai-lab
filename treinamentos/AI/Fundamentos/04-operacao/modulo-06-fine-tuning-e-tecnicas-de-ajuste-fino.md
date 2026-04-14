# Modulo 06 - Fine-tuning e Tecnicas de Ajuste Fino

## Contexto

Fine-tuning nao e o primeiro remendo para qualquer problema. Em muitos casos, RAG, melhor prompt ou ajuste de contexto resolvem melhor e com menos risco.

Este modulo existe para ensinar quando o ajuste fino faz sentido e como avaliar suas variantes.

## Conceitos

### Quando considerar fine-tuning

- padrao de saida muito especifico
- comportamento repetitivo e dificil de controlar por prompt
- necessidade de estilo ou formato consistente
- dominio com dados bons e exemplos reais suficientes

### Tecnicas principais

- full fine-tuning
- LoRA
- adapters
- outras variantes de ajuste leve

### Trade-offs

- full fine-tuning tende a ser mais caro e mais arriscado
- LoRA e similares reduzem custo e facilitam iteracao
- fine-tuning nao substitui avaliacao, governanca ou dados de qualidade

## Mapa mental do fluxo

```text
problema
  -> avaliacao de alternativa
  -> selecao da tecnica
  -> preparo de dados
  -> treino
  -> avaliacao
  -> comparacao com baseline
```

## Pratica

### Pratica principal

Escolha um caso de uso e responda:

1. o problema e de conhecimento, formato ou comportamento?
2. RAG resolveria?
3. prompt resolveria?
4. fine-tuning vale o custo?

### Pratica com AI

Use a AI para:

- criticar sua decisao de usar fine-tuning
- comparar LoRA e full fine-tuning no seu caso
- levantar riscos de dados ruins, overfitting e avaliacao fraca

### Entrega do modulo

Escreva uma recomendacao tecnica de ajuste fino com justificativa, tecnica escolhida e criterio de avaliacao.

## Falhas comuns

- usar fine-tuning como atalho para problema de contexto
- treinar sem baseline comparativo
- ignorar qualidade e representatividade dos dados
- nao medir ganho real depois do ajuste

## Checklist de dominio

- consigo dizer quando fine-tuning faz sentido
- consigo comparar LoRA e full fine-tuning
- consigo diferenciar ajuste de comportamento de ajuste de conhecimento
- consigo justificar um baseline antes de treinar

## Referencia do acervo

- `avancado/a-hands-on-guide-to-fine-tuning-large-language-models-with-pytorch-and-hugging-face.pdf`
- `avancado/llm-engineers-handbook.pdf`
- `avancado/ai-engineering-system-design-patterns-for-applied-ai.pdf`

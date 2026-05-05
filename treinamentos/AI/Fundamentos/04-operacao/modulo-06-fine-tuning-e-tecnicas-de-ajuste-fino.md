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

### LoRA e QLoRA: ajuste fino eficiente

Fine-tuning completo exige atualizar todos os bilhoes de parametros do modelo — impraticavel na maioria dos contextos.

**LoRA (Low-Rank Adaptation):**
- congela os parametros originais do modelo
- adiciona matrizes de rank baixo treinaveis em camadas especificas de atencao
- reduz o numero de parametros treinaveis em ordens de magnitude
- Paper: https://arxiv.org/abs/2106.09685

**QLoRA:**
- combina LoRA com quantizacao do modelo base (4-bit)
- permite fine-tuning de modelos grandes em GPUs menores
- viabilizou fine-tuning de modelos 7B-70B em hardware acessivel
- Paper: https://arxiv.org/abs/2305.14314

**Comparacao pratica:**

| Tecnica | Parametros treinaveis | VRAM necessaria | Qualidade vs full FT |
|---------|----------------------|-----------------|----------------------|
| Full fine-tuning | 100% | alta | referencia |
| LoRA | ~0.1-1% | media | proxima |
| QLoRA | ~0.1-1% | baixa | levemente inferior |

**Quando LoRA/QLoRA fazem sentido:**
- especializacao de dominio com dataset proprio
- ajuste de estilo ou formato de resposta
- quando prompt engineering e RAG nao sao suficientes

**Quando nao fazem sentido:**
- quando o comportamento desejado pode ser obtido via prompt
- quando o dataset de ajuste e pequeno demais (risco de overfitting)
- quando a tarefa muda frequentemente (fine-tuning congela o comportamento)

Referencia do acervo: `avancado/ai-engineering.pdf`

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

## Explicacao expandida

### Zenkai Level Zero

Fine-tuning nao e a primeira resposta para todo problema. Muitas falhas devem ser resolvidas com prompt, RAG, ferramenta, schema, reranking ou avaliacao. Fine-tuning entra quando voce precisa mudar comportamento aprendido de forma repetida e mensuravel.

Use fine-tuning para:

- estilo e formato recorrente
- dominio com exemplos suficientes
- classificacoes especificas
- reducao de prompt longo
- consistencia em tarefas estreitas

Evite para:

- conhecimento que muda frequentemente
- fatos que deveriam vir de fonte externa
- bugs de prompt mal especificado
- falta de avaliacao

### Modelo operacional

```text
hipotese -> dataset -> baseline -> treino -> avaliacao -> canary -> monitoramento
```

O dataset e o produto. Exemplos ruins ensinam comportamento ruim. Avaliacao fraca cria falsa melhoria.

### Diagnostico aplicado

| Necessidade | Melhor primeira opcao |
|---|---|
| responder com dados atualizados | RAG ou ferramenta |
| obedecer JSON estrito | schema e validacao |
| falar em estilo da empresa | fine-tuning pode ajudar |
| reduzir custo de prompt repetitivo | fine-tuning pode ajudar |
| melhorar raciocinio geral | modelo melhor ou decomposicao |

### The Lab

Escolha uma tarefa candidata a fine-tuning. Escreva a hipotese, exemplos necessarios, baseline, metrica de sucesso, riscos de overfitting e criterio para abandonar o fine-tuning.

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

- `avancado/ai-engineering.pdf`
- `avancado/a-hands-on-guide-to-fine-tuning-large-language-models-with-pytorch-and-hugging-face.pdf`
- `avancado/llm-engineers-handbook.pdf`
- `avancado/ai-engineering-system-design-patterns-for-applied-ai.pdf`

# Modulo 08 - Overfitting e Underfitting em LLMs

## Contexto

Mesmo em um curso focado em sistemas com LLMs, o aluno precisa entender que qualidade nao depende apenas de prompt. Existem limites de ajuste, generalizacao e capacidade do modelo.

## Conceitos

### Overfitting

Overfitting acontece quando o modelo ou adaptacao aprende demais os dados de treino e perde capacidade de generalizar.

No contexto de LLMs, isso pode aparecer em:

- fine-tuning estreito demais
- datasets pequenos e enviesados
- respostas excessivamente especializadas em um padrao artificial

### Underfitting

Underfitting acontece quando o modelo nao aprende o suficiente para capturar o padrao necessario.

Isso pode aparecer em:

- modelo pequeno demais para a tarefa
- ajuste insuficiente
- dataset fraco
- tarefa mal especificada

### Como pensar isso em LLMs

Nem todo erro de resposta e overfitting ou underfitting.

O diagnostico correto precisa separar:

- falha do modelo
- falha de contexto
- falha de prompt
- falha de retrieval
- falha de avaliacao

### Sinal pratico importante

Se um problema melhora muito com contexto melhor, talvez nao fosse problema de treino.

Se um problema exige comportamento recorrente e estavel em um dominio fechado, talvez prompting nao baste e algum tipo de ajuste seja necessario.

## Mapa mental do fluxo

```text
saida ruim
  -> o modelo nao sabe?
  -> o prompt esta fraco?
  -> falta contexto?
  -> retrieval falhou?
  -> ajuste ficou estreito demais?
```

## Pratica

### Pratica principal

Responda sem consultar:

1. Como diferenciar erro de prompt de erro de modelo?
2. Quando um comportamento repetitivamente ruim sugere underfitting?
3. Quando uma adaptacao muito especializada pode indicar overfitting?

### Pratica com AI

Use a AI para:

- discutir cenarios onde fine-tuning seria precipitado
- comparar ajuste fino, prompt engineering e RAG como respostas a problemas diferentes
- revisar exemplos de comportamento superespecializado e baixa generalizacao

### Estudo de caso

Analise 3 situacoes:

1. o modelo responde mal por falta de informacao atual
2. o modelo responde mal mesmo com contexto suficiente
3. o modelo responde bem apenas em exemplos quase identicos aos de treino

Classifique cada uma e justifique.

## Falhas comuns

- chamar toda resposta ruim de alucinacao
- assumir que todo problema se resolve com fine-tuning
- ignorar que contexto ruim parece falha de modelo
- confundir especializacao desejada com overfitting automatico

## Checklist de dominio

- consigo definir overfitting e underfitting sem sair da realidade de LLMs
- consigo separar erros de treino, prompt, contexto e retrieval
- consigo argumentar quando fine-tuning faz ou nao sentido
- consigo explicar por que diagnostico errado gera arquitetura errada

## Referencia do acervo

- `intermediario/foundation-of-large-language-models.pdf`
- `avancado/llm-engineers-handbook.pdf`
- `avancado/a-hands-on-guide-to-fine-tuning-large-language-models-with-pytorch-and-hugging-face.pdf`

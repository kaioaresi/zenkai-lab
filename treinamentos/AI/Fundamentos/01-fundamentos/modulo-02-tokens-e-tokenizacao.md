# Modulo 02 - Tokens e Tokenizacao

## Contexto

Todo LLM opera sobre tokens, nao sobre texto bruto. Quem nao entende isso erra custo, contexto, limites de entrada e comportamento do modelo.

## Conceitos

### O que e um token

Token e a unidade discreta que o modelo efetivamente processa.

Um token pode ser:

- uma palavra
- parte de uma palavra
- pontuacao
- espaco
- bytes ou fragmentos equivalentes, dependendo do tokenizer

### O que e tokenizacao

E o processo de converter texto em unidades manipulaveis pelo modelo.

Sem tokenizacao:

- nao existe vocabulario operacional
- nao existe embedding lookup
- nao existe inferencia padronizada

### Por que subpalavras dominam

Tokenizacao por subpalavra resolve melhor:

- palavras raras
- neologismos
- linguagem tecnica
- multilinguismo
- vocabularios muito grandes

### Impacto real dos tokens

Tokens afetam diretamente:

- custo
- latencia
- limite de contexto
- qualidade da resposta

O mesmo texto pode gerar contagens bem diferentes em tokenizers distintos.

## Mapa mental do fluxo

```mermaid
flowchart TD
    A[texto bruto] --> B[tokenizer]
    B --> C[ids discretos]
    C --> D[embeddings]
    D --> E[processamento do modelo]
    E --> F[ids de saida]
    F --> G[detokenizacao]
    G --> H[texto final]
```

## Pratica

### Pratica principal

Responda sem consultar:

1. Por que token nao e a mesma coisa que palavra?
2. Como tokenizacao influencia custo e janela de contexto?
3. Por que um texto em portugues pode ocupar mais tokens do que o esperado?

### Pratica com AI

Use a AI para:

- pedir exemplos de tokenizacao da mesma frase em formatos diferentes
- discutir por que tokenizacao ruim compromete custo e desempenho
- comparar token, caractere, palavra e subpalavra

### Microinspecao sugerida

Escolha 3 prompts reais e estime:

- qual deles tende a consumir mais tokens
- qual desperdiça contexto
- qual pode ser reescrito de forma mais eficiente

## Falhas comuns

- tratar token como sinônimo de palavra
- ignorar que delimitadores e estrutura tambem custam tokens
- projetar prompts sem considerar custo de contexto
- confundir tokenizacao com embedding

## Checklist de dominio

- consigo explicar por que modelos operam sobre tokens
- consigo justificar por que subpalavras sao comuns
- consigo relacionar tokens com custo e contexto
- consigo olhar um prompt e suspeitar de desperdicio de tokens

## Referencia do acervo

- `fundamentos-basicos/modelos-praticos-de-linguas-grandes.pdf`
- `intermediario/foundation-of-large-language-models.pdf`

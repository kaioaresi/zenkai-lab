# Modulo 03 - Embeddings

## Contexto

Depois da tokenizacao, o modelo precisa transformar ids discretos em representacoes numericas capazes de carregar relacoes uteis. Esse e o papel dos embeddings.

## Conceitos

### O que e embedding

Embedding e uma representacao vetorial densa de uma unidade de entrada.

No contexto de LLMs, embeddings servem para:

- representar tokens internamente
- carregar informacao contextual processada pelas camadas do modelo
- capturar relacoes estatisticas e semanticas
- permitir calculos em espacos continuos

### Tres tipos que nao devem ser confundidos

#### 1. Token embeddings de entrada

Sao vetores aprendidos que transformam ids discretos em representacoes numericas para o modelo processar.

Eles vivem dentro do LLM e fazem parte do pipeline interno.

#### 2. Hidden states contextualizados

Sao as representacoes intermediarias produzidas pelo Transformer a medida que a sequencia e processada.

Esses vetores nao sao apenas "o embedding original". Eles carregam contexto acumulado e relacoes entre tokens.

#### 3. Embeddings para retrieval

Sao vetores produzidos por um modelo de embedding dedicado para comparar textos, recuperar documentos e alimentar RAG.

Eles podem ter espaco vetorial, dimensao e objetivo de treino diferentes dos embeddings internos do LLM.

### O que embedding nao e

- nao e banco vetorial
- nao e memoria externa
- nao e significado perfeito comprimido em um vetor
- nao e necessariamente o mesmo vetor usado para busca semantica
- nao e o estado final do modelo

Embedding e representacao. Retrieval e outra camada de sistema.

### Intuicao operacional

Se duas entradas ficam proximas no espaco vetorial, isso tende a indicar alguma semelhanca util para a tarefa.

Essa semelhanca pode refletir:

- semantica
- uso em contexto parecido
- padroes sintaticos
- relacoes estatisticas do treinamento

### Embeddings em sistemas reais

Embeddings aparecem em pelo menos dois lugares do curso:

1. dentro do modelo, como parte do pipeline do LLM
2. fora do modelo, em sistemas de busca semantica e RAG
3. como saida de modelos de embedding dedicados para indexacao e similaridade

## Mapa mental do fluxo

```mermaid
flowchart TD
    A[token id] --> B[lookup em matriz de embeddings]
    B --> C[vetor denso]
    C --> D[combinacao com informacao posicional]
    D --> E[entrada para as camadas do Transformer]
```

## Pratica

### Pratica principal

Responda sem consultar:

1. Por que ids inteiros nao bastam para um modelo neural?
2. Qual a diferenca entre token embeddings, hidden states e embeddings de retrieval?
3. Proximidade vetorial significa verdade ou apenas utilidade estatistica?

### Pratica com AI

Use a AI para:

- comparar embedding com coordenadas em um mapa
- debater onde essa analogia ajuda e onde ela falha
- contrastar busca por palavra-chave vs busca por similaridade vetorial

### Exercicio de consolidacao

Explique em texto curto:

- por que embedding nao substitui retrieval
- por que retrieval nao substitui treinamento do modelo
- por que um vetor contextualizado nao e o mesmo que um embedding de busca

## Falhas comuns

- confundir embedding com base vetorial
- confundir embedding de entrada com hidden state
- achar que embedding sempre captura "significado puro"
- ignorar que embeddings dependem da forma como foram treinados
- usar semelhanca vetorial como prova de corretude

## Checklist de dominio

- consigo explicar o papel dos embeddings no pipeline do LLM
- consigo separar token embeddings, hidden states e embedding para retrieval
- consigo descrever o que similaridade vetorial representa
- consigo listar limites dessa representacao

## Referencia do acervo

- `fundamentos-basicos/modelos-praticos-de-linguas-grandes.pdf`
- `intermediario/foundation-of-large-language-models.pdf`
- `avancado/llm-engineers-handbook.pdf`

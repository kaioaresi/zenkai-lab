# Modulo 03 - Embeddings

## Contexto

Depois da tokenizacao, o modelo precisa transformar ids discretos em representacoes numericas capazes de carregar relacoes uteis. Esse e o papel dos embeddings.

## Definicao curta

Embedding e uma representacao vetorial densa que permite ao modelo operar sobre relacoes numericas em vez de apenas ids discretos.

## Conceitos

### O que e embedding

Embedding e uma representacao vetorial densa de uma unidade de entrada.

No contexto de LLMs, embeddings servem para:

- representar tokens internamente
- carregar informacao contextual processada pelas camadas do modelo
- capturar relacoes estatisticas e semanticas
- permitir calculos em espacos continuos

Em termos praticos: o id `1527` sozinho nao diz nada ao modelo alem de "categoria 1527". O embedding e o que transforma esse id em uma configuracao numerica comparavel com outras configuracoes.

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

Esse ponto importa porque muita gente aprende "vetores" ja no contexto de RAG e passa a achar que embedding sempre significa busca semantica. Dentro do LLM, embedding aparece antes disso e com outra funcao.

### Intuicao operacional

Se duas entradas ficam proximas no espaco vetorial, isso tende a indicar alguma semelhanca util para a tarefa.

Essa semelhanca pode refletir:

- semantica
- uso em contexto parecido
- padroes sintaticos
- relacoes estatisticas do treinamento

Mas essa proximidade nao e um espelho limpo do mundo. E um reflexo do que foi aprendido no objetivo de treino. Por isso dois textos podem ficar proximos por contexto de uso, nao por equivalencia exata de significado.

### Embeddings em sistemas reais

Embeddings aparecem em pelo menos dois lugares do curso:

1. dentro do modelo, como parte do pipeline do LLM
2. fora do modelo, em sistemas de busca semantica e RAG
3. como saida de modelos de embedding dedicados para indexacao e similaridade

## Por que esse conceito existe

Ids inteiros por si so nao carregam proximidade, semelhanca ou estrutura util para um modelo neural. O embedding existe para transformar categorias discretas em um espaco continuo manipulavel.

## O que esse conceito explica em sistemas reais

- por que busca semantica encontra textos relacionados mesmo sem palavras identicas
- por que tokens e textos parecidos podem ficar proximos no espaco vetorial
- por que embeddings internos do LLM e embeddings de retrieval nao sao intercambiaveis por padrao

Tambem explica por que um sistema pode recuperar trechos "parecidos" mas nao necessariamente "os melhores". Similaridade vetorial ajuda a filtrar, mas a utilidade final depende do resto do pipeline.

## O que esse conceito nao resolve sozinho

Embeddings nao resolvem sozinhos:

- verificacao de verdade
- memoria persistente
- selecao final de resposta
- diagnostico completo de qualidade de retrieval

## Trade-offs do tema

- compressao semantica ajuda comparacao, mas reduz interpretabilidade
- embeddings mais gerais podem generalizar melhor, mas perder precisao de dominio
- alta proximidade vetorial pode ser util, mas nao prova corretude

## Nao confundir com

- embedding != banco vetorial
- embedding != hidden state final
- similaridade vetorial != verdade
- embedding interno do LLM != embedding de retrieval

## Mapa mental do fluxo

```mermaid
flowchart TD
    A[token id] --> B[lookup em matriz de embeddings]
    B --> C[vetor denso]
    C --> D[combinacao com informacao posicional]
    D --> E[entrada para as camadas do Transformer]
```

## Diagnostico aplicado

Se a recuperacao semantica parece estranha ou se o aluno estiver chamando tudo de "vetor", investigue:

1. estamos falando de embedding interno do LLM ou de embedding para busca?
2. a similaridade observada indica utilidade estatistica ou corretude factual?
3. o problema esta na representacao vetorial ou na etapa seguinte do sistema?

Exemplo de erro de diagnostico:

- se o documento recuperado e semanticamente proximo, mas responde mal a pergunta, talvez o problema nao esteja no embedding
- se os vetores nem colocam topicos parecidos perto uns dos outros, ai sim a representacao pode ser a origem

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

### Exercicio diagnostico

Um sistema de RAG recupera trechos sobre "janela de contexto" quando o usuario pergunta "memoria do assistente". Liste duas hipoteses em que isso seria comportamento aceitavel e duas em que isso indicaria problema.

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

Use essas referencias assim:

- `modelos-praticos-de-linguas-grandes.pdf`: para a intuicao de embeddings densos, semelhanca vetorial e transicao de representacoes estaticas para contexto
- `foundation-of-large-language-models.pdf`: para ler embeddings dentro do pipeline sequencial e da representacao de tokens em modelos de linguagem
- `llm-engineers-handbook.pdf`: para conectar embeddings a retrieval, similaridade e uso em sistemas reais

# Modulo 03 - Embeddings

## Contexto

Depois da tokenizacao, o texto virou uma sequencia de ids. Esses ids ajudam o computador a identificar tokens, mas ainda nao dao ao modelo uma forma boa de calcular relacoes entre eles.

O embedding resolve essa passagem: transforma cada id em um vetor de numeros que o modelo consegue processar.

## Definicao curta

Embedding e uma representacao numerica densa de um token, texto ou outro objeto. Em vez de trabalhar apenas com categorias como `token 1527`, o modelo trabalha com coordenadas em um espaco vetorial.

## Conceitos

### O que e embedding

Pense em embedding como uma ficha numerica aprendida pelo modelo.

Um id de token e apenas um rotulo. Por exemplo, `1527` nao significa "casa", "codigo", "verbo" ou "substantivo" por si so. Ele so aponta para uma entrada no vocabulario.

O embedding e diferente: ele e uma lista de numeros, como:

```text
[0.12, -0.04, 0.88, ...]
```

Esses numeros nao sao escritos manualmente por humanos. Eles sao ajustados durante o treinamento para que o modelo consiga usar os tokens em calculos uteis.

No contexto de LLMs, embeddings servem para:

- converter ids de tokens em vetores de entrada
- dar ao Transformer uma representacao numerica manipulavel
- permitir que relacoes aprendidas aparecam como distancias, direcoes e padroes no espaco vetorial
- representar textos maiores quando usamos modelos de embedding dedicados

Em termos praticos: o id localiza o token; o embedding da ao modelo uma forma de trabalhar com ele.

![Token id virando embedding](./imagens/embedding-lookup.svg)

Para aprofundar:

- `modelos-praticos-de-linguas-grandes.pdf`, paginas 84-85: explica por que tokens precisam virar representacoes numericas e como o modelo guarda uma matriz de embeddings para o vocabulario.
- `foundation-of-large-language-models.pdf`, paginas 32-33: mostra a entrada de um Transformer como soma de token embedding, positional embedding e, em alguns modelos, segment embedding.

### Tres tipos que nao devem ser confundidos

#### 1. Token embeddings de entrada

Sao os vetores associados aos ids do vocabulario.

Quando o tokenizador gera uma sequencia de ids, o modelo faz um lookup em uma matriz de embeddings. Cada id seleciona uma linha dessa matriz. Essa linha e o vetor que entra no modelo.

Exemplo conceitual:

```text
texto -> tokens -> ids -> matriz de embeddings -> vetores
```

Esses vetores vivem dentro do LLM e fazem parte do pipeline interno.

#### 2. Hidden states contextualizados

Sao os vetores produzidos pelas camadas do Transformer depois que os embeddings de entrada comecam a interagir.

Eles nao sao apenas "o embedding original". Eles carregam contexto.

Exemplo: a palavra "banco" pode aparecer em "sentei no banco" ou "abri conta no banco". O token pode ser parecido, mas a representacao contextualizada deve mudar porque o entorno muda.

Para aprofundar:

- `modelos-praticos-de-linguas-grandes.pdf`, paginas 86-88: diferencia embeddings de entrada e embeddings contextualizados gerados pelo modelo.

#### 3. Embeddings para retrieval

Sao vetores produzidos por um modelo de embedding dedicado para comparar textos, recuperar documentos e alimentar sistemas de RAG.

Aqui o objetivo costuma ser outro: transformar uma frase, paragrafo ou documento em um vetor unico para busca por similaridade.

Esse vetor pode ter dimensao, espaco vetorial e objetivo de treino diferentes dos embeddings internos do LLM. Por isso, nao devemos tratar "embedding interno do modelo" e "embedding usado em busca semantica" como a mesma coisa.

Para aprofundar:

- `modelos-praticos-de-linguas-grandes.pdf`, paginas 88-90: apresenta text embeddings para frases e documentos inteiros.
- `llm-engineers-handbook.pdf`, paginas 140-144: mostra embeddings em pipelines de RAG, similaridade por cosseno e uso em bancos vetoriais.

### O que embedding nao e

- nao e banco vetorial
- nao e memoria externa
- nao e significado perfeito comprimido em um vetor
- nao e necessariamente o mesmo vetor usado para busca semantica
- nao e o estado final do modelo

Embedding e representacao. Retrieval e outra camada de sistema.

Esse ponto importa porque muita gente aprende "vetores" ja no contexto de RAG e passa a achar que embedding sempre significa busca semantica. Dentro do LLM, embedding aparece antes disso e com outra funcao.

### Intuicao operacional

Um embedding coloca objetos em um espaco numerico. Nesse espaco, proximidade costuma indicar alguma semelhanca util para a tarefa em que o modelo foi treinado.

Essa semelhanca pode refletir:

- semantica
- uso em contexto parecido
- padroes sintaticos
- relacoes estatisticas do treinamento

Mas proximidade vetorial nao e prova de verdade.

Dois textos podem ficar proximos porque aparecem em contextos parecidos, porque usam linguagem parecida ou porque sao relevantes para uma mesma tarefa. Isso nao significa que um responde corretamente ao outro.

Analogia curta: embedding e parecido com coordenadas em um mapa. Pontos proximos tendem a estar relacionados, mas o mapa foi desenhado para um objetivo especifico. Um mapa de metro, um mapa politico e um mapa topografico representam o mesmo territorio de formas diferentes.

![Proximidade no espaco vetorial](./imagens/embedding-espaco-vetorial.svg)

### Embeddings em sistemas reais

Embeddings aparecem em tres usos importantes no curso:

1. dentro do modelo, como parte do pipeline do LLM
2. fora do modelo, como representacoes para busca semantica e RAG
3. como features para classificacao, clustering, recomendacao e visualizacao

Em RAG, o fluxo comum e:

```text
documentos -> chunks -> embeddings -> banco vetorial
pergunta -> embedding da pergunta -> busca por vetores proximos -> contexto para o LLM
```

O embedding ajuda a encontrar candidatos relevantes. Ele nao decide sozinho qual resposta final e correta.

![Embeddings em um fluxo de RAG](./imagens/embedding-rag.svg)

## Por que esse conceito existe

Ids inteiros por si so nao carregam proximidade, semelhanca ou estrutura util para um modelo neural. O embedding existe para transformar categorias discretas em um espaco continuo manipulavel.

Sem embeddings, `1527` e `1528` pareceriam proximos apenas porque os numeros sao vizinhos. Isso seria enganoso: ids proximos no vocabulario nao significam tokens parecidos. O modelo precisa aprender uma representacao propria, nao depender da ordem arbitraria dos ids.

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

## Explicacao expandida

### Zenkai Level Zero

Embedding nao e "significado puro". E uma representacao numerica treinada para ser util em uma tarefa. Esse detalhe impede tres erros:

- achar que proximidade vetorial prova verdade
- misturar embedding interno do LLM com embedding de retrieval
- acreditar que todo vetor vive no mesmo espaco comparavel

Um vetor so tem sentido dentro do espaco e do objetivo que o produziram.

### Modelo operacional

Existem duas perguntas diferentes:

```text
Como o LLM representa tokens internamente?
Como um sistema encontra documentos parecidos?
```

A primeira pergunta envolve embeddings de entrada e hidden states contextualizados. A segunda envolve modelos de embedding dedicados, bancos vetoriais e metricas de similaridade.

Essa separacao e essencial em RAG. O embedding pode encontrar um trecho semanticamente parecido, mas a resposta final ainda depende de ranking, contexto enviado ao LLM, prompt, decoding e avaliacao.

### Diagnostico aplicado

| Problema | Possivel causa | Correcao conceitual |
|---|---|---|
| recupera texto parecido mas inutil | similaridade nao mede resposta | usar reranking e perguntas de avaliacao |
| confunde termos de dominio | embedding geral fraco no dominio | exemplos, modelo especializado ou metadados |
| busca ignora filtro importante | vetor nao carrega regra simbolica | combinar busca vetorial com filtros estruturados |
| resultado parece correto mas contradiz fonte | LLM extrapolou alem do retrieval | exigir citacao e groundedness |

### The Lab

Desenhe um mini sistema de busca semantica para uma base de 20 documentos. Defina:

- unidade de chunk
- metadados obrigatorios
- modelo de embedding esperado
- criterio de similaridade
- regra de desempate
- como validar se o resultado recuperado realmente responde a pergunta

Zenkai Boost: inclua um caso em que palavra-chave vence busca vetorial e explique por que.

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

- `avancado/ai-engineering.pdf`
- `fundamentos-basicos/modelos-praticos-de-linguas-grandes.pdf`
- `intermediario/foundation-of-large-language-models.pdf`
- `avancado/llm-engineers-handbook.pdf`

Use essas referencias assim:

- `ai-engineering.pdf`: para o papel de embeddings na representacao, na similaridade e na construcao de aplicacoes com retrieval
- `modelos-praticos-de-linguas-grandes.pdf`, paginas 84-85: por que tokens precisam de representacao numerica e como o LLM guarda embeddings para o vocabulario.
- `modelos-praticos-de-linguas-grandes.pdf`, paginas 86-88: diferenca entre token embeddings de entrada e representacoes contextualizadas produzidas pelo modelo.
- `modelos-praticos-de-linguas-grandes.pdf`, paginas 88-90: text embeddings para frases e documentos inteiros.
- `foundation-of-large-language-models.pdf`, paginas 32-33: embeddings como entrada de um Transformer, incluindo token, posicao e segmento.
- `foundation-of-large-language-models.pdf`, paginas 142-144: RAG como recuperacao de textos relevantes antes da geracao e os riscos de contexto irrelevante.
- `llm-engineers-handbook.pdf`, paginas 140-144: como embeddings sao criados, como medir similaridade e por que eles aparecem em RAG, busca semantica e bancos vetoriais.

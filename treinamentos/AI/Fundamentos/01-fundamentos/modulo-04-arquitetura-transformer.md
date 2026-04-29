# Modulo 04 - Arquitetura Transformer

## Contexto

No modulo anterior, vimos como texto vira tokens e depois embeddings. Falta agora entender como essas representacoes passam a carregar contexto.

O Transformer e a parte do pipeline que pega uma sequencia de vetores e atualiza cada posicao com base nas outras posicoes relevantes. E isso que permite ao modelo tratar ordem, dependencia entre termos, referencia, ambiguidade e relacoes de longo alcance.

Este modulo existe para substituir duas explicacoes ruins:

- "o modelo so presta atencao"
- "Transformer e uma caixa preta que entende a frase inteira"

Nenhuma das duas ajuda a diagnosticar sistemas reais.

## Definicao curta

Transformer e uma arquitetura neural para processar sequencias. Em alto nivel, ele combina:

- embeddings dos tokens
- `positional information`
- mecanismos de `attention`
- camadas que refinam essas representacoes em varios blocos

O resultado e uma representacao contextualizada da sequencia, usada depois para produzir logits.

## Conceitos

### O problema que a arquitetura tenta resolver

Um modelo de linguagem nao pode tratar cada token como uma unidade isolada. Para prever o proximo token, ele precisa responder perguntas como:

- quais tokens anteriores importam mais agora
- como a ordem muda o significado
- como conectar palavras distantes na sequencia
- como atualizar a interpretacao de um token quando o resto da frase muda

Exemplo:

```text
"O gato subiu no telhado porque ele viu um passaro."
```

Para interpretar `ele`, o modelo precisa relacionar a posicao atual com partes anteriores da sequencia.

### O limite das arquiteturas recorrentes

Antes do Transformer, arquiteturas como RNNs e LSTMs processavam a sequencia passo a passo.

Elas foram importantes porque modelavam dependencias sequenciais, mas traziam tres limites praticos:

- informacao distante precisava atravessar muitos passos
- treino era menos paralelizavel
- dependencias longas ficavam mais frageis

LSTM melhora a retencao de informacao em relacao a RNN simples, mas ainda mantem o processamento recorrente. O Transformer surge como outra estrategia: em vez de comprimir tudo em uma cadeia temporal, ele permite comparar posicoes diretamente.

### Conceito-chave 1: sequencia

Uma sequencia e uma lista ordenada de elementos.

No caso de LLMs, esses elementos sao tokens. A ordem importa porque:

- `cachorro mordeu homem` nao e o mesmo que `homem mordeu cachorro`
- uma mesma palavra muda de papel conforme o entorno
- o proximo token depende do contexto anterior

O modelo nao recebe um conjunto solto de palavras. Ele recebe uma sequencia ordenada.

### Conceito-chave 2: representacao

O modelo nao opera diretamente em palavras. Ele opera em vetores.

Depois da tokenizacao, cada token vira um id. Esse id faz lookup em uma matriz de embeddings e vira um vetor de entrada. Mas esse vetor inicial ainda nao expressa o papel contextual do token dentro da frase.

O trabalho do Transformer e transformar representacoes iniciais em representacoes contextualizadas.

### Conceito-chave 3: contexto

Contexto e o conjunto de informacoes ao redor de um token que ajuda a determinar seu papel.

Exemplo:

```text
"banco" em "sentei no banco"
"banco" em "abri conta no banco"
```

O token escrito e o mesmo, mas a interpretacao muda.

O Transformer existe para atualizar a representacao de cada token com base nesse contexto.

### Intuicao geral do fluxo

Em nivel alto:

```text
tokens -> embeddings -> positional information -> Transformer blocks -> logits
```

![Fluxo geral do Transformer](./imagens/transformer-fluxo-geral.svg)

![Etapas detalhadas do pipeline do Transformer](./imagens/arquitetura-transformer.png)


### Conceito-chave 4: attention

`Attention` e um mecanismo que permite a uma posicao da sequencia medir quais outras posicoes importam mais para ela naquele momento.

Em vez de depender de um unico estado sequencial comprimido, cada token pode consultar outros tokens relevantes.

Na pratica, isso ajuda o modelo a:

- conectar palavras distantes
- resolver referencias como pronomes
- detectar relacoes locais e globais
- redistribuir relevancia dentro da sequencia

Uma intuicao simples:

- um token pergunta de quem precisa
- o modelo mede quais posicoes parecem mais relevantes
- a representacao final mistura mais fortemente o conteudo das posicoes relevantes

### Conceito-chave 5: self-attention

Self-attention significa que os tokens de uma mesma sequencia olham uns para os outros.

Isso nao quer dizer que todos os tokens recebem o mesmo peso, nem que a operacao produz "entendimento humano". Quer dizer apenas que cada posicao pode incorporar informacao de outras posicoes da mesma entrada.

Exemplo intuitivo:

```text
"Maria guardou o casaco porque estava frio."
```

Ao atualizar a representacao de `casaco` ou `frio`, o modelo pode atribuir pesos diferentes a `Maria`, `guardou`, `porque` e `frio`, dependendo do que precisa representar naquela camada.

![Self-attention em uma sequencia](./imagens/transformer-self-attention.svg)

### Conceito-chave 6: Query, Key e Value

`Query`, `Key` e `Value` descrevem como a atencao compara e mistura informacao.

Uma leitura funcional:

- `Query`: o que a posicao atual procura
- `Key`: como cada posicao candidata se descreve para comparacao
- `Value`: qual conteudo cada posicao entrega se for considerada relevante

Analogia curta:

- `Query` e a pergunta
- `Key` e a etiqueta usada para comparar
- `Value` e o conteudo transportado

O modelo compara a `Query` de uma posicao com as `Keys` das outras posicoes. Dessa comparacao saem `attention weights`. Esses pesos controlam quanto de cada `Value` entra na nova representacao.

O ponto importante nao e decorar a sigla. E entender a sequencia logica:

1. medir relevancia
2. ponderar contribuicoes
3. misturar informacao

### Conceito-chave 7: ordem e posicao

`Attention`, sozinha, nao sabe a ordem natural dos tokens.

Se eu entregar:

```text
["gato", "mordeu", "cao"]
["cao", "mordeu", "gato"]
```

as palavras sao parecidas, mas o sentido nao e.

Por isso o Transformer precisa de `positional information`. Ela indica onde cada token esta na sequencia. Sem isso, o modelo saberia quais tokens existem, mas teria dificuldade para distinguir ordem e papel sintatico.

### Variantes modernas de informacao posicional

O paper original usava `absolute positional encoding`. Em modelos modernos, aparecem outras variantes:

- `RoPE (Rotary Position Embedding)`: incorpora posicao nas relacoes usadas pela atencao
- `ALiBi (Attention with Linear Biases)`: injeta vieses ligados a distancia no `attention score`

O que interessa aqui nao e decorar formula. E entender o problema:

- o modelo precisa distinguir ordem
- a forma de codificar posicao afeta contexto longo, extrapolacao e custo

### Conceito-chave 8: causal mask

Em um LLM gerador de texto, o modelo precisa prever o proximo token usando apenas o passado visivel naquele passo.

Se uma posicao pudesse olhar tokens futuros durante a geracao, haveria vazamento de informacao. O problema deixaria de ser previsao autoregressiva.

A `causal mask` impede cada posicao de acessar tokens a sua direita.

Exemplo:

```text
entrada: "o ceu esta"
objetivo: prever o proximo token
```

Ao calcular a distribuicao para o passo seguinte, o modelo pode usar `o`, `ceu` e `esta`, mas nao o token que ainda sera gerado.

Na pratica, essa `causal mask` tambem e aplicada durante o treino autoregressivo, para que cada posicao aprenda a prever usando apenas o prefixo disponivel.

![Mascara causal em decoder-only](./imagens/transformer-causal-mask.svg)

### Conceito-chave 9: familias de Transformer

Nem todo Transformer e usado do mesmo jeito.

- `encoder-only`: usa `bidirectional attention` para construir representacoes da entrada; comum em classificacao, retrieval e tarefas de entendimento
- `encoder-decoder`: separa leitura e geracao; comum em traducao, sumarizacao e transformacao de sequencia
- `decoder-only`: usa mascara causal e modelagem autoregressiva; comum em LLMs generativos modernos

Para LLMs de chat e completacao, a familia dominante hoje e `decoder-only`. Mas `Transformer` e um nome mais amplo que cobre essas tres configuracoes.

### Conceito-chave 10: multi-head attention

Uma unica operacao de atencao pode ser limitada. Por isso o bloco usa varias `heads`.

Cada `head` aprende um padrao proprio de comparacao e mistura. Isso permite observar relacoes diferentes em paralelo, como:

- proximidade local
- dependencia gramatical
- referencia entre termos
- padroes mais globais

Nao significa que cada head tenha uma funcao fixa e legivel por humanos. A ideia principal e: varias perspectivas tornam a representacao mais rica.

### Conceito-chave 11: o bloco Transformer nao e so atencao

Uma explicacao ruim reduz tudo a "o modelo presta atencao". Isso e incompleto.

Um bloco Transformer normalmente combina:

- `self-attention`
- `residual connection`
- `layer normalization`
- `feed-forward network`

O papel dessas partes:

- `self-attention`: mistura informacao entre posicoes
- `residual connection`: preserva sinal e ajuda treino de redes profundas
- `layer normalization`: estabiliza as ativacoes
- `feed-forward`: transforma cada posicao com mais capacidade nao linear depois da mistura contextual

Ou seja: a atencao decide com quem falar; o restante do bloco ajuda a consolidar e refinar essa informacao.

### Conceito-chave 12: repeticao em camadas

Um Transformer nao tem apenas um bloco. Ele empilha varios blocos.

Cada camada pega representacoes ja atualizadas pela anterior e refina mais um pouco. Isso permite construir niveis progressivos de abstracao.

Uma intuicao util:

- camadas iniciais tendem a lidar melhor com padroes mais locais
- camadas posteriores podem consolidar relacoes mais compostas

Isso nao e uma lei fixa por camada, mas ajuda a formar o modelo mental correto.

### Conceito-chave 13: treino paralelo, geracao sequencial

Aqui existe uma confusao comum.

O Transformer ajudou muito no treino em GPU porque as operacoes sobre a sequencia podem ser paralelizadas melhor do que em arquiteturas recorrentes.

Mas em modelos `decoder-only`, a geracao ainda e sequencial no tempo:

- no treino, varias posicoes do prefixo podem ser processadas em paralelo sob `causal mask`
- na inferencia, cada novo token depende do token anterior ja escolhido

Entao a arquitetura melhora paralelismo de treino, mas nao elimina a natureza token por token da geracao autoregressiva.

### Do contexto aos logits

Depois de varias camadas, o modelo produz logits.

Logits sao pontuacoes brutas para cada token do vocabulario. Eles ainda nao sao a resposta final.

Depois disso entra a etapa de inferencia ou `decoding`, que escolhe como converter essas pontuacoes em uma saida concreta, por exemplo com:

- greedy decoding
- sampling
- temperature
- top-k
- top-p

Portanto:

- o Transformer produz representacoes e logits
- o decoding transforma logits em decisao de geracao

## Por que esse conceito existe

O Transformer existe porque era preciso uma arquitetura melhor para:

- lidar com dependencias longas
- treinar em larga escala com mais paralelismo
- atualizar representacoes com base no contexto inteiro disponivel
- escalar melhor do que abordagens fortemente recorrentes

## O que esse conceito explica em sistemas reais

- por que a ordem dos tokens muda o resultado
- por que contexto longo aumenta custo de memoria e computacao
- por que um modelo generativo nao deve ver o futuro
- por que a arquitetura afeta latencia, throughput e uso de memoria
- por que a resposta final depende tanto do modelo quanto da politica de decoding

Tambem ajuda a entender por que "mais contexto" nao e gratis: mais tokens significam mais trabalho de `attention` e maior custo de inferencia.

## O que esse conceito nao resolve sozinho

Arquitetura Transformer nao resolve sozinha:

- verdade factual
- conhecimento atualizado
- seguranca do sistema
- qualidade do prompt
- qualidade do contexto recuperado em RAG
- alinhamento comportamental

## Trade-offs do tema

- mais capacidade de relacionar contexto melhora a modelagem, mas aumenta custo
- janelas maiores ajudam cobertura, mas pressionam memoria e latencia
- `attention` da acesso relacional, mas nao garante uso perfeito da informacao
- decoder-only simplifica a familia de modelos generativos, mas mantem geracao sequencial

## Nao confundir com

- `attention` != bloco Transformer inteiro
- `self-attention` != inteligencia humana
- `acesso ao contexto` != uso perfeito do contexto
- `logits` != resposta final
- `decoder-only` != unico tipo de Transformer
- `paralelismo de treino` != geracao instantanea de todos os tokens

## Mapa mental do fluxo

```mermaid
flowchart TD
    A[tokens] --> B[embeddings]
    B --> C[combinacao com positional information]
    C --> D

    subgraph D[Arquitetura Transformer]
        E[entrada do bloco Transformer]
        E --> F[self-attention]
        M[causal mask quando o modelo e decoder-only] -. condiciona .-> F
        F --> G[residual connection + layer normalization]
        G --> H[feed-forward network]
        H --> I[residual connection + layer normalization]
        I --> J[repeticao em camadas]
    end

    J --> K[logits]
    K --> L[decoding]
```

## Diagnostico aplicado

Se alguem explicar o comportamento de um LLM apenas com "o modelo presta atencao", investigue:

1. a explicacao incluiu posicao, `causal mask` e empilhamento de camadas?
2. o problema observado e de arquitetura, de contexto fornecido ou de decoding?
3. a limitacao veio de falta de contexto util, custo de contexto longo ou estrategia de geracao?

Exemplos:

- se o modelo erra mesmo com contexto curto e claro, pode haver limite de representacao, treino ou alinhamento
- se ele piora muito em documentos longos, o problema pode envolver janela, custo e degradacao de contexto
- se a saida parece instavel apesar de candidatos plausiveis, o problema pode estar no decoding

## Pratica

### Pratica principal

Responda sem consultar:

1. Qual problema o Transformer resolve melhor do que RNNs e LSTMs?
2. O que significa dizer que um token "usa contexto"?
3. Por que `attention` sozinha nao basta para explicar o bloco Transformer?
4. Por que um LLM gerador precisa de `positional information`?
5. Por que `decoder-only` precisa de `causal mask`?
6. Por que o treino pode ser mais paralelo, mas a geracao continua sequencial?

### Pratica com AI

Use a AI para:

- explicar `Query`, `Key` e `Value` com analogias diferentes e criticar onde cada analogia falha
- comparar `encoder-only`, `encoder-decoder` e `decoder-only`
- mostrar como o mesmo token muda de representacao quando o contexto muda
- simular o fluxo `texto -> tokens -> embeddings -> positional information -> Transformer -> logits`

### Exercicio de consolidacao

Desenhe, no papel ou em texto, este fluxo:

- tokens
- embeddings
- positional information
- self-attention
- causal mask
- feed-forward network
- logits
- decoding

Depois explique o desenho como se estivesse ensinando alguem que nunca viu os termos antes.

### Exercicio diagnostico

Rebata a frase:

> "Se o modelo tem attention, ele lembra qualquer parte do texto igualmente bem."

Sua resposta deve usar:

- custo computacional
- limites de contexto
- diferenca entre poder acessar e usar bem a informacao

## Falhas comuns

- apresentar `Q`, `K` e `V` como jargao sem explicar funcao
- falar de `attention` sem explicar contexto
- esquecer que ordem precisa ser representada
- ignorar a `causal mask` em modelos generativos
- confundir logits com texto final
- tratar o bloco Transformer como se fosse uma unica operacao
- dizer que o modelo processa tudo em paralelo e concluir errado que a geracao tambem e paralela

## Checklist de dominio

- consigo explicar por que sequencia e ordem importam
- consigo explicar como self-attention atualiza a representacao de um token
- consigo descrever `Query`, `Key` e `Value` de forma funcional
- consigo explicar por que o modelo precisa de `positional information`
- consigo explicar por que LLMs gerativos usam `causal mask`
- consigo distinguir Transformer, logits e decoding
- consigo explicar a diferenca entre paralelismo de treino e geracao autoregressiva

## Referencia do acervo

- `avancado/ai-engineering.pdf`
- `intermediario/foundation-of-large-language-models.pdf`
- `avancado/llm-engineers-handbook.pdf`
- Paper Transformer: https://arxiv.org/abs/1706.03762
- Paper RoPE: https://arxiv.org/abs/2104.09864
- Paper ALiBi: https://arxiv.org/abs/2108.12409

Use essas referencias assim:

- `foundation-of-large-language-models.pdf`: base para `self-attention`, `masking`, familias de arquitetura e comportamento autoregressivo
- `ai-engineering.pdf`: impacto arquitetural em sistemas reais
- `llm-engineers-handbook.pdf`: relacao entre arquitetura, inferencia e custo
- `modelos-praticos-de-linguas-grandes.pdf`: apoio para motivacao historica e intuicoes de alto nivel

## Apoio interno opcional

- `llm-under-the-hood/treinamento-llm-por-baixo-do-capo.md`
- `fundamentos/02-intermediario/10-transformers-atencao.md`

# Modulo 04 - Arquitetura Transformer

## Contexto

No modulo anterior, vimos como o texto vira tokens e depois embeddings. O proximo passo e entender como essas representacoes interagem para que o modelo use contexto.

O Transformer e a parte do LLM que pega uma sequencia de vetores e atualiza cada posicao com base nas outras. E isso que permite ao modelo tratar dependencias como referencia, ordem, tema e relacao entre palavras distantes.

## Definicao curta

Transformer e uma arquitetura neural para processar sequencias. Ele combina:

- representacoes vetoriais dos tokens
- informacao de posicao
- mecanismos de atencao
- camadas que refinam essas representacoes ao longo de varios blocos

## Conceitos

### Antes do nome "Transformer": qual problema estamos tentando resolver?

Um LLM recebe uma sequencia, por exemplo:

```text
"O gato subiu no telhado porque ele viu um passaro."
```

Para interpretar `ele`, o modelo precisa relacionar essa palavra a algo anterior no texto. Para prever o proximo token, ele tambem precisa saber:

- quais tokens anteriores sao relevantes
- em que ordem eles apareceram
- que tipo de relacao existe entre eles

Arquiteturas mais antigas, como RNNs e LSTMs, processavam a frase passo a passo. Isso funcionava, mas trazia tres limites praticos:

- a informacao precisava atravessar muitos passos para conectar partes distantes da frase
- o treino era mais dificil de paralelizar
- dependencias longas ficavam mais frageis

O Transformer surgiu para resolver isso de forma mais escalavel.

### Conceito-chave 1: sequencia

Uma **sequencia** e uma lista ordenada de elementos.

No caso de LLMs, esses elementos sao tokens. A ordem importa porque:

- `cachorro mordeu homem` nao e o mesmo que `homem mordeu cachorro`
- uma palavra pode mudar de papel dependendo do que veio antes
- o proximo token depende do contexto acumulado

Ou seja: o modelo nao recebe "um saco de palavras". Ele recebe uma sequencia ordenada.

### Conceito-chave 2: representacao

O modelo nao opera diretamente em palavras. Ele opera em vetores.

Depois da tokenizacao, cada token vira um id, e esse id vira um embedding. Esse embedding e a representacao numerica do token naquele ponto de entrada.

Mas o embedding de entrada ainda nao traz o contexto completo da frase. O trabalho do Transformer e justamente pegar essas representacoes iniciais e transforma-las em representacoes contextualizadas.

### Conceito-chave 3: contexto

**Contexto** e o conjunto de informacoes ao redor de um token que ajudam a interpretar seu papel.

Exemplo:

```text
"banco" em "sentei no banco"
"banco" em "abri conta no banco"
```

O token escrito e o mesmo, mas o contexto muda seu sentido.

O Transformer existe para atualizar a representacao de cada token com base nesse contexto.

### Intuicao geral do fluxo

O fluxo interno, em nivel alto, e:

```text
tokens -> embeddings -> adicionar posicao -> aplicar camadas Transformer -> gerar logits
```

![Fluxo geral do Transformer](./imagens/transformer-fluxo-geral.svg)

### Conceito-chave 4: atencao

**Atencao** e um mecanismo que permite a uma posicao da sequencia medir quais outras posicoes importam mais para ela naquele momento.

Em vez de carregar tudo em um unico estado sequencial, cada token pode "consultar" os outros tokens relevantes.

Na pratica, isso ajuda o modelo a:

- conectar palavras distantes
- resolver referencias como pronomes
- detectar relacoes locais e globais
- redistribuir relevancia dentro da sequencia

Uma forma simples de pensar:

- um token pergunta: "de quem eu preciso para me representar melhor?"
- os outros tokens oferecem pistas
- o modelo mistura mais fortemente as partes consideradas relevantes

### Conceito-chave 5: self-attention

**Self-attention** significa que os tokens de uma mesma sequencia olham uns para os outros.

Isso e diferente de um caso em que uma sequencia consulta outra. Aqui, a propria frase e usada como fonte de contexto.

Exemplo intuitivo:

```text
"Maria guardou o casaco porque estava frio."
```

Ao processar `frio`, o modelo pode atribuir mais peso a `casaco`, `guardou` e `porque` do que a palavras menos informativas para aquela relacao.

![Self-attention em uma sequencia](./imagens/transformer-self-attention.svg)

### Conceito-chave 6: Query, Key e Value

Os termos `Query`, `Key` e `Value` costumam ser jogados sem explicacao. A leitura mais util e funcional e esta:

- `Query`: o que a posicao atual esta procurando
- `Key`: como cada outra posicao se descreve para ser encontrada
- `Value`: qual conteudo cada posicao entrega se for considerada relevante

Analogia curta:

- a `Query` e a pergunta
- a `Key` e a etiqueta usada para comparar
- o `Value` e o conteudo carregado

O modelo compara a `Query` de uma posicao com as `Keys` das outras posicoes. Dessa comparacao surgem pesos de atencao. Esses pesos controlam quanto de cada `Value` entra na representacao final.

O ponto importante nao e decorar a sigla. E entender a funcao:

- primeiro o modelo mede relevancia
- depois ele mistura informacao com base nessa relevancia

### Conceito-chave 7: ordem e posicao

O mecanismo de atencao, sozinho, nao sabe a ordem natural dos tokens.

Se eu entregar os tokens abaixo sem nenhuma pista de posicao:

```text
["gato", "mordeu", "cao"]
["cao", "mordeu", "gato"]
```

o conjunto de palavras e parecido, mas o sentido muda completamente.

Por isso o Transformer precisa de **informacao posicional**. Ela informa ao modelo onde cada token aparece na sequencia.

Sem isso, o modelo saberia quais tokens existem, mas teria dificuldade para distinguir suas ordens e papeis.

### Variantes modernas de informacao posicional

O paper original usava positional encoding absoluto. Em modelos modernos, aparecem outras variantes:

- **RoPE (Rotary Position Embedding)**: injeta posicao nas relacoes de atencao entre tokens. E comum em familias como LLaMA, Mistral e Qwen.
- **ALiBi (Attention with Linear Biases)**: incorpora distancia diretamente no score de atencao, sem usar embedding posicional tradicional.

O que interessa neste modulo nao e decorar cada formula, mas entender o problema resolvido:

- o modelo precisa distinguir ordem
- a forma de codificar posicao afeta comportamento em contexto longo

### Conceito-chave 8: mascara causal

Em um LLM gerador de texto, o modelo precisa prever o proximo token usando apenas o passado.

Se ele pudesse olhar tokens futuros durante a inferencia, haveria vazamento de informacao. O problema deixaria de ser "prever o proximo token" e passaria a ser algo artificialmente facil.

A **mascara causal** e a regra que impede cada posicao de acessar tokens a sua direita.

Exemplo:

```text
entrada: "o ceu esta"
objetivo: prever o proximo token
```

Ao prever depois de `esta`, o modelo pode olhar para `o`, `ceu` e `esta`, mas nao pode olhar para o token que ainda vai ser gerado.

![Mascara causal em decoder-only](./imagens/transformer-causal-mask.svg)

### Conceito-chave 9: decoder-only

Muitos LLMs modernos, como os usados em chat e geracao de texto, sao baseados em arquitetura **decoder-only**.

Isso significa, na pratica:

- a sequencia e processada de forma causal
- cada passo gera logits para o proximo token
- a geracao acontece token por token

Nao confunda com outras familias:

- `encoder-only`: foca em compreender a entrada; comum em classificacao e representacao
- `encoder-decoder`: separa leitura e geracao; comum em traducao e transformacao de texto
- `decoder-only`: foca em gerar continuacoes condicionadas ao contexto anterior

Para LLMs autoregressivos, `decoder-only + mascara causal` e a combinacao central.

### Conceito-chave 10: multi-head attention

Uma unica atencao pode ser limitada. Por isso o bloco usa varias **heads**.

Cada head aprende um padrao proprio de comparacao e mistura. Em termos intuitivos, isso permite que o modelo observe relacoes diferentes em paralelo, como:

- proximidade local
- dependencia gramatical
- referencia entre termos
- estrutura mais global da frase

Nao significa que cada head tenha um "nome humano" fixo. A ideia principal e: varias perspectivas de atencao tornam a representacao mais rica.

### Conceito-chave 11: o bloco Transformer nao e so atencao

Uma explicacao ruim costuma reduzir tudo a "o modelo presta atencao". Isso e incompleto.

Um bloco Transformer normalmente combina:

- camada de self-attention
- conexao residual
- normalizacao
- feed-forward network

O papel dessas partes:

- **self-attention**: mistura informacao entre posicoes
- **residual**: preserva sinal e ajuda treino de redes profundas
- **normalizacao**: estabiliza a distribuicao das ativacoes
- **feed-forward**: transforma cada posicao com mais capacidade nao linear depois da mistura contextual

Ou seja: a atencao decide com quem falar; o resto do bloco ajuda a consolidar e refinar essa informacao.

### Conceito-chave 12: repeticao em camadas

Um Transformer nao tem apenas um bloco. Ele empilha varios blocos.

Cada camada pega representacoes ja contextualizadas pela anterior e refina mais um pouco. Assim, o modelo vai construindo niveis de abstracao:

- relacoes locais nas primeiras camadas
- composicoes mais ricas em camadas posteriores

Isso nao e uma lei rigida, mas e uma intuicao util.

### Do contexto aos logits

Depois de varias camadas, o modelo gera **logits**.

Logits sao pontuacoes brutas para cada token do vocabulario. Eles ainda nao sao a resposta final.

Depois disso, entra a etapa de inferencia/decoding, que decide qual token sai de fato, por exemplo com:

- greedy decoding
- sampling
- temperature
- top-k ou top-p

Portanto:

- Transformer produz representacoes e logits
- decoding transforma logits em decisao de geracao

## Por que esse conceito existe

O Transformer existe porque era preciso uma arquitetura melhor para:

- lidar com dependencias longas
- treinar em larga escala com mais paralelismo
- atualizar representacoes com base no contexto inteiro disponivel

## O que esse conceito explica em sistemas reais

- por que a ordem dos tokens muda o resultado
- por que contexto longo aumenta custo de memoria e computacao
- por que um modelo generativo nao deve ver o futuro
- por que a resposta final depende tanto da arquitetura quanto do decoding

Tambem ajuda a entender por que "mais contexto" nao e gratis: mais tokens significam mais trabalho de atencao e mais custo de inferencia.

## O que esse conceito nao resolve sozinho

Arquitetura Transformer nao resolve sozinha:

- verdade factual
- conhecimento atualizado
- seguranca do sistema
- qualidade do prompt
- qualidade do contexto recuperado em RAG

## Trade-offs do tema

- mais capacidade de relacionar contexto melhora a modelagem, mas aumenta custo
- contexto maior pode ajudar, mas nao elimina degradacao nem erro
- atencao melhora acesso relacional, mas nao equivale a entendimento humano

## Nao confundir com

- attention != bloco Transformer inteiro
- self-attention != qualquer tipo de inteligencia ou compreensao humana
- logits != resposta final
- decoder-only != unico tipo de Transformer existente

## Mapa mental do fluxo

```mermaid
flowchart TD
    A[tokens] --> B[embeddings]
    B --> C[informacao posicional]
    C --> D[self-attention]
    D --> E[residual + normalizacao]
    E --> F[feed-forward]
    F --> G[repeticao em camadas]
    G --> H[logits]
    H --> I[decoding]
```

## Diagnostico aplicado

Se alguem explicar o comportamento de um LLM apenas com "o modelo presta atencao", investigue:

1. a explicacao incluiu posicao, mascara causal e empilhamento de camadas?
2. o problema observado e de arquitetura, de contexto fornecido ou de decoding?
3. a limitacao veio de falta de contexto util ou de custo para processar contexto longo?

Exemplos:

- se o modelo erra o proximo token mesmo com contexto curto e claro, pode haver limite de representacao ou treino
- se ele piora muito em documentos longos, o problema pode envolver janela, custo e degradacao de contexto
- se a resposta parece incoerente apesar de bons logits candidatos, o problema pode estar na estrategia de decoding

## Pratica

### Pratica principal

Responda sem consultar:

1. Qual problema o Transformer resolve melhor do que RNNs/LSTMs?
2. O que significa dizer que um token "usa contexto"?
3. Por que atencao sozinha nao basta para explicar o bloco Transformer?
4. Por que um LLM gerador precisa de informacao posicional?
5. Por que `decoder-only` precisa de mascara causal?

### Pratica com AI

Use a AI para:

- explicar `Query`, `Key` e `Value` com analogias diferentes e criticar onde cada analogia falha
- comparar `encoder-only`, `encoder-decoder` e `decoder-only`
- mostrar como o mesmo token muda de representacao quando o contexto muda
- simular o fluxo `texto -> tokens -> embeddings -> Transformer -> logits -> token`

### Exercicio de consolidacao

Desenhe, no papel ou em texto, este fluxo:

- tokens
- embeddings
- posicao
- self-attention
- mascara causal
- feed-forward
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

- apresentar `Q`, `K` e `V` como jargao sem dizer sua funcao
- falar de attention sem explicar o que e contexto
- esquecer que ordem precisa ser representada
- ignorar a mascara causal em modelos gerativos
- confundir logits com texto final
- tratar o bloco Transformer como se fosse apenas uma unica operacao

## Checklist de dominio

- consigo explicar por que sequencia e ordem importam
- consigo explicar como self-attention atualiza a representacao de um token
- consigo descrever `Query`, `Key` e `Value` de forma funcional
- consigo explicar por que o modelo precisa de informacao posicional
- consigo explicar por que LLMs gerativos usam mascara causal
- consigo distinguir Transformer, logits e decoding

## Referencia do acervo

- `avancado/ai-engineering.pdf`
- `intermediario/foundation-of-large-language-models.pdf`
- `avancado/llm-engineers-handbook.pdf`
- Paper RoPE: https://arxiv.org/abs/2104.09864
- Paper ALiBi: https://arxiv.org/abs/2108.12409

Use essas referencias assim:

- `foundation-of-large-language-models.pdf`: base para self-attention, masking e comportamento autoregressivo
- `ai-engineering.pdf`: impacto arquitetural em sistemas reais
- `llm-engineers-handbook.pdf`: relacao entre arquitetura, inferencia e custo
- `modelos-praticos-de-linguas-grandes.pdf`: apoio para a motivacao historica e intuicoes de alto nivel

## Apoio interno opcional

- `llm-under-the-hood/treinamento-llm-por-baixo-do-capo.md`
- `fundamentos/02-intermediario/10-transformers-atencao.md`

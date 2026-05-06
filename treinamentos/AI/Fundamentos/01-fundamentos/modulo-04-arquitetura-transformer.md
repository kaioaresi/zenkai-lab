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

Uma definicao mais operacional:

> Um Transformer e uma pilha de blocos que repetidamente faz cada posicao da sequencia perguntar "quais outras posicoes ajudam a melhorar minha representacao agora?", mistura essas informacoes com pesos aprendidos e depois refina o vetor resultante com uma pequena rede neural aplicada a cada posicao.

Essa frase tem quatro ideias importantes:

- `pilha`: uma unica passada de atencao nao basta; o modelo refina representacoes em profundidade
- `cada posicao`: o calculo acontece para todos os tokens, nao apenas para a palavra "principal"
- `pesos aprendidos`: o comportamento vem do treinamento, nao de regras escritas manualmente
- `representacao`: o Transformer nao cospe texto diretamente; ele atualiza vetores que depois viram logits

## Conceitos

### Zenkai Level Zero: o que precisa estar claro antes de continuar

Use este modulo com uma regra simples: nunca trate o Transformer como uma entidade que "le a frase". Ele manipula matrizes.

Antes de entrar nos componentes, fixe quatro pressupostos:

- texto ja virou uma sequencia de ids
- ids ja viraram vetores de embeddings
- ordem precisa ser adicionada ou codificada de alguma forma
- cada camada transforma uma matriz `sequencia x dimensao`

Se a frase tem 6 tokens e cada vetor tem 4 dimensoes, a entrada conceitual do bloco parece uma tabela:

```text
token          vetor simplificado
"Maria"        [ 0.2, -0.7,  0.1,  0.9]
"guardou"      [-0.1,  0.4,  0.8, -0.3]
"o"            [ 0.6,  0.1, -0.2,  0.0]
"casaco"       [ 0.3, -0.5,  0.7,  0.2]
"porque"       [-0.4,  0.3,  0.1,  0.5]
"chovia"       [ 0.8, -0.2,  0.6, -0.1]
```

O bloco Transformer nao troca esses vetores por palavras. Ele produz outra tabela do mesmo formato geral, mas com vetores mais contextualizados.

Esse e o ponto de partida: uma camada entra com vetores, sai com vetores melhores.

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

Agora observe um caso mais sutil:

```text
"O trofeu nao coube na mala porque era grande."
"O trofeu nao coube na mala porque era pequena."
```

Na primeira frase, `grande` provavelmente descreve `trofeu`. Na segunda, `pequena` provavelmente descreve `mala`.

O desafio nao e apenas "lembrar palavras anteriores". O desafio e reconstruir relacoes. O modelo precisa comparar pistas de concordancia, semantica, ordem e plausibilidade estatistica. O Transformer foi desenhado para tornar essas comparacoes diretas e repetidas ao longo das camadas.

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

Uma analogia util e uma mesa de reuniao.

Cada token esta sentado com uma ficha incompleta sobre si. Em cada rodada, um token pode consultar os outros: "quem aqui tem informacao que melhora minha ficha?". Alguns respondem com conteudo muito relevante, outros quase nada. No fim da rodada, a ficha do token e reescrita com uma mistura ponderada das respostas.

Onde a analogia falha:

- tokens nao tem intencao
- a pergunta nao e texto natural, e um vetor
- a relevancia nao e uma decisao consciente, e um produto escalar seguido de normalizacao
- uma cabeca de atencao nao precisa produzir uma explicacao humana limpa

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

### O calculo minimo da atencao

Sem entrar em algebra pesada, o nucleo do Transformer pode ser resumido assim:

```text
Attention(Q, K, V) = softmax((Q K^T) / sqrt(d_k)) V
```

Leia da esquerda para a direita:

- `Q K^T`: compara cada pergunta com cada etiqueta
- `/ sqrt(d_k)`: evita scores grandes demais quando a dimensao cresce
- `softmax`: transforma scores em pesos que somam 1 em cada linha
- `... V`: mistura os conteudos usando esses pesos

Exemplo conceitual para uma posicao:

```text
token atual: "pequena"

scores antes do softmax:
"trofeu"  -> 1.1
"mala"    -> 3.8
"porque"  -> 0.4

pesos depois do softmax, simplificados:
"trofeu"  -> 0.06
"mala"    -> 0.90
"porque"  -> 0.04
```

A nova representacao de `pequena` receberia muito mais informacao associada a `mala` do que a `trofeu`. Em outra camada, outra cabeca ou outro contexto, esse padrao pode mudar.

Importante: esses pesos nao sao uma garantia de explicabilidade perfeita. Eles mostram uma rota de mistura de informacao dentro daquele calculo, mas o comportamento final depende de muitas camadas, muitas cabecas, FFNs, normalizacao, treino e decoding.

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

Pense em multi-head attention como varios filtros trabalhando no mesmo paragrafo:

- uma head pode favorecer relacoes de curto alcance
- outra pode capturar dependencia entre sujeito e verbo
- outra pode rastrear entidades mencionadas antes
- outra pode carregar sinais de formato, delimitadores ou padroes de codigo

Essa lista e apenas uma intuicao. Em modelos reais, heads podem ser redundantes, especializadas, difusas ou dificeis de interpretar. O ganho vem de permitir que o modelo projete a mesma sequencia em subespacos diferentes, calcule atencoes diferentes e depois combine tudo.

Fluxo simplificado:

```text
entrada X
  -> head 1: Attention(Q1, K1, V1)
  -> head 2: Attention(Q2, K2, V2)
  -> head 3: Attention(Q3, K3, V3)
  -> concatenacao
  -> projecao final
```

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

Uma forma mais precisa de ver o bloco:

```text
entrada X
  -> normalizacao
  -> self-attention
  -> soma residual com X
  -> normalizacao
  -> feed-forward network
  -> soma residual
  -> saida contextualizada
```

Dependendo da arquitetura, a normalizacao pode aparecer antes ou depois das subcamadas (`pre-norm` ou `post-norm`). Para fundamentos, o essencial e entender os papeis:

- a atencao mistura informacao entre tokens
- a FFN transforma a informacao dentro de cada posicao
- as conexoes residuais preservam caminhos de sinal
- a normalizacao estabiliza a escala dos vetores

### Conceito-chave 11.1: a FFN e a oficina interna do bloco

Depois que a atencao trouxe informacao de outras posicoes, a `feed-forward network` trabalha posicao por posicao.

Isso parece estranho no inicio: se ela nao mistura tokens, por que importa tanto?

Porque depois da atencao, cada posicao ja contem uma mistura contextual. A FFN pega esse vetor enriquecido e aplica transformacoes nao lineares. E como se a atencao trouxesse materiais para a bancada, e a FFN fizesse a usinagem local.

Em muitos Transformers, a FFN expande temporariamente a dimensao do vetor e depois comprime de volta:

```text
d_model -> d_ff -> d_model
```

Exemplo conceitual:

```text
vetor de 768 dimensoes
  -> expansao para 3072 dimensoes
  -> ativacao nao linear
  -> retorno para 768 dimensoes
```

Esse componente carrega grande parte da capacidade parametrica do modelo. Por isso, reduzir Transformer a attention apaga uma parte central da arquitetura.

### Conceito-chave 11.2: Mixture of Experts (MoE)

Nem todo Transformer moderno usa a mesma FFN densa em todos os tokens.

Em uma arquitetura `Mixture of Experts`, ou `MoE`, o modelo possui varios blocos especialistas, normalmente parecidos com FFNs, e um roteador escolhe quais especialistas processam cada token.

Intuicao:

```text
token contextualizado
  -> roteador calcula afinidade com especialistas
  -> seleciona top-k especialistas
  -> especialistas escolhidos processam o token
  -> saidas sao combinadas
```

A ideia central e separar:

- parametros totais do modelo
- parametros ativados por token

Um modelo MoE pode ter muitos parametros totais, mas ativar apenas uma parte deles para cada token. Isso permite aumentar capacidade sem aumentar proporcionalmente o custo de inferencia por token.

O trade-off e que MoE troca simplicidade por complexidade operacional:

- o roteamento precisa ser treinado e balanceado
- alguns especialistas podem ficar sobrecarregados
- serving precisa lidar com comunicacao, distribuicao de carga e memoria
- latencia pode variar conforme roteamento e infraestrutura

MoE nao torna o modelo magicamente mais inteligente. Ele e uma estrategia de escala: mais capacidade parametrica com computacao esparsa.

### Conceito-chave 12: repeticao em camadas

Um Transformer nao tem apenas um bloco. Ele empilha varios blocos.

Cada camada pega representacoes ja atualizadas pela anterior e refina mais um pouco. Isso permite construir niveis progressivos de abstracao.

Uma intuicao util:

- camadas iniciais tendem a lidar melhor com padroes mais locais
- camadas posteriores podem consolidar relacoes mais compostas

Isso nao e uma lei fixa por camada, mas ajuda a formar o modelo mental correto.

Uma intuicao criativa: cada camada reescreve o "prontuario" de cada token.

No inicio, `banco` e apenas um token com um vetor aprendido. Depois de algumas camadas, o vetor pode carregar pistas de que estamos falando de assento, instituicao financeira, margem de rio ou estrutura de dados. Camadas posteriores podem compor essa pista com intencao da pergunta, formato esperado da resposta e padroes de linguagem aprendidos.

O token nao vira uma definicao no dicionario. Ele vira um vetor cada vez mais condicionado pelo contexto.

### Conceito-chave 12.1: representacao contextual nao e memoria perfeita

Quando dizemos que o token "incorpora contexto", nao significa que ele copiou todo o prompt para dentro de si.

Significa que seu vetor foi atualizado por operacoes que tiveram acesso ao contexto permitido. Isso tem limites:

- informacao pode ser diluida ao longo de muitas camadas
- tokens competem por relevancia dentro da atencao
- contexto longo aumenta custo e pode piorar foco
- treinamento e alinhamento influenciam o que o modelo tende a usar

Essa distincao evita uma expectativa errada: "se esta na janela de contexto, o modelo deve usar perfeitamente".

### Conceito-chave 13: treino paralelo, geracao sequencial

Aqui existe uma confusao comum.

O Transformer ajudou muito no treino em GPU porque as operacoes sobre a sequencia podem ser paralelizadas melhor do que em arquiteturas recorrentes.

Mas em modelos `decoder-only`, a geracao ainda e sequencial no tempo:

- no treino, varias posicoes do prefixo podem ser processadas em paralelo sob `causal mask`
- na inferencia, cada novo token depende do token anterior ja escolhido

Entao a arquitetura melhora paralelismo de treino, mas nao elimina a natureza token por token da geracao autoregressiva.

### Conceito-chave 14: custo da atencao

Self-attention compara posicoes com posicoes. Se a sequencia cresce, o numero de pares cresce rapidamente.

Intuicao:

```text
10 tokens   -> 100 pares possiveis
100 tokens  -> 10.000 pares possiveis
1.000 tokens -> 1.000.000 pares possiveis
```

Por isso janelas maiores de contexto sao poderosas, mas caras. Elas pressionam:

- memoria de GPU
- latencia
- throughput
- custo por chamada
- qualidade de recuperacao dentro de prompts longos

Modelos modernos usam varias otimizacoes, como kernels mais eficientes, cache de `Key` e `Value`, variantes de atencao e estrategias de serving. Ainda assim, a ideia fundamental permanece: contexto longo tem preco.

### Conceito-chave 15: KV cache na inferencia

Durante a geracao, o modelo nao precisa recalcular tudo do zero para todos os tokens anteriores a cada novo token.

Ele pode guardar `Keys` e `Values` ja calculados para o prefixo. Isso e chamado de `KV cache`.

Fluxo simplificado:

```text
prompt inicial -> calcula K/V para os tokens do prompt -> guarda no cache
novo token 1   -> calcula Q do token novo e consulta K/V anteriores
novo token 2   -> reutiliza cache anterior e adiciona K/V do token 1
```

Isso reduz trabalho repetido e melhora latencia, mas aumenta uso de memoria conforme a sequencia cresce. Em producao, esse detalhe explica por que conversas longas e muitos usuarios simultaneos pressionam infraestrutura.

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
- por que prompts longos podem falhar mesmo quando "cabem" na janela
- por que serving de LLM precisa gerenciar cache, batch e limite de tokens
- por que arquiteturas MoE podem ter muitos parametros totais sem ativar todos por token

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
- MoE aumenta capacidade com computacao esparsa, mas adiciona complexidade de roteamento e serving

## Nao confundir com

- `attention` != bloco Transformer inteiro
- `self-attention` != inteligencia humana
- `acesso ao contexto` != uso perfeito do contexto
- `attention weights` != explicacao causal completa
- `logits` != resposta final
- `decoder-only` != unico tipo de Transformer
- `paralelismo de treino` != geracao instantanea de todos os tokens
- `context window` != memoria confiavel
- `MoE` != varios modelos independentes conversando
- `parametros totais` != parametros ativados em cada token

## Mapa mental do fluxo

![Etapas detalhadas do pipeline do Transformer](./imagens/arquitetura-transformer.png)

## Diagnostico aplicado

Se alguem explicar o comportamento de um LLM apenas com "o modelo presta atencao", investigue:

1. a explicacao incluiu posicao, `causal mask` e empilhamento de camadas?
2. o problema observado e de arquitetura, de contexto fornecido ou de decoding?
3. a limitacao veio de falta de contexto util, custo de contexto longo ou estrategia de geracao?

Exemplos:

- se o modelo erra mesmo com contexto curto e claro, pode haver limite de representacao, treino ou alinhamento
- se ele piora muito em documentos longos, o problema pode envolver janela, custo e degradacao de contexto
- se a saida parece instavel apesar de candidatos plausiveis, o problema pode estar no decoding

### Sintomas e hipoteses

| Sintoma observado | Hipotese ligada ao Transformer | O que verificar |
|---|---|---|
| Modelo ignora uma instrucao no inicio de um prompt longo | degradacao de foco em contexto longo | reduzir prompt, reposicionar instrucao, estruturar secoes |
| Resposta muda muito com pequenas alteracoes de ordem | representacoes dependem da posicao e do entorno | testar prompts equivalentes com ordem controlada |
| Latencia cresce muito com conversas longas | custo de atencao e KV cache maior | medir tokens de entrada, saida e memoria |
| Modelo parece "saber" a resposta mas escolhe mal | logits plausiveis + decoding inadequado | testar temperatura, top-p, formato e restricoes |
| Modelo usa trecho errado do contexto | acesso nao garante selecao perfeita | melhorar recuperacao, ranking e delimitacao do contexto |

Esse diagnostico e mais util do que dizer "o modelo alucinou". Ele separa arquitetura, contexto, inferencia e produto.

## Pratica

### Pratica principal

Responda sem consultar:

1. Qual problema o Transformer resolve melhor do que RNNs e LSTMs?
2. O que significa dizer que um token "usa contexto"?
3. Por que `attention` sozinha nao basta para explicar o bloco Transformer?
4. Por que um LLM gerador precisa de `positional information`?
5. Por que `decoder-only` precisa de `causal mask`?
6. Por que o treino pode ser mais paralelo, mas a geracao continua sequencial?
7. O que MoE tenta otimizar ao separar parametros totais de parametros ativados por token?

### Pratica com AI

Use a AI para:

- explicar `Query`, `Key` e `Value` com analogias diferentes e criticar onde cada analogia falha
- comparar `encoder-only`, `encoder-decoder` e `decoder-only`
- mostrar como o mesmo token muda de representacao quando o contexto muda
- simular o fluxo `texto -> tokens -> embeddings -> positional information -> Transformer -> logits`
- comparar Transformer denso e Transformer com MoE em termos de capacidade, custo e complexidade operacional

### Exercicio de consolidacao

Desenhe, no papel ou em texto, este fluxo:

- tokens
- embeddings
- positional information
- self-attention
- causal mask
- feed-forward network
- roteamento MoE, quando a arquitetura usar especialistas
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

### The Lab: microscopia de self-attention sem codigo

Escolha uma das frases:

```text
"A chave nao abriu a porta porque estava enferrujada."
"A chave nao abriu a porta porque estava trancada."
```

Entregaveis:

1. liste os tokens principais
2. escolha o token `estava`
3. indique tres tokens que podem influenciar sua interpretacao
4. desenhe uma tabela de pesos ficticios de atencao para cada frase
5. explique por que os pesos deveriam mudar entre as duas frases
6. diga onde a analogia dos pesos falha como explicacao completa

Exemplo de tabela esperada:

```text
frase 1, token "enferrujada":
"chave" -> peso alto
"porta" -> peso baixo ou medio
"abriu" -> peso medio

frase 2, token "trancada":
"porta" -> peso alto
"chave" -> peso baixo ou medio
"abriu" -> peso medio
```

Metricas de sucesso:

- voce explica relacao, nao apenas proximidade textual
- voce menciona posicao e contexto
- voce nao trata attention weight como prova definitiva
- voce conecta o exercicio a logits e decoding no final

### Zenkai Boost: simulador mental de um bloco

Sem usar biblioteca de ML, descreva em pseudocodigo o fluxo de uma camada:

```text
entrada: matriz X com um vetor por token

1. criar Q, K e V a partir de X
2. calcular scores QK^T
3. aplicar mascara causal se for decoder-only
4. aplicar softmax para obter pesos
5. misturar V com os pesos
6. somar residual
7. normalizar
8. aplicar FFN por posicao
9. somar residual
10. devolver nova matriz X
```

O objetivo nao e implementar algebra real. O objetivo e conseguir narrar o ciclo sem cair em "magica".

## Falhas comuns

- apresentar `Q`, `K` e `V` como jargao sem explicar funcao
- falar de `attention` sem explicar contexto
- esquecer que ordem precisa ser representada
- ignorar a `causal mask` em modelos generativos
- confundir logits com texto final
- tratar o bloco Transformer como se fosse uma unica operacao
- dizer que o modelo processa tudo em paralelo e concluir errado que a geracao tambem e paralela
- achar que MoE significa que todos os especialistas rodam para todos os tokens

## Checklist de dominio

- consigo explicar por que sequencia e ordem importam
- consigo explicar como self-attention atualiza a representacao de um token
- consigo descrever `Query`, `Key` e `Value` de forma funcional
- consigo ler a formula `softmax((Q K^T) / sqrt(d_k)) V` como uma sequencia de operacoes
- consigo explicar por que o modelo precisa de `positional information`
- consigo explicar por que LLMs gerativos usam `causal mask`
- consigo explicar o papel da FFN, residual connection e layer normalization
- consigo explicar o que MoE otimiza e quais custos operacionais ele adiciona
- consigo distinguir Transformer, logits e decoding
- consigo explicar a diferenca entre paralelismo de treino e geracao autoregressiva
- consigo explicar por que contexto longo custa caro e por que KV cache ajuda na inferencia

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

# Treinamento: LLM Por Baixo do Capo

Objetivo: entender como um LLM funciona internamente com profundidade media para intermediaria, focando menos em slogans e mais em causalidade tecnica.

Princípio deste material:

- todo conceito relevante deve responder a quatro perguntas
- `por que existe`
- `qual problema resolve`
- `como funciona`
- `onde/quando e utilizado`

Base principal usada:

- `~/Documentos/livros/livros/ia-llms-e-agentes/fundamentos-basicos/modelos-praticos-de-linguas-grandes.pdf`
- `~/Documentos/livros/livros/ia-llms-e-agentes/intermediario/foundation-of-large-language-models.pdf`
- `~/Documentos/livros/livros/ia-llms-e-agentes/avancado/llm-engineers-handbook.pdf`

Base complementar consultada do mesmo acervo:

- materiais de fine-tuning, RAG e agentes do diretório `intermediario` e `avancado`, principalmente para conectar treinamento, inferencia e alinhamento em sistemas reais

Tempo de estudo sugerido: 4h a 6h.

Modo de uso:

1. Leia um modulo por vez.
2. No final de cada conceito, valide se voce consegue responder as quatro perguntas sem olhar.
3. Use as referencias dos PDFs para aprofundar apenas o bloco que ainda nao ficou claro.

![Fluxo de um LLM](./assets/fluxo-llm.svg)

![Atencao causal](./assets/atencao-causal.svg)

## Tese central

Se eu precisasse resumir um LLM em uma frase tecnicamente honesta:

> Um LLM e um modelo probabilistico autoregressivo de proximos tokens, implementado principalmente como Transformer decoder, treinado em larga escala para comprimir regularidades da linguagem e depois reutiliza-las durante a inferencia.

Essa frase ja elimina varios mitos:

- ele nao opera diretamente sobre "ideias"; opera sobre sequencias tokenizadas
- ele nao consulta fatos internos como uma tabela; ele usa pesos distribuidos
- ele nao gera um texto inteiro de uma vez; gera um token por passo
- ele nao aprende primeiro "logica" e depois "linguagem"; ele aprende tudo junto via previsao

## Visao geral do pipeline

O pipeline completo de um LLM generativo pode ser pensado assim:

`texto -> tokenizer -> ids -> embeddings -> Transformer blocks -> logits -> decodificacao -> novo token -> loop`

Cada parte desse fluxo existe por uma razao concreta. O resto do treinamento e basicamente explicar, em profundidade controlada, por que cada uma delas precisou ser inventada.

## Modulo 1. Antes do LLM: qual problema a modelagem de linguagem tenta resolver

### Conceito: modelagem de linguagem

#### Por que existe

Computador nao entende linguagem humana como um humano entende. Se queremos que ele gere, classifique, traduza ou responda perguntas, precisamos primeiro de um mecanismo que atribua estrutura probabilistica ao texto.

#### Qual problema resolve

Modelagem de linguagem resolve o problema de estimar:

- quao provavel e uma sequencia de tokens
- qual token faz mais sentido dado o contexto anterior

Sem isso, nao existe uma base unica para gerar texto, completar frases, seguir instrucoes ou raciocinar verbalmente.

#### Como funciona

Dada uma sequencia `x0, x1, ..., xm`, o modelo estima:

`P(x0, ..., xm) = Π P(xi | x0, ..., x(i-1))`

Em linguagem simples:

- em vez de tentar prever a frase inteira de uma vez
- ele quebra o problema em varias previsoes locais
- cada passo depende do prefixo anterior

Esse truque torna o problema treinavel.

#### Onde/quando e utilizado

- geracao de texto
- autocomplete
- assistentes conversacionais
- traducao generativa
- sumarizacao
- codigo
- modelos multimodais que usam texto como interface final

### Insight importante

LLM nao nasce da ideia de "construir um chatbot". Ele nasce da ideia mais basica e mais geral de `prever sequencias de linguagem`.

### Onde aprofundar nos PDFs

- `foundation-of-large-language-models.pdf`
  - Cap. 2, secao 2.1, especialmente Eqs. 2.1 e 2.2
- `modelos-praticos-de-linguas-grandes.pdf`
  - Cap. 1, panorama historico

## Modulo 2. Tokenizacao: por que o texto precisa ser quebrado

### Conceito: token

#### Por que existe

Redes neurais nao operam diretamente sobre strings arbitrarias. Elas precisam de unidades discretas que possam ser indexadas, contadas e transformadas em vetores.

#### Qual problema resolve

Tokenizacao resolve o problema de converter texto bruto em unidades manipulaveis pelo modelo.

Sem tokenizacao:

- nao existe vocabulario
- nao existe embedding lookup
- nao existe treinamento padronizado

#### Como funciona

O tokenizer pega o texto e o divide em unidades. Essas unidades podem ser:

- palavra
- subpalavra
- caractere
- byte

Nos LLMs modernos, o mais comum e tokenizacao de subpalavras, via familias como:

- `BPE`
- `WordPiece`
- `SentencePiece`

O objetivo nao e linguistico no sentido classico. O objetivo e operacional:

- cobrir bem o texto
- manter vocabulario viavel
- nao explodir o numero de tokens
- lidar com palavras raras e composicoes novas

#### Onde/quando e utilizado

Em qualquer entrada e saida do modelo.

- prompt entra tokenizado
- geracao sai como IDs e depois e detokenizada



### Conceito: por que nao usar so palavras

#### Por que existe

Tokenizar so por palavra parece intuitivo, mas quebra rapido em sistemas reais.

#### Qual problema resolve

Subpalavras existem para resolver:

- vocabulario gigante demais
- palavras raras
- neologismos
- palavras compostas
- linguas com alta variacao morfologica

#### Como funciona

Se a palavra nao existe inteira no vocabulario, ela pode ser decomposta.
Exemplo conceitual:

- `apologizing` pode virar `apolog` + `izing`

Isso reduz o problema de palavras fora do vocabulario.

### Conceitos importantes

**Embeddings**
Representação numérica (vetores) dos tokens.
Transformam IDs discretos em valores contínuos que capturam significado e contexto.

**Logits**
Valores brutos gerados pelo modelo antes de virar probabilidade.
Cada logit representa “o quão provável” um token é, mas ainda não normalizado.

**Softmax (contexto dos logits)**
Função que converte logits em probabilidades (soma = 1).
Permite comparar e escolher o próximo token.

**Sampling (Decoding)**
Estratégia usada para escolher o próximo token com base nas probabilidades.
Pode ser:

- Escolher o mais provável (greedy)
- Ou introduzir aleatoriedade (temperature, top-k, top-p)

**Detokenização**
Processo de converter tokens (ou IDs) de volta para texto legível.
É o último passo antes da resposta ser exibida.

#### Onde/quando e utilizado

- praticamente todos os LLMs de texto atuais
- modelos multilingues
- modelos de codigo

### Conceito: tokenizer como fator de custo

#### Por que existe

Muita gente trata tokenizer como detalhe de implementacao, mas ele muda custo e desempenho.

#### Qual problema resolve

Ele afeta diretamente:

- quantidade de tokens por prompt
- custo por inferencia
- limite efetivo de contexto
- cobertura de linguas e dominios

#### Como funciona

Dois tokenizers diferentes podem decompor o mesmo texto em comprimentos muito diferentes. Isso altera:

- memoria usada
- latencia
- preco de uso
- eficiencia do contexto

#### Onde/quando e utilizado

Em qualquer interação com um modelo de linguagem (LLM), tanto na entrada (input) quanto na saída (output).

- O prompt é tokenizado, convertido em tokens e depois em IDs numéricos, que são transformados em embeddings para processamento pelo modelo
- A geração não sai diretamente como IDs prontos: o modelo produz logits (pontuações), que são convertidos em probabilidades; a partir disso, um token é selecionado (sampling), gerando um ID
- O ID selecionado é então detokenizado, sendo convertido novamente para texto legível

```mermaid
flowchart LR
    A[Texto de entrada] --> B[Tokenização]
    B --> C[Tokens]
    C --> D[Token IDs]
    D --> E[Embeddings]

    E --> F[Transformer Layers]
    F --> G[Logits]

    G --> H[Softmax]
    H --> I[Distribuição de Probabilidade]

    I --> J[Sampling / Decoding Strategy]
    J --> K[Seleção do próximo Token ID]

    K --> L[Detokenização]
    L --> M[Texto de saída]

    M -->|Loop até condição de parada| B
```

### Checkpoint

Se voce entendeu tokenizacao de verdade, entendeu que "limite de contexto de 128k" so faz sentido quando lembramos que isso e `128k tokens`, nao `128k palavras`.

### Onde aprofundar nos PDFs

- `modelos-praticos-de-linguas-grandes.pdf`
  - Cap. 2 inteiro
  - "Como os Tokenizers preparam as entradas"
  - "Palavra versus Subpalavra versus Caractere versus Byte"
  - "Comparacao de tokenizadores LLM treinados"

## Modulo 3. Embeddings: por que IDs nao bastam

### Conceito: embedding de token

#### Por que existe

IDs sao simbolos discretos. O modelo precisa de representacoes continuas para aprender similaridade, padroes e composicoes.

#### Qual problema resolve

Embedding resolve o problema de transformar uma unidade simbolica em um vetor aprendivel.

Sem embedding:

- token `cachorro` e token `gato` seriam so numeros arbitrarios
- o modelo nao teria um espaco onde proximidade e direcao possam carregar informacao

#### Como funciona

Cada token ID indexa uma linha em uma matriz de embeddings.
Essa linha vira um vetor denso.

Esse vetor:

- comeca aleatorio
- e ajustado durante o treino
- passa a carregar regularidades uteis

#### Onde/quando e utilizado

- entrada do modelo
- saida intermediaria de varios blocos
- modelos de representacao e de geracao

```mermaid
flowchart LR
    A["Texto bruto"] --> B["Tokenização"]
    B --> C["Token IDs"]

    C --> D["Embedding Lookup\n(vocab_size x dim)"]
    D --> E["Vetores densos"]

    E --> F["Transformer Blocks\n(attention + MLP)"]

    F --> G["Hidden States"]

    G --> H["Projeção para vocabulário"]
    H --> I["Logits"]

    I --> J["Softmax"]
    J --> K["Probabilidades"]

    K --> L["Sampling"]
    L --> M["Token ID escolhido"]

    M --> N["Detokenização"]
    N --> O["Texto gerado"]
```

### Conceito: embedding contextualizado

#### Por que existe

Embeddings estaticos, como nos modelos antigos tipo word2vec, sao limitados.
Uma palavra como `banco` pode significar instituicao financeira ou margem de rio.

#### Qual problema resolve

Embeddings contextualizados resolvem ambiguidade semantica local.

#### Como funciona

O embedding inicial do token e apenas o ponto de partida.
Depois que ele passa pelos blocos Transformer, cada posicao ganha uma representacao contextualizada.

Logo:

- o token de entrada e o mesmo
- a representacao final depende do contexto

#### Onde/quando e utilizado

- entendimento semantico
- desambiguacao
- classificacao
- recuperacao semantica
- NER
- geracao de texto melhor condicionada

### Conceito: embeddings posicionais

#### Por que existe

A atencao pura nao tem nocao natural de ordem.
Sem um mecanismo adicional, a sequencia `A B C` e os elementos dela poderiam ser tratados como um conjunto sem posicao clara.

#### Qual problema resolve

Embeddings posicionais resolvem o problema de informar ao modelo:

- onde cada token esta
- quem vem antes
- distancias relativas

#### Como funciona

O embedding de entrada normalmente combina:

- embedding do token
- embedding posicional

Em modelos mais modernos, muitas vezes usa-se `RoPE`.

### Conceito: RoPE (Rotary Positional Embedding)

#### Por que existe

Posicionamento absoluto simples funciona, mas apresenta limitacoes em generalizacao para contextos longos e em captura de relacoes relativas.

#### Qual problema resolve

RoPE foi adotado para melhorar a forma como o modelo representa ordem e relacao posicional, especialmente em cenarios de sequencias maiores.

#### Como funciona

Em termos intuitivos, RoPE aplica uma transformacao rotacional nas componentes das representacoes de atencao, fazendo com que a informacao de posicao seja incorporada de forma mais natural no produto entre queries e keys.

Nao precisa memorizar a formula para entender a ideia:

- ele codifica posicao no proprio mecanismo de atencao
- favorece melhor tratamento de distancia relativa

#### Onde/quando e utilizado

- muitos LLMs modernos
- especialmente quando contexto mais longo e importante

### Checkpoint

Se voce entendeu embeddings, voce entendeu por que o modelo nao manipula texto diretamente, mas tambem por que ele consegue capturar semantica em vez de so simbolos.

### Onde aprofundar nos PDFs

- `modelos-praticos-de-linguas-grandes.pdf`
  - Cap. 2 inteiro
  - "Criando embeddings de palavras contextualizadas"
  - "Embeddings posicionais (RoPE)"
- `foundation-of-large-language-models.pdf`
  - Cap. 2, secao 2.1.1
  - referencias a positional embeddings e rotary embeddings

## Modulo 4. Transformer decoder: por que essa arquitetura venceu

### Conceito: por que saiu-se de RNN para Transformer

#### Por que existe

Antes do Transformer, sequencias eram modeladas principalmente com RNNs e variantes como LSTM.

#### Qual problema resolve

Transformer surge para atacar gargalos graves das arquiteturas recorrentes:

- dificuldade em paralelizar treino
- perda de eficiencia em dependencias longas
- caminho longo entre tokens distantes

#### Como funciona

Em vez de processar token por token de forma estritamente recorrente, o Transformer usa camadas baseadas em atencao e feedforward, permitindo:

- processamento paralelo no treino
- interacao mais direta entre posicoes

#### Onde/quando e utilizado

- praticamente todo LLM generativo dominante
- texto, codigo, multimodal e sistemas foundation model em geral

### Conceito: decoder-only

#### Por que existe

Para geracao autoregressiva, nao precisamos necessariamente de um encoder-decoder completo.

#### Qual problema resolve

Arquitetura decoder-only simplifica a modelagem de geracao do proximo token em fluxo unico.

#### Como funciona

Cada posicao:

- recebe representacoes do prefixo
- nao olha para o futuro
- produz distribuicao sobre o proximo token

#### Onde/quando e utilizado

- GPT e familia
- Llama
- Mistral
- varios chat models atuais

### Conceito: bloco Transformer

#### Por que existe

Precisamos de uma unidade repetivel que:

- misture contexto entre tokens
- refina a representacao local de cada posicao

#### Qual problema resolve

O bloco resolve dois problemas complementares:

- `self-attention`: acesso ao contexto relevante
- `feedforward`: transformacao nao linear rica na representacao de cada posicao

#### Como funciona

Cada bloco tem, em alto nivel:

1. normalizacao
2. self-attention
3. conexao residual
4. nova normalizacao
5. feedforward
6. nova conexao residual

O residual existe para facilitar treino profundo e preservar fluxo de gradiente.

#### Onde/quando e utilizado

- em pilhas profundas de dezenas ou centenas de blocos

### Conceito: LayerNorm, RMSNorm, GeLU e SwiGLU

#### Por que existem

Quando o modelo cresce, treinar fica instavel e caro.
Esses componentes existem para melhorar estabilidade, capacidade e eficiencia.

#### Qual problema resolvem

- `LayerNorm` e `RMSNorm`: estabilizam magnitudes e treinamento
- `GeLU` e `SwiGLU`: tornam a parte feedforward mais expressiva

#### Como funcionam

- `RMSNorm` simplifica a normalizacao e e muito usada em LLMs recentes
- `GeLU` e uma ativacao suave
- `SwiGLU` usa mecanismo gated, geralmente mais forte que MLP simples em varios modelos modernos

#### Onde/quando e utilizados

- `RMSNorm`: LLaMA e varios derivados
- `SwiGLU`: PaLM, LLaMA e familia
- `GeLU`: GPT-3, BERT, BLOOM e outros

### Checkpoint

Se voce entendeu este modulo, voce ja entende por que o Transformer nao e apenas "uma rede com atencao", mas uma arquitetura deliberadamente montada para escalar.

### Onde aprofundar nos PDFs

- `foundation-of-large-language-models.pdf`
  - secao 2.1.1, pp. 38-40
  - secao 2.2.2, pp. 58-60
- `modelos-praticos-de-linguas-grandes.pdf`
  - Cap. 3, "Dentro do bloco do transformador"
  - trecho sobre `RMSNorm` e `SwiGLU`

## Modulo 5. Atencao: por que ela existe e o que realmente faz

### Conceito: self-attention

#### Por que existe

Uma representacao local do token atual muitas vezes nao basta.
Para prever o proximo token ou interpretar um token atual, o modelo precisa consultar outras partes da sequencia.

#### Qual problema resolve

Self-attention resolve o problema de dependencias contextuais:

- referencia pronominal
- concordancia
- estrutura sintatica
- dependencias semanticas distantes

#### Como funciona

Cada token gera:

- `Q`: o que procura
- `K`: como pode ser encontrado
- `V`: o conteudo que oferece

O mecanismo compara queries com keys para medir relevancia e usa values para transferir informacao.

Forma compacta:

`Attention(Q,K,V) = softmax(QK^T / sqrt(d) + mask) V`

Leitura intuitiva:

- score alto -> esta posicao e relevante para a outra
- score baixo -> pouca influencia

#### Onde/quando e utilizado

- em todo bloco Transformer
- em encoder-only, decoder-only e encoder-decoder

### Conceito: multi-head attention

#### Por que existe

Uma unica forma de atencao tende a ser limitada demais.

#### Qual problema resolve

Permite que o modelo observe diferentes tipos de relacao em paralelo.

#### Como funciona

O espaco de representacao e dividido em cabecas diferentes.
Cada cabeca aprende um padrao de atencao diferente e depois os resultados sao combinados.

#### Onde/quando e utilizado

- todo Transformer moderno

### Conceito: causal mask

#### Por que existe

No treino autoregressivo, seria trapaça deixar uma posicao ver o token futuro que ela deveria prever.

#### Qual problema resolve

Evita vazamento de informacao do futuro.

#### Como funciona

Ao calcular atencao na posicao `t`, o mask bloqueia acesso a posicoes `> t`.

#### Onde/quando e utilizado

- decoder-only generativo
- qualquer treinamento de causal language modeling

### Conceito: por que treino paraleliza mas inferencia nao

#### Por que existe

E uma das perguntas mais importantes em sistemas LLM.

#### Qual problema resolve

Explica por que treinar e uma coisa e servir modelo e outra.

#### Como funciona

No treino:

- conhecemos toda a sequencia
- calculamos muitas posicoes ao mesmo tempo
- a mascara causal garante legitimidade estatistica

Na inferencia:

- o token seguinte ainda nao existe
- entao o modelo precisa esperar o resultado atual para seguir

#### Onde/quando e utilizado

- entendimento de custos
- planejamento de latencia
- engenharia de serving

### Checkpoint

Se voce entendeu atencao, entendeu o principal mecanismo que fez o Transformer escalar melhor para linguagem.

### Onde aprofundar nos PDFs

- `modelos-praticos-de-linguas-grandes.pdf`
  - "A camada de atencao num relance"
  - "Como e calculada a atencao"
- `foundation-of-large-language-models.pdf`
  - formulas 2.6 a 2.11

## Modulo 6. Feedforward: a parte menos glamourosa e mais importante do que parece

### Conceito: FFN

#### Por que existe

Se a atencao so mistura informacao, ainda falta uma parte que transforme profundamente a representacao.

#### Qual problema resolve

A FFN resolve o problema de aumentar capacidade de transformacao por posicao, introduzindo nao linearidade e espaco de computacao interna.

#### Como funciona

Depois da atencao, cada posicao passa por uma pequena rede neural independente por token.
Ela normalmente:

- expande dimensionalidade
- aplica ativacao
- projeta de volta

Intuicao util:

- attention escolhe de onde puxar contexto
- FFN decide como reescrever e consolidar esse contexto

#### Onde/quando e utilizado

- em todos os blocos Transformer

### Checkpoint

Se voce ignorar a FFN, vai superestimar atencao e subestimar a capacidade real do modelo.

### Onde aprofundar nos PDFs

- `foundation-of-large-language-models.pdf`
  - secao 2.2.2.2
- `modelos-praticos-de-linguas-grandes.pdf`
  - "Dentro do bloco do transformador"

## Modulo 7. Pre-treino: como o modelo aprende de verdade

### Conceito: causal language modeling

#### Por que existe

Precisamos de um objetivo de treino simples, geral e escalavel.

#### Qual problema resolve

Ele permite usar texto bruto em escala massiva sem rotulacao manual detalhada.

#### Como funciona

Para cada posicao, o modelo tenta prever o proximo token correto.
O erro entre distribuicao prevista e token gold atualiza os pesos.

#### Onde/quando e utilizado

- pre-treino de GPT-like models
- base de muitos LLMs generativos

### Conceito: por que esse objetivo funciona tao bem

#### Por que existe

Parece simples demais para produzir comportamento sofisticado.

#### Qual problema resolve

Mostra como um objetivo local produz conhecimento global.

#### Como funciona

Para prever bem o proximo token em escala, o modelo precisa internalizar:

- sintaxe
- relacoes semanticas
- fatos recorrentes
- estilos de escrita
- padroes de resolucao textual de problemas

Ou seja: o objetivo nao manda "aprenda logica".
Mas muitas regularidades necessarias para prever texto obrigam o modelo a aprender estruturas que se parecem com raciocinio.

#### Onde/quando e utilizado

- foundation models
- modelos base antes de alinhamento

### Conceito: dados de treino

#### Por que existe

Modelo bom nao sai apenas de arquitetura boa.

#### Qual problema resolve

Dados resolvem a fonte da experiencia estatistica do modelo.

#### Como funciona

LLMs usam massas enormes de:

- webpages
- livros
- Wikipedia
- papers
- codigo
- dialogos

Mas quantidade sem curadoria nao basta.
Qualidade, diversidade, vies e privacidade entram forte aqui.

#### Onde/quando e utilizado

- desenho de foundation model
- decisao de benchmark
- discussoes de vies, seguranca e generalizacao

### Conceito: scaling laws

#### Por que existe

Treinar LLM em escala custa muito caro. Precisamos saber como investir melhor computacao.

#### Qual problema resolve

Scaling laws ajudam a responder:

- aumentar dados ajuda quanto
- aumentar parametros ajuda quando
- qual combinacao e mais eficiente

#### Como funciona

Empiricamente, certas relacoes entre tamanho do modelo, dados e compute seguem curvas previsiveis de melhoria, ao menos em determinadas faixas.

#### Onde/quando e utilizado

- planejamento de treino
- estimativa de custo-beneficio
- estrategia de pesquisa e produto

### Checkpoint

Se voce entendeu pre-treino, entendeu que o poder do LLM nao vem de "regras inseridas", mas de compressoes estatisticas massivas.

### Onde aprofundar nos PDFs

- `foundation-of-large-language-models.pdf`
  - secao 2.1.2
  - secao 2.2 inteira
- `modelos-praticos-de-linguas-grandes.pdf`
  - Cap. 3, entradas e saídas do LLM

## Modulo 8. Decodificacao: por que logits nao viram resposta automaticamente

### Conceito: logits

#### Por que existe

A saida crua do modelo nao e uma palavra pronta.

#### Qual problema resolve

Logits representam os scores internos para cada token do vocabulario.

#### Como funciona

Depois dos blocos Transformer, a ultima representacao relevante e projetada para o tamanho do vocabulario.
Resultado:

- um score por token candidato

Depois aplicamos `softmax` para obter probabilidades.

#### Onde/quando e utilizado

- em cada passo de geracao

### Conceito: decodificacao

#### Por que existe

Mesmo com distribuicao de probabilidade, ainda precisamos decidir qual token sai.

#### Qual problema resolve

Traduz distribuicao em escolha concreta.

#### Como funciona

As estrategias mais comuns sao:

- `greedy`: escolhe o mais provavel
- `sampling`: amostra da distribuicao
- `top-k`: restringe aos k mais provaveis
- `top-p`: restringe ao menor conjunto que soma probabilidade p
- `temperature`: achata ou afia a distribuicao

#### Onde/quando e utilizado

- criatividade alta: sampling com temperatura e top-p
- respostas deterministicas: greedy ou temperatura baixa
- codigo e formatacao rigida: geralmente menor aleatoriedade

### Checkpoint

O comportamento do modelo em producao depende nao apenas do modelo em si, mas tambem do algoritmo de decodificacao.

### Onde aprofundar nos PDFs

- `modelos-praticos-de-linguas-grandes.pdf`
  - Cap. 3, trecho de selecao de token

## Modulo 9. Inferencia: por que servir LLM e um problema de sistemas

### Conceito: KV cache

#### Por que existe

Na geracao token a token, sem cache o modelo recalcularia repetidamente o historico inteiro.

#### Qual problema resolve

Reduz custo computacional repetido durante a inferencia autoregressiva.

#### Como funciona

O modelo armazena `Keys` e `Values` de tokens ja processados.
Quando chega o proximo passo:

- recalcula apenas o necessario do token novo
- reutiliza estados antigos

#### Onde/quando e utilizado

- qualquer inferencia autoregressiva de LLM
- especialmente contextos longos

### Conceito: long context

#### Por que existe

Aplicacoes reais frequentemente precisam de:

- documentos longos
- historico conversacional
- contexto de ferramentas
- bases recuperadas via RAG

#### Qual problema resolve

Permite condicionar o modelo em mais informacao.

#### Como funciona

Mais tokens entram no prefixo, mas isso aumenta:

- consumo de memoria
- latencia
- custo de atencao

#### Onde/quando e utilizado

- analise documental
- copilots
- atendimento
- RAG

### Conceito: FlashAttention

#### Por que existe

A atencao padrao e cara em memoria e IO.

#### Qual problema resolve

Melhora eficiencia de calculo da atencao reduzindo movimentacao entre memoria lenta e memoria rapida.

#### Como funciona

Implementa a atencao em blocos otimizados, explorando melhor SRAM/GPU e evitando materializar tudo de forma ineficiente.

#### Onde/quando e utilizado

- treino e inferencia otimizados em GPU
- stacks modernos de serving

### Conceito: MQA e GQA

#### Por que existem

Multi-head attention completa e poderosa, mas cara, especialmente para cache e inferencia.

#### Qual problema resolvem

Reduzem custo de memoria e throughput associado a armazenar e manipular muitas chaves/valores por cabeca.

#### Como funcionam

- `MQA`: varias queries compartilham um conjunto menor de keys/values
- `GQA`: compromisso intermediario entre MHA e MQA

#### Onde/quando e utilizados

- modelos voltados a serving eficiente
- inferencia com contexto grande

### Conceito: quantizacao

#### Por que existe

Modelos grandes ocupam muita memoria e exigem muito hardware.

#### Qual problema resolve

Quantizacao reduz representacao numerica de pesos e, as vezes, ativacoes.

#### Como funciona

Em vez de manter tudo em FP16/BF16/FP32, convertemos para formatos menores:

- INT8
- 4-bit
- variantes especializadas

Isso pode:

- reduzir VRAM
- permitir deploy em hardware menor
- aumentar throughput

Mas existe trade-off:

- possivel perda de qualidade
- necessidade de esquemas melhores para lidar com outliers

#### Onde/quando e utilizado

- inferencia edge
- laboratorio local
- serving custo-eficiente
- fine-tuning eficiente via QLoRA

### Checkpoint

Se voce entendeu inferencia, voce entende por que "modelo bom" e so metade do problema. A outra metade e `como fazer esse modelo responder rapido, barato e de forma estavel`.

### Onde aprofundar nos PDFs

- `modelos-praticos-de-linguas-grandes.pdf`
  - "Acelerar a geracao atraves do armazenamento em cache de chaves e valores"
  - "Atencao mais eficiente"
  - "Embeddings posicionais (RoPE)"
- `foundation-of-large-language-models.pdf`
  - secao 2.3
  - indice para `KV cache`, `grouped query attention`, `multi-query attention`
- `llm-engineers-handbook.pdf`
  - `Optimized attention mechanisms`
  - `Model quantization`
  - `Throughput and latency`

## Modulo 10. Fine-tuning: por que o modelo base nao basta

### Conceito: instruction fine-tuning ou SFT

#### Por que existe

Pre-treino ensina o modelo a continuar texto. Isso nao garante que ele siga instrucoes do jeito esperado por usuarios.

#### Qual problema resolve

SFT ajusta o comportamento do modelo para:

- responder no formato desejado
- seguir instrucoes
- dialogar
- se especializar em dominio

#### Como funciona

Treinamos em pares:

- entrada
- saida desejada

Na formulacao de LLM, concatenamos prompt e resposta e computamos perda apenas na parte da resposta.

#### Onde/quando e utilizado

- chat models
- copilots especializados
- ajuste de estilo
- tasks específicas

### Conceito: PEFT, LoRA e QLoRA

#### Por que existem

Fazer full fine-tuning de um LLM grande custa caro demais para a maioria dos times.

#### Qual problema resolvem

Permitem ajustar o modelo sem atualizar todos os parametros.

#### Como funcionam

- `LoRA`: injeta matrizes de baixa rank em pontos especificos, tipicamente projeções lineares
- `QLoRA`: combina LoRA com modelo quantizado para caber em menos VRAM

#### Onde/quando e utilizados

- fine-tuning acessivel
- laboratorios pequenos
- adaptacoes rapidas de dominio

### Conceito: quando usar SFT

#### Quando faz sentido

- formato de resposta importa muito
- dominio e estilo sao consistentes
- voce tem bons pares entrada-saida

#### Quando nao e suficiente

- quando o problema principal e falta de conhecimento atualizado
- quando a resposta deve se apoiar em fonte externa especifica

Nesse caso, muitas vezes `RAG` e melhor do que tentar "ensinar tudo por fine-tuning".

### Checkpoint

SFT muda comportamento observavel muito mais facilmente do que muda profundamente a base de conhecimento do modelo.

### Onde aprofundar nos PDFs

- `foundation-of-large-language-models.pdf`
  - secao 2.1.3
  - secao 4.2
- `modelos-praticos-de-linguas-grandes.pdf`
  - parte de treinamento e PEFT
- `llm-engineers-handbook.pdf`
  - capítulo de fine-tuning e técnicas parameter-efficient

## Modulo 11. Alinhamento: por que um chat model e diferente de um modelo base

### Conceito: alinhamento

#### Por que existe

Mesmo depois do SFT, o modelo pode:

- responder de forma pouco util
- ser inseguro
- ignorar preferencia humana
- escolher respostas tecnicamente corretas mas mal calibradas para uso humano

#### Qual problema resolve

Alinhamento busca aproximar comportamento do modelo de preferências humanas desejadas.

#### Como funciona

Existem varias rotas, mas a principal historicamente foi:

- SFT
- coleta de preferencias humanas
- ajuste por RLHF

#### Onde/quando e utilizado

- chat assistants
- produtos consumer
- enterprise assistants
- sistemas com exigencia de comportamento controlado

### Conceito: RLHF

#### Por que existe

Para muitos problemas, humanos nao conseguem escrever facilmente a resposta ideal, mas conseguem reconhecer qual de duas respostas e melhor.

#### Qual problema resolve

Transforma preferencia humana comparativa em sinal de treino.

#### Como funciona

Pipeline simplificado:

1. treina-se uma policy inicial com pre-treino + SFT
2. o modelo gera varias respostas candidatas
3. humanos ranqueiam ou escolhem melhores respostas
4. treina-se um `reward model`
5. ajusta-se a policy para maximizar recompensa

### Conceito: reward model

#### Por que existe

Nao queremos depender de humanos avaliando cada passo de cada nova resposta em tempo real.

#### Qual problema resolve

O reward model aprende a imitar o criterio de preferencia humana e fornecer um score automatico.

#### Como funciona

Recebe tipicamente um par:

- entrada
- resposta

e devolve um score escalar.
Frequentemente e treinado com ranking pairwise.

#### Onde/quando e utilizado

- pipelines RLHF classicos

### Conceito: PPO e por que RLHF e caro

#### Por que existe

Uma vez que temos uma policy e um reward model, precisamos atualizar a policy sem destruir comportamento anterior.

#### Qual problema resolve

Algoritmos como `PPO` tentam melhorar a policy de forma controlada e mais estavel.

#### Como funciona

Sem entrar pesado em RL:

- a policy atual gera respostas
- o reward model avalia
- o treinamento empurra a policy para respostas de maior recompensa
- penalidades evitam que a policy se afaste demais da referencia

#### Onde/quando e utilizado

- RLHF tradicional

### Conceito: DPO

#### Por que existe

RLHF classico e poderoso, mas complexo, caro e dificil de operar.

#### Qual problema resolve

DPO simplifica alinhamento por preferencia, evitando treinar explicitamente um reward model separado e evitando boa parte da complexidade de RL.

#### Como funciona

Em termos práticos:

- usa pares preferidos vs rejeitados
- otimiza diretamente a policy para favorecer respostas preferidas

#### Onde/quando e utilizado

- pipelines modernos de preferencia
- equipes pequenas e médias
- casos em que simplicidade operacional importa

### Checkpoint

Alinhamento nao e "dar moral ao modelo". E `otimizar comportamento observavel segundo um criterio de preferencia`.

### Onde aprofundar nos PDFs

- `foundation-of-large-language-models.pdf`
  - secao 2.1.4
  - cap. 4.3
  - cap. 4.4 para variantes
- `modelos-praticos-de-linguas-grandes.pdf`
  - "Preferencia - Afinacao / Alinhamento / RLHF"
  - "Sintonizacao de preferencias com DPO"
- `llm-engineers-handbook.pdf`
  - capítulos de RLHF e DPO

## Modulo 12. Prompting e in-context learning: por que o modelo parece aprender sem treinar

### Conceito: prompting

#### Por que existe

Uma vez treinado, o modelo pode ser adaptado por contexto sem reabrir o processo de treino.

#### Qual problema resolve

Reduz custo de adaptacao para novas tarefas.

#### Como funciona

O prompt funciona como contexto condicional que altera a distribuicao do proximo token.

#### Onde/quando e utilizado

- praticamente toda interação com LLM

### Conceito: in-context learning

#### Por que existe

As vezes o modelo nao responde bem apenas com instrução abstrata.

#### Qual problema resolve

Permite ensinar o formato ou padrao da tarefa dentro do proprio prompt.

#### Como funciona

Mostramos exemplos no contexto:

- zero-shot
- one-shot
- few-shot

O modelo nao esta atualizando pesos nesse processo.
Ele esta condicionando a geracao com base no contexto presente.

#### Onde/quando e utilizado

- tarefas novas
- formatos de saida
- classificacao prompt-based
- traducao simples
- raciocinio guiado

### Conceito: chain-of-thought

#### Por que existe

Problemas com varios passos muitas vezes falham quando o modelo tenta pular direto para a resposta final.

#### Qual problema resolve

Incentiva decomposicao de raciocinio em passos intermediarios.

#### Como funciona

O prompt demonstra ou solicita raciocinio por etapas, aumentando a chance de o modelo produzir trajetorias mais coerentes em tarefas composicionais.

#### Onde/quando e utilizado

- matematica textual
- raciocinio estruturado
- planejamento

### Checkpoint

Prompting nao adiciona conhecimento aos pesos, mas muda dramaticamente como o conhecimento latente e acessado.

### Onde aprofundar nos PDFs

- `foundation-of-large-language-models.pdf`
  - secao 2.1.5
  - cap. 3
- `modelos-praticos-de-linguas-grandes.pdf`
  - parte de prompt engineering

## Modulo 13. RAG: quando o problema nao e comportamento, e sim falta de contexto externo

### Conceito: RAG

#### Por que existe

Mesmo um bom LLM alinhado continua limitado por:

- conhecimento desatualizado
- risco de alucinacao factual
- incapacidade de citar base privada por conta propria

#### Qual problema resolve

RAG injeta contexto recuperado externamente para melhorar factualidade e grounding.

#### Como funciona

Pipeline conceitual:

1. consulta do usuario
2. recuperacao de trechos relevantes
3. augmentacao do prompt
4. geracao com base no contexto recuperado

#### Onde/quando e utilizado

- bases privadas
- documentos corporativos
- manuais
- politicas internas
- FAQs dinâmicos

### Relação com fine-tuning

- `SFT` e melhor para comportamento e formato
- `RAG` e melhor para conhecimento externo, mutável e auditável

Na pratica, muitos sistemas bons usam os dois.

### Onde aprofundar nos PDFs

- `llm-engineers-handbook.pdf`
  - capítulos de RAG feature pipeline e inference pipeline
- `hands-on-rag-for-production.pdf`
  - como apoio prático

## Modulo 14. O que um LLM e, o que ele nao e, e por que isso importa

### O que ele e

- um aproximador de distribuicoes sobre sequencias
- um sistema de representacao vetorial contextual
- uma arquitetura otimizada para escalar treino e inferencia
- uma memoria distribuida em pesos
- um motor de geracao condicional muito flexivel

### O que ele nao e

- um banco de dados relacional de fatos
- um verificador nativo de verdade
- um sistema formal de prova
- um agente confiavel sem arquitetura adicional

### Consequencia pratica

Quando um LLM erra, o erro pode vir de camadas muito diferentes:

- tokenizer ruim para o caso
- contexto insuficiente
- decodificacao inadequada
- falta de grounding
- problema de alinhamento
- limitação do modelo base

Ou seja: "o modelo errou" quase sempre e diagnostico ruim demais.

## Sintese executiva em 90 segundos

1. texto bruto vira tokens
2. tokens viram vetores via embeddings
3. posicao e injetada para preservar ordem
4. blocos Transformer aplicam atencao causal e FFN
5. o modelo gera logits sobre o vocabulario
6. um algoritmo de decodificacao escolhe o proximo token
7. esse token volta ao contexto e o ciclo se repete
8. tudo isso foi aprendido por pre-treino em larga escala
9. depois o comportamento foi refinado via SFT e, possivelmente, RLHF ou DPO
10. em sistemas reais, RAG, cache, FlashAttention, quantizacao e serving importam tanto quanto o modelo em si

## Perguntas de fixacao

1. Por que tokenizer de subpalavra venceu tokenizer por palavra em LLMs?
2. Por que embeddings sao necessarios se o modelo ja tem IDs?
3. O que exatamente a atencao faz que um n-gram nao faz bem?
4. Por que o treino autoregressivo pode ser paralelo, mas a inferencia nao?
5. Qual a diferença funcional entre atencao e feedforward?
6. Por que KV cache melhora latencia?
7. Quando usar SFT e quando usar RAG?
8. Por que RLHF existe se ja existe SFT?
9. O que DPO simplifica em relacao ao RLHF classico?
10. Por que um LLM pode soar confiante e ainda assim estar errado?

## Trilha de aprofundamento recomendada

1. `modelos-praticos-de-linguas-grandes.pdf`, Cap. 2 e 3
2. `foundation-of-large-language-models.pdf`, Cap. 2 completo
3. `foundation-of-large-language-models.pdf`, Cap. 4 para alinhamento
4. `llm-engineers-handbook.pdf`, capitulos de fine-tuning, inferencia, RAG e quantizacao

## Fechamento

O melhor modelo mental para nao se perder e este:

> LLM nao e um oraculo nem uma base de fatos ambulante. E uma maquina de representacao e predicao sequencial que usa tokenizacao, embeddings, atencao e treino em escala para produzir texto condicionalmente plausivel, util e muitas vezes impressionante, mas ainda sujeito a limites claros de contexto, objetivo de treino e arquitetura.

Se esse modelo mental estiver estavel, voce consegue avaliar quase qualquer nova tecnica de LLM sem cair em hype.

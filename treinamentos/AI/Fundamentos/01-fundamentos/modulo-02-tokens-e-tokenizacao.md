# Modulo 02 - Tokens e Tokenizacao

## Contexto

Todo LLM opera sobre tokens, nao sobre texto bruto. Quem nao entende isso erra custo, contexto, limites de entrada e comportamento do modelo.

## Definicao curta

Tokenizacao e o processo que transforma texto bruto em unidades discretas que o modelo consegue representar, contar e processar.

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

Na pratica, isso evita dois extremos ruins:

- ter um vocabulario pequeno demais, que fragmenta tudo em excesso
- ter um vocabulario gigante demais, que explode custo e manutencao

Subpalavras viram um meio-termo pragmatico. Elas permitem reaproveitar partes recorrentes de palavras, lidar melhor com termos raros e manter o sistema operacional em escala.

### Impacto real dos tokens

Tokens afetam diretamente:

- custo
- latencia
- limite de contexto
- qualidade da resposta

O mesmo texto pode gerar contagens bem diferentes em tokenizers distintos.

Isso explica um erro comum de iniciantes: olhar para um paragrafo curto e assumir que ele "quase nao custa nada". Dependendo do formato, esse texto pode virar bem mais tokens do que parece.

Exemplos que costumam inflar tokenizacao:

- listas longas com marcadores repetidos
- JSON com muitas chaves e labels verbosas
- historico colado sem filtro
- codigo com identacao, simbolos e nomes tecnicos
- tabelas exportadas como texto cru

## Por que esse conceito existe

O modelo nao consegue operar diretamente sobre texto humano. Ele precisa de uma forma padronizada de segmentar entrada para conectar vocabulario, ids, embeddings e inferencia.

## O que esse conceito explica em sistemas reais

- por que custo depende do formato do prompt, nao apenas do assunto
- por que JSON, codigo e tabelas podem consumir mais contexto do que parecem
- por que a mesma ideia pode ocupar quantidades diferentes de tokens em idiomas e tokenizers diferentes

Ele tambem explica por que otimizar prompt nao e so "escrever menos". Em muitos casos, o ganho vem de reduzir redundancia estrutural, consolidar instrucoes e cortar delimitadores desnecessarios.

## O que esse conceito nao resolve sozinho

Entender tokenizacao nao explica sozinho:

- relevancia semantica
- qualidade de raciocinio
- alinhamento de comportamento
- corretude factual

## Trade-offs do tema

- granularidade menor melhora cobertura de vocabulario, mas pode aumentar comprimento da sequencia
- tokenizacao mais eficiente reduz custo, mas nao corrige instrucoes ruins
- estruturas detalhadas podem ajudar clareza, mas tambem inflar consumo de contexto

## Nao confundir com

- token != palavra
- tokenizacao != embedding
- token budget != qualidade garantida
- contagem de caracteres != contagem de tokens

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

## Diagnostico aplicado

Se um prompt ficou caro, truncado ou com contexto desperdicado, pergunte:

1. o problema esta no conteudo ou no formato?
2. ha repeticao, delimitadores excessivos ou historico inutil?
3. o texto foi organizado para humanos ou para caber bem no budget de tokens?

Exemplo de leitura tecnica:

- se o prompt tem pouco conteudo novo, mas muita moldura, o problema tende a ser formato
- se o modelo para antes do fim, o problema pode ser budget de entrada + saida
- se o contexto estoura cedo em fluxos longos, o problema pode estar menos no modelo e mais na politica de compactacao

## Explicacao expandida

### Zenkai Level Zero

Tokenizacao e a primeira perda de ingenuidade: o modelo nao recebe palavras, recebe unidades discretas. Essas unidades podem ser palavras, pedacos de palavras, espacos, sinais, acentos, bytes ou fragmentos de codigo.

Isso explica por que duas frases visualmente parecidas podem ter custos diferentes:

```text
"cachorro"          -> pode virar poucos tokens
"anticonstitucional" -> pode virar varios fragmentos
"user_id=42"        -> pode separar letras, simbolos e numeros
```

Token nao e significado. Token e unidade de processamento.

### Modelo operacional

Quando um texto entra no sistema, ocorre uma compressao estrutural:

```text
texto bruto -> normalizacao implicita do tokenizer -> ids -> embeddings
```

Os ids sao indices em um vocabulario. Eles nao carregam semantica por proximidade numerica. O id `1001` nao e mais parecido com `1002` por causa do numero. A semelhanca util aparece depois, quando esses ids buscam vetores aprendidos.

### Onde isso aparece em sistemas reais

- custo de API geralmente acompanha quantidade de tokens
- prompts em portugues podem ter distribuicao de tokens diferente de ingles
- codigo, tabelas e JSON podem explodir contagem de tokens
- limites de contexto sao limites de tokens, nao de caracteres
- truncamento pode cortar uma instrucao no meio de uma unidade semantica

### The Lab

Pegue tres entradas:

1. uma pergunta simples em portugues
2. um trecho de codigo ou JSON
3. um paragrafo com nomes proprios, siglas e numeros

Para cada uma, estime:

- quais partes virariam tokens separados
- onde o custo provavelmente cresce
- o que poderia ser comprimido sem perder sentido
- que risco haveria se o texto fosse truncado

Zenkai Boost: reescreva cada entrada para reduzir tokens preservando a intencao operacional.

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

### Exercicio diagnostico

Voce tem tres entradas:

1. um paragrafo curto em linguagem natural
2. o mesmo conteudo em JSON detalhado
3. o mesmo conteudo com historico de 20 mensagens anteriores

Sem contar tokens exatamente, ordene do mais barato para o mais caro e justifique o raciocinio estrutural.

### Pratica

1. Acesse os links [the tokenizer playground](https://huggingface.co/spaces/Xenova/the-tokenizer-playground?utm_source=chatgpt.com) e [gpt tokenizer](https://gpt-tokenizer.dev/?utm_source=chatgpt.com), você visualizar como é feito a tokerização dos princiapis Ai do mercado atual.

2. Insira os seguintes textos:

```text
Hello world
I love programming
AI is awesome
```

2.1 Observe:

- Quantos tokens cada frase gera
- Como palavras são divididas

2. Insira os seguintes textos:

```text
Olá, mundo
EU gosto de programar
AI é incrivel
```

2.1 Observe:

- Quantos tokens cada frase gera
- Como palavras são divididas


Perguntas para responder:

- Uma palavra sempre vira um token?

**Resposta:**
    - Usando o modelo (gpt-4 / gpt-3.5-turbo / text-embedding-ada-002), neim sempre o token viara um palavra, em alguns caso é adcionado um spaço a palavra no caso do prompt em ingles, que gerou 10 tokens e 44 caracteres com custo de $0.0001.
    - No texto em pt br, percebi já uma diferença ao qual alguns palavra fora segmentadas como no caso da "programar" que ficou " program" + "ar", "incrivel" virou " incr" + "ivel", "gosto" ficou " g" + "osto", sem falar que o numero de token 16 e caracters 46, isso já me tirou uma viduvida ao qual prompt em ingles é consome menos tokens que em pt br, custo de "$0.00014" sendo 40% mais caro, isso em prompt simples agora imagina em cenários mais complexos.  

    - Usando o modelo (claude):
    - frase em en 10 tokens com 44 caracters
    - frase em pt br 17 tokens com 46 caracteres
    - Em en não teve diff entre os modelos porém em pt br aumentou mais um token mostrando uma diferença entre os modelos

- Qual frase teve mais tokens e por quê?
**Resposta:**
A frase em ingles 10 tokens e 44 caracteres com custo de $0.0001 já em pt br token 16 e caracters 46, custo de "$0.00014".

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

- `avancado/ai-engineering.pdf`
- `fundamentos-basicos/modelos-praticos-de-linguas-grandes.pdf`
- `intermediario/foundation-of-large-language-models.pdf`

Use essas referencias assim:

- `ai-engineering.pdf`: para framing geral de token, tokenizacao e relacao entre custo, contexto e input do modelo
- `modelos-praticos-de-linguas-grandes.pdf`: para entender tokenizacao como etapa que converte texto em unidades operacionais e conecta vocabulario, ids e representacao vetorial
- `foundation-of-large-language-models.pdf`: para ganhar precisao na ideia de token sequence, pretraining e relacao entre tokenizacao e modelagem autoregressiva

Links uteis

- [Byte-Pair Encoding tokenization](https://huggingface.co/learn/llm-course/chapter6/5)
- [gpt tokenizer](https://gpt-tokenizer.dev/?utm_source=chatgpt.com) 

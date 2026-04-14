# Modulo 04 - Arquitetura Transformer

## Contexto

Transformer e a arquitetura central dos LLMs modernos. Sem entender atencao, posicao e processamento em camadas, o aluno nao consegue raciocinar sobre contexto, custo nem comportamento do modelo.

## Conceitos

### O problema que o Transformer resolveu

Arquiteturas anteriores sofriam mais para:

- lidar com dependencias longas
- paralelizar treino
- preservar contexto em sequencias extensas

O Transformer melhora isso usando mecanismos de atencao para relacionar tokens entre si.

### Onde o Transformer entra em LLMs autoregressivos

Em muitos LLMs modernos, a arquitetura central e `decoder-only`.

Isso significa que o modelo:

- le a sequencia da esquerda para a direita durante a inferencia
- usa mascara causal para impedir acesso ao futuro
- produz logits para o proximo token em cada passo

Essa escolha e o que liga a arquitetura ao comportamento autoregressivo.

### Self-attention

Self-attention permite que cada token avalie quais outros tokens da sequencia sao mais relevantes para sua representacao naquele ponto do processamento.

Essa ideia ajuda o modelo a:

- capturar dependencias de longo alcance
- resolver referencias contextuais
- distribuir relevancia ao longo da sequencia

### Q, K e V

Uma leitura util:

- `Query`: o que o token atual procura
- `Key`: como os outros tokens se apresentam
- `Value`: a informacao que cada token pode transferir

### Posicao importa

Como o Transformer nao possui ordem sequencial embutida como uma RNN, ele precisa de sinal de posicao para distinguir sequencias com os mesmos tokens em ordens diferentes.

#### Variantes modernas de codificacao posicional

O encoding posicional absoluto do paper original funciona mas tem limite de extrapolacao para contextos maiores do que os vistos no treino.

Variantes modernas resolvem esse problema de formas diferentes:

- **RoPE (Rotary Position Embedding)**: rotaciona os vetores Q e K no espaco de atencao com base na posicao relativa. Extrapola melhor para contextos longos e e base dos modelos LLaMA, Mistral e Qwen.
  - Paper: https://arxiv.org/abs/2104.09864

- **ALiBi (Attention with Linear Biases)**: adiciona um bias linear negativo ao score de atencao conforme a distancia entre tokens aumenta. Nao usa embedding posicional; a posicao entra diretamente no calculo de atencao.
  - Paper: https://arxiv.org/abs/2108.12409

Por que isso importa na pratica:

- modelos com RoPE escalam melhor com tecnicas como YaRN e context extension
- a escolha de encoding posicional afeta como o modelo se comporta em documentos longos
- ao usar um modelo em producao com contexto extenso, vale conferir qual variante ele usa

### Causal masking

Em LLMs autoregressivos, o modelo nao pode olhar para tokens futuros ao prever o proximo token.

A mascara causal garante essa restricao e impede vazamento de informacao da direita para a esquerda.

Sem essa mascara, o modelo deixaria de representar o problema correto de previsao autoregressiva.

### Decoder-only, encoder-only e encoder-decoder

Essas variantes nao fazem a mesma coisa.

- `decoder-only`: gera texto token a token e e a base de muitos LLMs
- `encoder-only`: tende a ser melhor para representacao e classificacao
- `encoder-decoder`: separa leitura e geracao, muito usado em traducao e tarefas de transformacao

Para este curso, o foco principal e entender por que `decoder-only + causal mask` sustenta a geracao autoregressiva.

### Multi-head attention

Multiplas heads permitem capturar tipos diferentes de relacao em paralelo.

### Feed-forward e residuals

Atencao nao e tudo. O bloco Transformer tambem depende de:

- camadas feed-forward
- normalizacao
- conexoes residuais

### Do contexto aos logits

Depois de processar a sequencia, o modelo produz logits.

Logits nao sao a resposta final. Eles sao pontuacoes brutas que depois passam por um passo de decisao de inferencia para escolher o proximo token.

## Mapa mental do fluxo

```mermaid
flowchart TD
    A[tokens] --> B[embeddings]
    B --> C[informacao posicional]
    C --> D[self-attention]
    D --> E[causal mask]
    E --> F[feed-forward]
    F --> G[repeticao em camadas]
    G --> H[logits]
```

## Pratica

### Pratica principal

Responda sem consultar:

1. Qual problema a atencao resolve melhor que abordagens anteriores?
2. Por que ordem importa e como o Transformer trata isso?
3. O que se perde se alguem explicar Transformer apenas como "um modelo que presta atencao"?
4. Por que um LLM autoregressivo precisa de mascara causal?

### Pratica com AI

Use a AI para:

- simular explicacoes de self-attention em niveis diferentes de profundidade
- comparar RNN, encoder-decoder, encoder-only e decoder-only
- debater por que atencao melhora contexto mas nao elimina o custo quadratico
- explicar como logits viram a proxima decisao de geracao

### Exercicio de consolidacao

Desenhe o bloco minimo:

- embeddings
- posicao
- attention
- causal mask
- feed-forward
- saida

Depois explique o desenho como se estivesse ensinando outra pessoa.

## Falhas comuns

- achar que attention e o bloco inteiro
- ignorar papel de posicao
- esquecer a mascara causal em modelos autoregressivos
- tratar multi-head como mero detalhe cosmético
- nao relacionar Transformer com custo computacional
- confundir logits com resposta final

## Checklist de dominio

- consigo explicar por que Transformer substituiu arquiteturas anteriores em LLMs
- consigo descrever o papel de self-attention
- consigo explicar por que o modelo precisa de informacao posicional
- consigo explicar por que LLM autoregressivo usa mascara causal
- consigo distinguir `decoder-only` de outras variantes
- consigo relacionar arquitetura com custo e escala

## Referencia do acervo

- `intermediario/foundation-of-large-language-models.pdf`
- `avancado/llm-engineers-handbook.pdf`
- Paper RoPE: https://arxiv.org/abs/2104.09864
- Paper ALiBi: https://arxiv.org/abs/2108.12409

## Apoio interno opcional

- `llm-under-the-hood/treinamento-llm-por-baixo-do-capo.md`
- `fundamentos/02-intermediario/10-transformers-atencao.md`

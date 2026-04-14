# Modulo 10 - Transformers e Mecanismo de Atencao

> "Attention Is All You Need" - o paper que mudou tudo (2017)

---

## 10.1 O Problema que Atencao Resolve

No Seq2Seq com RNN, toda a informacao da sequencia de entrada e comprimida em um unico vetor de contexto. Isso cria um **bottleneck** - sequencias longas perdem informacao.

Atencao resolve isso: em vez de comprimir tudo em um vetor, o decoder pode **olhar diretamente para qualquer posicao** da sequencia de entrada a cada passo.

```
Sem atencao:
  Encoder: "The cat sat on the mat" -> [unico vetor] -> Decoder

Com atencao:
  Encoder: "The cat sat on the mat"
                 ^    ^         ^
                 |    |         |
  Decoder: cada passo olha para as partes relevantes da entrada
```

---

## 10.2 Mecanismo de Atencao (Bahdanau, 2014)

### Intuitivamente
Para traduzir "gato" no output, o modelo presta mais atencao a "cat" no input e menos a "the" ou "mat".

### Matematicamente
```
1. Encoder produz hidden states: h1, h2, ..., hn (um por token de input)
2. Para cada passo do decoder (estado s_t):
   a. Calcular scores de alinhamento: e_ti = score(s_t, h_i) para cada posicao i
   b. Normalizar com softmax: alpha_ti = softmax(e_ti)  (pesos de atencao)
   c. Contexto ponderado: c_t = sum(alpha_ti * h_i)
   d. Usar c_t junto com s_t para gerar output
```

### Funcoes de Score
| Tipo | Formula | Paper |
|------|---------|-------|
| **Additive (Bahdanau)** | v^T * tanh(W1*s + W2*h) | https://arxiv.org/abs/1409.0473 |
| **Dot-product** | s^T * h | Luong (2015) |
| **Scaled dot-product** | (s^T * h) / sqrt(d_k) | Transformer (2017) |

> Referencia: Bahdanau et al. (2014) - Neural Machine Translation by Jointly Learning to Align and Translate:
> https://arxiv.org/abs/1409.0473

---

## 10.3 Self-Attention

A grande inovacao do Transformer: **atencao de um token para todos os outros tokens da mesma sequencia**.

```
Frase: "The animal didn't cross the street because it was too tired"

Para entender "it", self-attention calcula atencao para TODAS as palavras:
  "it" presta alta atencao a "animal" (referente)
  "it" presta baixa atencao a "street" (irrelevante)
```

### Query, Key, Value (QKV)

A metafora: pense em um sistema de busca.
- **Query (Q)**: "o que eu estou procurando?" (o token atual)
- **Key (K)**: "o que eu tenho a oferecer?" (cada token candidato)
- **Value (V)**: "qual informacao eu carrego?" (conteudo real de cada token)

```
Attention(Q, K, V) = softmax(Q * K^T / sqrt(d_k)) * V
```

1. Calcular scores: Q * K^T (quao similar e a query com cada key)
2. Escalar: dividir por sqrt(d_k) (estabilidade numerica)
3. Normalizar: softmax (converter em probabilidades)
4. Pesos de atencao x Values: saida ponderada

```
       Q       K^T              Scores        Softmax      V         Output
   [q1]   [k1 k2 k3 k4]   [s11 s12 s13 s14]   [a1]   [v1]        [o1]
   [q2] x [           ] = [s21 s22 s23 s24] -> [a2] x [v2]     = [o2]
   [q3]   [           ]   [s31 s32 s33 s34]   [a3]   [v3]        [o3]
   [q4]                   [s41 s42 s43 s44]   [a4]   [v4]        [o4]
```

---

## 10.4 Multi-Head Attention

Em vez de uma unica funcao de atencao, usar **multiplas cabecas** (heads) em paralelo.

```
Head 1: Attention(Q*W1_Q, K*W1_K, V*W1_V) -> relacoes sintaticas
Head 2: Attention(Q*W2_Q, K*W2_K, V*W2_V) -> relacoes semanticas
Head 3: Attention(Q*W3_Q, K*W3_K, V*W3_V) -> relacoes posicionais
...
Head h: Attention(Q*Wh_Q, K*Wh_K, V*Wh_V)

MultiHead = Concat(Head1, ..., Headh) * W_O
```

- Cada head pode aprender um **tipo diferente de relacao**
- GPT-3: 96 heads (d_model=12288, 128 dim por head). Arquitetura de GPT-4 nao e publica
- Dimensao por head: d_model / num_heads (ex: 768 / 12 = 64)

---

## 10.5 Arquitetura Transformer Completa

```
                    Encoder                          Decoder
                 ┌──────────┐                    ┌──────────────┐
                 │  Output   │                    │   Output     │
                 │ Embedding │                    │  Embedding   │
                 └─────┬─────┘                    └──────┬───────┘
                       │                                  │
              ┌────────┴────────┐               ┌────────┴────────┐
              │  Multi-Head     │               │ Masked Multi-   │
              │  Self-Attention │               │ Head Attention  │
              └────────┬────────┘               └────────┬────────┘
                       │                                  │
              ┌────────┴────────┐               ┌────────┴────────┐
              │  Add & Norm     │               │  Add & Norm     │
              └────────┬────────┘               └────────┬────────┘
                       │                                  │
              ┌────────┴────────┐       ┌────────────────┴────────┐
              │  Feed-Forward   │       │   Cross-Attention       │
              │  Network        │       │   (Q=decoder, K,V=enc)  │
              └────────┬────────┘       └────────────────┬────────┘
                       │                                  │
              ┌────────┴────────┐               ┌────────┴────────┐
              │  Add & Norm     │               │  Feed-Forward   │
              └────────┬────────┘               └────────┬────────┘
                       │                                  │
                   (repete Nx)                        (repete Nx)
```

### Componentes-Chave

**1. Embeddings + Positional Encoding**
- Token embedding: converte token para vetor
- Positional encoding: injeta informacao de posicao (Transformers nao tem nocao de ordem nativa)
```
PE(pos, 2i)   = sin(pos / 10000^(2i/d_model))
PE(pos, 2i+1) = cos(pos / 10000^(2i/d_model))
```

**2. Multi-Head Self-Attention** (descrito acima)

**3. Feed-Forward Network (FFN)**
```
FFN(x) = W2 * GELU(W1 * x + b1) + b2
```
- Aplicada independentemente a cada posicao
- Tipicamente d_ff = 4 * d_model (ex: 768 -> 3072 -> 768)
- A maioria dos parametros treinaveis reside aqui (a "memoria" do modelo)

**4. Layer Normalization**
```
LayerNorm(x) = gamma * (x - mean) / sqrt(var + epsilon) + beta
```

**5. Residual Connections**
```
output = LayerNorm(x + Sublayer(x))
```
- Igual ao ResNet: permite gradientes fluirem diretamente

**6. Masked Attention (Decoder)**
- No decoder, cada token so pode ver tokens anteriores (nao futuros)
- Mascara triangular inferior nos scores de atencao

---

## 10.6 Variantes de Transformer

### Encoder-Only (Classificacao, Entendimento)
- **BERT** (2018): pre-treinado com Masked Language Model
- Bom para: classificacao, NER, question answering extractivo
- Paper: https://arxiv.org/abs/1810.04805

### Decoder-Only (Geracao)
- **GPT** (2018-2024): pre-treinado com next token prediction
- **Claude**, **Llama**, **Gemini**: todos decoder-only
- Bom para: geracao de texto, codigo, raciocinio
- GPT Paper: https://cdn.openai.com/research-covers/language-unsupervised/language_understanding_paper.pdf

### Encoder-Decoder (Seq2Seq)
- **T5** (2019): tudo e "text-to-text"
- **BART** (2019): denoising autoencoder
- Bom para: traducao, sumarizacao
- T5 Paper: https://arxiv.org/abs/1910.10683

---

## 10.7 Complexidade e Otimizacoes

### O Problema do O(n^2)
```
Self-attention: cada token atende a TODOS os outros
Custo de memoria: O(n^2) onde n = comprimento da sequencia
4096 tokens: 16M entradas na matriz de atencao
128k tokens: 16B entradas!
```

### Solucoes
| Tecnica | Como funciona | Usado em |
|---------|--------------|----------|
| **Sparse attention** | Cada token atende a subset fixo | GPT-3, Longformer |
| **Flash Attention** | Otimizacao de IO em GPU | Quase todos os modelos atuais |
| **Multi-Query Attention** | Compartilha K,V entre heads | Llama 2 |
| **Grouped-Query Attention** | Meio-termo: grupos de heads compartilham K,V | Llama 3, Mistral |
| **Sliding window** | Atencao local + global | Mistral, Gemini |
| **KV Cache** | Cache K,V de tokens anteriores (inferencia) | Todos em inferencia |
| **RoPE** | Positional encoding rotacional | Llama, Mistral, Claude |

> Referencia: Flash Attention Paper:
> https://arxiv.org/abs/2205.14135

---

## 10.8 Por que Transformers Dominam

1. **Paralelizaveis**: todos os tokens processados simultaneamente (GPU-friendly)
2. **Dependencias longas**: self-attention conecta qualquer par de tokens diretamente
3. **Escalabilidade**: performance melhora previsivelmente com mais dados e parametros
4. **Flexibilidade**: mesma arquitetura para texto, imagem, audio, codigo, proteinas
5. **Transfer learning**: pre-treinar uma vez, fine-tunar para muitas tarefas

---

## Referencias Oficiais do Modulo

1. Vaswani et al. (2017) - Attention Is All You Need: https://arxiv.org/abs/1706.03762
2. The Illustrated Transformer (Jay Alammar): https://jalammar.github.io/illustrated-transformer/
3. The Annotated Transformer (Harvard NLP): https://nlp.seas.harvard.edu/annotated-transformer/
4. Bahdanau et al. (2014) - Attention: https://arxiv.org/abs/1409.0473
5. BERT Paper: https://arxiv.org/abs/1810.04805
6. Flash Attention: https://arxiv.org/abs/2205.14135
7. Lilian Weng - Attention: https://lilianweng.github.io/posts/2018-06-24-attention/
8. 3Blue1Brown - Transformers: https://www.3blue1brown.com/lessons/attention

---

## Exercicios Teoricos

**ET-01**: Explique Q, K, V com uma analogia de busca (ex: biblioteca, Google, etc.). Por que precisamos de tres matrizes separadas?

**ET-02**: Por que dividimos o score por sqrt(d_k) na scaled dot-product attention? O que acontece sem essa divisao?

**ET-03**: Qual o proposito do Multi-Head Attention? O que cada head pode aprender de diferente?

**ET-04**: Explique por que Transformers precisam de Positional Encoding mas RNNs nao.

**ET-05**: Por que modelos decoder-only (GPT, Claude) usam masked attention? O que aconteceria sem a mascara?

**ET-06**: Explique o tradeoff entre RNNs O(n) em memoria e Transformers O(n^2). Quando RNNs podem ser preferidas?

---

## Exercicios Praticos

**EP-01 - Self-Attention do Zero**:
```python
import torch
import torch.nn.functional as F

# 1. Implemente scaled dot-product attention
def scaled_dot_product_attention(Q, K, V, mask=None):
    # d_k = Q.shape[-1]
    # scores = Q @ K.T / sqrt(d_k)
    # if mask: scores = scores.masked_fill(mask == 0, -1e9)
    # weights = softmax(scores)
    # return weights @ V, weights
    pass

# 2. Teste com vetores simples (4 tokens, dim=8)
# 3. Visualize a matriz de pesos de atencao como heatmap
# 4. Adicione mascara causal e verifique que tokens futuros tem peso 0
```

**EP-02 - Multi-Head Attention**:
```python
# 1. Implemente Multi-Head Attention (4 heads)
# 2. Cada head projeta Q, K, V para dimensao menor
# 3. Concatene outputs e projete de volta
# 4. Compare output com e sem multi-head (head unico)
# 5. As matrizes de atencao de cada head sao diferentes?
```

**EP-03 - Transformer Block**:
```python
# 1. Implemente um bloco Transformer completo:
#    - Multi-Head Self-Attention
#    - Add & LayerNorm
#    - Feed-Forward Network (Linear -> GELU -> Linear)
#    - Add & LayerNorm
# 2. Empilhe 4 blocos
# 3. Passe uma sequencia de tokens aleatorios
# 4. Verifique que shapes estao corretos em cada etapa
```

**EP-04 - Visualizar Atencao de BERT**:
```python
from transformers import BertTokenizer, BertModel
import torch

# 1. Carregue BERT pre-treinado (bert-base-uncased)
# 2. Tokenize: "The cat sat on the mat because it was tired"
# 3. Extraia pesos de atencao de cada camada e head
# 4. Visualize heatmap de atencao para "it" -> quais tokens recebem atencao?
# 5. Compare camada 1 vs camada 12 - o que muda?
```

**EP-05 - Classificacao com Transformer**:
```python
# 1. Implemente um classificador de sentimento usando:
#    a) Seu Transformer do zero (EP-03 + embedding + classifier head)
#    b) BERT pre-treinado (fine-tuning)
# 2. Dataset: IMDB reviews
# 3. Compare acuracia, tempo de treino, num. parametros
# 4. O modelo do zero chega perto do BERT fine-tuned?
```

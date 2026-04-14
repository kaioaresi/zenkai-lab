# Modulo 09 - RNNs e Processamento de Sequencias

> "Dados que tem ordem importam: texto, series temporais, audio, DNA."

---

## 9.1 O Problema: Dados Sequenciais

MLPs e CNNs assumem que inputs sao independentes. Mas muitos dados sao sequencias onde a **ordem importa**:
- Texto: "o gato comeu o rato" != "o rato comeu o gato"
- Audio: sequencia de frames
- Series temporais: preco de acoes ao longo do tempo
- DNA: sequencia de bases (ATCG)

Precisamos de modelos com **memoria** do que viram antes.

---

## 9.2 RNN (Recurrent Neural Network)

A ideia central: processar a sequencia um elemento por vez, mantendo um **estado oculto (hidden state)** que carrega informacao dos passos anteriores.

```
     h0        h1        h2        h3
     |         |         |         |
x0 -> [RNN] -> [RNN] -> [RNN] -> [RNN] -> output
       |         |         |         |
       y0        y1        y2        y3
```

### Matematicamente
```
h_t = tanh(W_hh * h_{t-1} + W_xh * x_t + b_h)   (atualiza estado)
y_t = W_hy * h_t + b_y                             (gera output)
```

- **h_t**: estado oculto no tempo t (a "memoria")
- **x_t**: input no tempo t
- **W_hh, W_xh, W_hy**: pesos compartilhados em todos os timesteps

### Problema Fundamental: Vanishing/Exploding Gradients
- Gradientes sao multiplicados pela mesma matriz W_hh a cada timestep
- Em sequencias longas (100+ tokens), gradientes desaparecem ou explodem
- RNN "esquece" informacao de timesteps distantes

> Referencia: Elman (1990) - Finding Structure in Time:
> https://onlinelibrary.wiley.com/doi/abs/10.1207/s15516709cog1402_1

---

## 9.3 LSTM (Long Short-Term Memory)

Projetada especificamente para resolver o problema de dependencias de longo prazo.

### Arquitetura
```
LSTM tem 3 gates (portoes) e 2 estados:

Cell State (c_t):  ----[x]-------[+]--------> c_t
                        |          |
                   Forget Gate  Input Gate
                        |          |
Hidden State (h_t): ----+----[Tanh]---[x]----> h_t
                                       |
                                  Output Gate
```

### Os 3 Gates
| Gate | Funcao | Formula |
|------|--------|---------|
| **Forget** | O que esquecer do estado anterior | f_t = sigmoid(W_f * [h_{t-1}, x_t] + b_f) |
| **Input** | O que adicionar ao estado | i_t = sigmoid(W_i * [h_{t-1}, x_t] + b_i) |
| **Output** | O que revelar do estado | o_t = sigmoid(W_o * [h_{t-1}, x_t] + b_o) |

### Atualizacao do Cell State
```
c_t = f_t * c_{t-1} + i_t * tanh(W_c * [h_{t-1}, x_t] + b_c)
h_t = o_t * tanh(c_t)
```

### Intuitivamente
- **Cell state**: "esteira transportadora" que carrega informacao por longos periodos
- **Forget gate**: decide o que jogar fora ("ja vi esta informacao suficiente")
- **Input gate**: decide o que guardar ("isto e novo e importante")
- **Output gate**: decide o que mostrar ("para este output, esta parte do estado e relevante")

> Referencia: Hochreiter & Schmidhuber (1997) - LSTM:
> https://www.bioinf.jku.at/publications/older/2604.pdf

> Referencia visual excelente: Chris Olah - Understanding LSTM:
> https://colah.github.io/posts/2015-08-Understanding-LSTMs/

---

## 9.4 GRU (Gated Recurrent Unit)

Versao simplificada do LSTM com apenas 2 gates. Performance similar, menos parametros.

```
z_t = sigmoid(W_z * [h_{t-1}, x_t])        (Update gate)
r_t = sigmoid(W_r * [h_{t-1}, x_t])        (Reset gate)
h_t = (1-z_t) * h_{t-1} + z_t * tanh(W * [r_t * h_{t-1}, x_t])
```

| | LSTM | GRU |
|---|---|---|
| **Gates** | 3 (forget, input, output) | 2 (update, reset) |
| **Estados** | 2 (cell state + hidden) | 1 (hidden) |
| **Parametros** | Mais | Menos (~25% menor) |
| **Performance** | Ligeiramente melhor em sequencias longas | Similar na maioria dos casos |
| **Treino** | Mais lento | Mais rapido |

> Referencia: Cho et al. (2014) - GRU:
> https://arxiv.org/abs/1406.1078

---

## 9.5 RNNs Bidirecionais

Processam a sequencia em ambas as direcoes: esquerda->direita e direita->esquerda.

```
Forward:   h1_f -> h2_f -> h3_f -> h4_f
Input:      x1     x2     x3     x4
Backward:  h1_b <- h2_b <- h3_b <- h4_b

Output:    [h1_f;h1_b]  [h2_f;h2_b]  [h3_f;h3_b]  [h4_f;h4_b]
```

- Cada posicao tem contexto tanto do passado quanto do futuro
- Util para tarefas onde a sequencia completa esta disponivel (NLP, nao streaming)
- Nao serve para geracao (nao tem acesso ao futuro)

---

## 9.6 Sequence-to-Sequence (Seq2Seq)

Arquitetura para mapear uma sequencia de entrada em uma sequencia de saida.

```
Encoder:  "the cat sat" -> [RNN] -> [RNN] -> [RNN] -> context vector
                                                          |
Decoder:                                    [RNN] -> [RNN] -> [RNN]
                                            "le chat est assis"
```

### Aplicacoes
- Traducao automatica (ingles -> frances)
- Sumarizacao de texto
- Chatbots (pergunta -> resposta)
- Speech-to-text

### Limitacao
- Todo o significado da sequencia de entrada e comprimido em um unico vetor (bottleneck)
- Perde informacao em sequencias longas
- Solucao: **mecanismo de atencao** (proximo modulo!)

> Referencia: Sutskever et al. (2014) - Seq2Seq:
> https://arxiv.org/abs/1409.3215

---

## 9.7 Aplicacoes de RNNs

| Tipo | Input -> Output | Exemplo |
|------|----------------|---------|
| **One-to-many** | Vetor -> Sequencia | Geracao de musica, image captioning |
| **Many-to-one** | Sequencia -> Vetor | Classificacao de sentimento, deteccao de spam |
| **Many-to-many (sync)** | Sequencia -> Sequencia (mesmo tamanho) | Named Entity Recognition |
| **Many-to-many (async)** | Sequencia -> Sequencia (tamanho diferente) | Traducao, sumarizacao |

---

## 9.8 RNNs vs Transformers

| Aspecto | RNN/LSTM | Transformer |
|---------|----------|-------------|
| **Processamento** | Sequencial (um token por vez) | Paralelo (todos de uma vez) |
| **Velocidade de treino** | Lento (nao paralelizavel) | Rapido (GPU-friendly) |
| **Dependencias longas** | Limitado (mesmo com LSTM) | Excelente (self-attention) |
| **Memoria** | O(1) por token | O(n^2) para n tokens |
| **Status (2024+)** | Substituido por Transformers na maioria | Dominante |

> Transformers dominam NLP e a maioria das tarefas de sequencia, mas RNNs/LSTMs ainda sao usadas em nichos como processamento de streams em tempo real e aplicacoes com restricoes de latencia. Os conceitos (gates, estados, sequencias) sao fundamentais para entender a evolucao.

---

## Referencias Oficiais do Modulo

1. Chris Olah - Understanding LSTMs: https://colah.github.io/posts/2015-08-Understanding-LSTMs/
2. Deep Learning Book - Cap. 10 (Sequence Modeling): https://www.deeplearningbook.org/contents/rnn.html
3. Stanford CS224n - NLP with Deep Learning: https://web.stanford.edu/class/cs224n/
4. Hochreiter & Schmidhuber (1997) - LSTM: https://www.bioinf.jku.at/publications/older/2604.pdf
5. Cho et al. (2014) - GRU: https://arxiv.org/abs/1406.1078
6. Sutskever et al. (2014) - Seq2Seq: https://arxiv.org/abs/1409.3215
7. PyTorch - RNN Tutorial: https://pytorch.org/tutorials/intermediate/char_rnn_classification_tutorial.html

---

## Exercicios Teoricos

**ET-01**: Por que RNNs simples falham em capturar dependencias de longo prazo? Explique matematicamente (dica: multiplicacao repetida de matrizes).

**ET-02**: Explique os 3 gates do LSTM com uma analogia. Por que o cell state e comparado a uma "esteira transportadora"?

**ET-03**: Qual a diferenca entre LSTM e GRU? Em que situacoes voce escolheria GRU sobre LSTM?

**ET-04**: Por que RNNs bidirecionais nao podem ser usadas para geracao de texto? Qual modelo de sequencia e adequado para geracao?

**ET-05**: Explique o bottleneck do Seq2Seq e como o mecanismo de atencao (proximo modulo) resolve esse problema.

---

## Exercicios Praticos

**EP-01 - RNN para Classificacao de Sentimento**:
```python
import torch
import torch.nn as nn

# 1. Use o dataset IMDB (reviews de filmes)
# 2. Tokenize e converta para sequencias de indices
# 3. Implemente um modelo com: Embedding -> LSTM -> Linear
# 4. Treine e avalie acuracia de classificacao (positivo/negativo)
# 5. Compare: LSTM simples vs LSTM bidirecional
```

**EP-02 - Geracao de Texto char-by-char**:
```python
# 1. Baixe um texto longo (ex: Shakespeare, Dom Casmurro)
# 2. Crie dataset char-level: input = chars[0:N], target = chars[1:N+1]
# 3. Implemente modelo: Embedding -> LSTM(2 layers) -> Linear
# 4. Treine para prever o proximo caractere
# 5. Gere texto: de um seed, preveja char por char
# 6. O texto gerado faz sentido? Aumente o treino e compare
```

**EP-03 - Serie Temporal com LSTM**:
```python
# 1. Baixe dados historicos de uma acao (Yahoo Finance)
# 2. Crie janelas deslizantes: input = 30 dias, target = dia 31
# 3. Normalize os dados (MinMaxScaler)
# 4. Treine LSTM para prever preco do proximo dia
# 5. Plote: precos reais vs previstos no test set
# 6. Calcule RMSE e MAE
```

**EP-04 - LSTM vs GRU**:
```python
# 1. Use o dataset do EP-01 (IMDB)
# 2. Implemente versao LSTM e versao GRU
# 3. Use o MESMO numero de parametros
# 4. Compare: acuracia, tempo de treino, memoria
# 5. Qual converge mais rapido?
```

**EP-05 - Seq2Seq Simples (Tradutor)**:
```python
# 1. Crie dataset sintetico: numeros por extenso -> digitos
#    "twenty three" -> "23"
#    "one hundred five" -> "105"
# 2. Implemente Encoder-Decoder com LSTM
# 3. Treine e avalie em exemplos novos
# 4. O modelo generaliza para numeros que nao viu?
# 5. Qual o comprimento maximo de sequencia que funciona bem?
```

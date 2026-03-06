# Modulo 02 - Matematica para AI

> Voce nao precisa ser matematico, mas precisa entender a lingua que a AI fala.

---

## 2.1 Algebra Linear - A Linguagem dos Dados

Tudo em AI e representado como vetores e matrizes. Uma imagem e uma matriz de pixels. Uma frase e uma sequencia de vetores. Os pesos de um modelo sao matrizes gigantes.

### Escalares, Vetores e Matrizes

```
Escalar:  x = 5                    (um numero)
Vetor:    v = [1, 2, 3]            (lista de numeros)
Matriz:   M = [[1, 2], [3, 4]]    (tabela de numeros)
Tensor:   T = [[[1,2],[3,4]],      (array n-dimensional)
               [[5,6],[7,8]]]
```

- **Escalar**: um unico valor (temperatura, preco)
- **Vetor**: uma lista ordenada de valores (coordenadas, embedding de uma palavra)
- **Matriz**: uma tabela 2D de valores (imagem em escala de cinza, pesos de uma camada neural)
- **Tensor**: generalizacao para N dimensoes (imagem colorida = tensor 3D: altura x largura x canais RGB)

### Operacoes Fundamentais

**Soma de vetores**: elemento a elemento
```
[1, 2, 3] + [4, 5, 6] = [5, 7, 9]
```

**Produto escalar (dot product)**: mede similaridade entre vetores
```
[1, 2, 3] . [4, 5, 6] = 1*4 + 2*5 + 3*6 = 32
```
> O dot product e a base do mecanismo de **atencao** em Transformers.

**Multiplicacao de matrizes**: composicao de transformacoes
```
[a, b]   [e, f]   [ae+bg, af+bh]
[c, d] x [g, h] = [ce+dg, cf+dh]
```
> Cada camada de uma rede neural e essencialmente uma multiplicacao de matrizes + funcao de ativacao.

**Transposicao**: trocar linhas por colunas
```
[1, 2, 3]T = [1]
              [2]
              [3]
```

### Norma de um Vetor (Magnitude)
```
||v|| = sqrt(v1^2 + v2^2 + ... + vn^2)
```
- Norma L2 (euclidiana): distancia do vetor a origem
- Usada para regularizacao e normalizacao

### Autovetores e Autovalores (Eigenvalues)
- Direcoes em que uma transformacao apenas escala (nao rotaciona)
- Usados em PCA (reducao de dimensionalidade)
- `A * v = lambda * v` (A transforma v, mas v so muda de escala por lambda)

> Referencia: 3Blue1Brown - Essence of Linear Algebra (serie visual excelente)
> https://www.3blue1brown.com/topics/linear-algebra

> MIT OpenCourseWare - Linear Algebra (Gilbert Strang):
> https://ocw.mit.edu/courses/18-06-linear-algebra-spring-2010/

---

## 2.2 Calculo - Como Modelos Aprendem

O treinamento de AI e fundamentalmente um problema de **otimizacao**: encontrar os parametros que minimizam o erro. Calculo nos da as ferramentas para isso.

### Derivada - Taxa de Mudanca
```
f(x) = x^2
f'(x) = 2x     (derivada: quao rapido f muda quando x muda)
```
- Se f'(x) > 0: funcao crescendo (subindo)
- Se f'(x) < 0: funcao decrescendo (descendo)
- Se f'(x) = 0: ponto critico (minimo, maximo ou sela)

### Gradiente - Derivada em Varias Dimensoes
```
f(x, y) = x^2 + y^2
grad f = [df/dx, df/dy] = [2x, 2y]
```
- O gradiente aponta na direcao de **maior crescimento** da funcao
- Para **minimizar**, andamos na direcao **oposta** ao gradiente

### Gradient Descent - O Algoritmo Central de ML
```
parametro_novo = parametro_atual - learning_rate * gradiente
```

1. Calcule a loss (erro) do modelo
2. Calcule o gradiente da loss em relacao a cada parametro
3. Atualize cada parametro na direcao oposta ao gradiente
4. Repita ate convergir

> Visualizacao interativa: https://distill.pub/2017/momentum/

### Regra da Cadeia (Chain Rule)
```
Se y = f(g(x)), entao dy/dx = f'(g(x)) * g'(x)
```
- Fundamental para **backpropagation** em redes neurais
- Permite calcular gradientes em redes com muitas camadas

### Derivada Parcial
- Derivar em relacao a uma variavel, mantendo as outras fixas
- Cada peso da rede neural tem sua derivada parcial

> Referencia: 3Blue1Brown - Essence of Calculus
> https://www.3blue1brown.com/topics/calculus

> Khan Academy - Calculus:
> https://www.khanacademy.org/math/calculus-1

---

## 2.3 Probabilidade e Estatistica - Lidando com Incerteza

AI lida com dados ruidosos e previsoes incertas. Probabilidade e a linguagem da incerteza.

### Probabilidade Basica

```
P(A) = numero de resultados favoraveis / total de resultados
P(A) esta entre 0 e 1
P(A) + P(nao A) = 1
```

### Probabilidade Condicional
```
P(A|B) = P(A e B) / P(B)
```
"Qual a probabilidade de A, dado que B aconteceu?"

Exemplo: P(spam | contem "gratis") = P(spam E contem "gratis") / P(contem "gratis")

### Teorema de Bayes
```
P(A|B) = P(B|A) * P(A) / P(B)
```
- Atualiza crencas com novas evidencias
- Base dos classificadores bayesianos
- Usado em sistemas de recomendacao e diagnostico

> Referencia: Bayes' theorem visual: https://www.3blue1brown.com/lessons/bayes-theorem

### Distribuicoes de Probabilidade

**Distribuicao Normal (Gaussiana)**:
- Forma de sino, definida por media (mu) e desvio padrao (sigma)
- Muitos fenomenos naturais seguem essa distribuicao
- Inicializacao de pesos em redes neurais usa gaussiana

**Distribuicao de Bernoulli**: sucesso/fracasso (classificacao binaria)

**Distribuicao Softmax**: transforma scores em probabilidades (soma = 1)
```
softmax(zi) = e^zi / sum(e^zj para todo j)
```
> Usada na camada final de classificadores neurais

### Estatistica Descritiva
| Medida | O que mede | Formula |
|--------|-----------|---------|
| **Media** | Valor central | sum(xi) / n |
| **Mediana** | Valor do meio (ordenado) | - |
| **Variancia** | Dispersao dos dados | sum((xi - media)^2) / n |
| **Desvio padrao** | Raiz da variancia | sqrt(variancia) |
| **Correlacao** | Relacao linear entre variaveis | cov(X,Y) / (std(X)*std(Y)) |

### Maxima Verossimilhanca (Maximum Likelihood)
- Encontrar parametros que tornam os dados observados mais provaveis
- Base matematica de muitos algoritmos de ML
- Loss function de classificacao (cross-entropy) vem de MLE

> Referencia: Khan Academy - Statistics & Probability:
> https://www.khanacademy.org/math/statistics-probability

> Stanford CS229 - Probability Review:
> https://cs229.stanford.edu/section/cs229-prob.pdf

---

## 2.4 Otimizacao - Encontrando o Melhor

### Funcao Objetivo (Loss Function)
- Funcao que queremos **minimizar** (ou maximizar)
- Mede o quao longe estamos da resposta correta
- Exemplos: MSE (regressao), Cross-Entropy (classificacao)

### Minimos Locais vs Globais
```
      *
     / \    *     <- minimos locais
    /   \  / \
   /     \/   \  <- minimo global (o mais profundo)
```
- Gradient descent pode ficar preso em minimos locais
- Na pratica, em alta dimensao, minimos locais tendem a ser bons o suficiente

### Variantes de Gradient Descent
| Variante | Descricao |
|----------|-----------|
| **Batch GD** | Usa todos os dados a cada passo (lento, preciso) |
| **Stochastic GD (SGD)** | Usa 1 exemplo por passo (rapido, ruidoso) |
| **Mini-batch GD** | Usa N exemplos por passo (equilibrio) |
| **Adam** | SGD + momentum + learning rate adaptativo (mais usado) |

> Referencia: Sebastian Ruder - Gradient Descent Overview:
> https://ruder.io/optimizing-gradient-descent/

### Learning Rate
```
muito alto:   oscila, nao converge  ~~~~
muito baixo:  converge lento        ____....
ideal:        converge suave        \___
```

> Referencia: Distill - Learning Rate Schedules:
> https://distill.pub/2017/momentum/

---

## 2.5 Teoria da Informacao (Essenciais)

### Entropia
```
H(X) = -sum(P(xi) * log2(P(xi)))
```
- Mede a "surpresa media" ou "incerteza" de uma distribuicao
- Moeda justa: H = 1 bit (maxima incerteza para 2 opcoes)
- Moeda viciada (99% cara): H ≈ 0.08 bits (quase certo, pouca informacao)

### Cross-Entropy
```
H(P, Q) = -sum(P(xi) * log(Q(xi)))
```
- Mede o quao bem a distribuicao Q aproxima P
- **Loss function padrao para classificacao em deep learning**
- Se Q = P, cross-entropy = entropia (minimo possivel)

### KL Divergence
```
KL(P || Q) = H(P, Q) - H(P)
```
- Mede a "distancia" entre duas distribuicoes
- Usada em VAEs, RLHF, e destilacao de modelos
- Nao e simetrica: KL(P||Q) != KL(Q||P)

> Referencia: Chris Olah - Visual Information Theory:
> https://colah.github.io/posts/2015-09-Visual-Information/

---

## Referencias Oficiais do Modulo

1. 3Blue1Brown - Linear Algebra: https://www.3blue1brown.com/topics/linear-algebra
2. 3Blue1Brown - Calculus: https://www.3blue1brown.com/topics/calculus
3. 3Blue1Brown - Neural Networks: https://www.3blue1brown.com/topics/neural-networks
4. MIT OCW - Linear Algebra: https://ocw.mit.edu/courses/18-06-linear-algebra-spring-2010/
5. Khan Academy - Statistics: https://www.khanacademy.org/math/statistics-probability
6. Stanford CS229 - Probability Review: https://cs229.stanford.edu/section/cs229-prob.pdf
7. Distill - Momentum: https://distill.pub/2017/momentum/
8. Chris Olah - Visual Information Theory: https://colah.github.io/posts/2015-09-Visual-Information/
9. Mathematics for Machine Learning (livro gratuito): https://mml-book.github.io/

---

## Exercicios Teoricos

**ET-01**: Dado os vetores a = [2, 3, 1] e b = [1, 0, 4], calcule:
- a) Soma a + b
- b) Produto escalar a . b
- c) Norma L2 de a

**ET-02**: Explique com suas palavras por que o gradient descent funciona. O que acontece se o learning rate for muito grande? E muito pequeno?

**ET-03**: O Teorema de Bayes diz: P(doente|positivo) = P(positivo|doente) * P(doente) / P(positivo). Se um teste tem 99% de acuracia e a doenca afeta 1 em 10.000 pessoas, qual a probabilidade real de estar doente dado um teste positivo? (Calcule numericamente)

**ET-04**: Por que a cross-entropy e usada como loss function em classificacao ao inves do erro quadratico medio (MSE)?

**ET-05**: Explique a diferenca entre minimo local e minimo global. Por que em redes neurais profundas isso e menos problematico do que parece?

**ET-06**: O que a regra da cadeia tem a ver com backpropagation? Explique conceitualmente.

---

## Exercicios Praticos

**EP-01 - Algebra Linear em Python**:
```python
import numpy as np

# Crie dois vetores de dimensao 5
# Calcule: soma, dot product, norma L2, angulo entre eles
# Crie duas matrizes 3x3 e multiplique-as
# Verifique que (AB)T = BT * AT
```

**EP-02 - Gradient Descent na Mao**:
```python
# Implemente gradient descent para minimizar f(x) = (x - 3)^2
# 1. Comece com x = 10
# 2. Calcule f'(x) = 2(x-3)
# 3. Atualize: x = x - lr * f'(x)
# 4. Repita 50 vezes com lr = 0.1
# 5. Plote x ao longo das iteracoes
# 6. Experimente com lr = 0.01, 0.5, 1.1 - o que muda?
```

**EP-03 - Probabilidade Bayesiana**:
```python
# Implemente um classificador Naive Bayes simplificado
# Dataset: emails com palavras ("gratis", "reuniao", "click", "projeto")
# Classes: spam / nao-spam
# Use Teorema de Bayes para classificar novos emails
# Calcule P(spam | palavras do email)
```

**EP-04 - Visualizar Distribuicoes**:
```python
import matplotlib.pyplot as plt
import numpy as np

# 1. Gere 10.000 amostras de distribuicao normal (media=0, std=1)
# 2. Plote o histograma
# 3. Sobreponha a curva teorica
# 4. Calcule entropia empirica
# 5. Compare com distribuicao uniforme (mesma faixa)
```

**EP-05 - Cross-Entropy na Pratica**:
```python
# Dados: 5 exemplos com labels verdadeiros [1, 0, 1, 1, 0]
# Modelo A prediz probabilidades: [0.9, 0.1, 0.8, 0.7, 0.3]
# Modelo B prediz probabilidades: [0.6, 0.4, 0.6, 0.6, 0.4]
# Calcule a cross-entropy de cada modelo
# Qual modelo e melhor? Por que?
```

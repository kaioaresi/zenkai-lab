# Modulo 07 - Redes Neurais: Fundamentos

> "Uma rede neural e um aproximador universal de funcoes." - Teorema da Aproximacao Universal

---

## 7.1 O Neuronio Artificial (Perceptron)

Inspirado no neuronio biologico, o perceptron e a unidade basica de uma rede neural.

```
   x1 --w1--\
   x2 --w2----> [Soma ponderada + bias] -> [Funcao de ativacao] -> output
   x3 --w3--/

   z = w1*x1 + w2*x2 + w3*x3 + b
   a = activation(z)
```

- **Inputs (x)**: dados de entrada
- **Weights (w)**: importancia de cada input (o que o modelo aprende)
- **Bias (b)**: permite deslocar a funcao
- **Funcao de ativacao**: introduz nao-linearidade

> Rosenblatt (1957) - The Perceptron: https://blogs.umass.edu/brain-wars/files/2016/03/rosenblatt-1957.pdf

---

## 7.2 Funcoes de Ativacao

Sem funcoes de ativacao, uma rede neural profunda seria equivalente a uma unica camada linear. Ativacoes introduzem a nao-linearidade necessaria para aprender padroes complexos.

### Sigmoid
```
sigmoid(z) = 1 / (1 + e^(-z))
Range: (0, 1)

      1 |          ___________
        |        /
    0.5 |-------/
        |      /
      0 |_____/
        -6   0   6
```
- Usada historicamente em camadas ocultas
- **Problema**: gradientes quase zero para z muito grande ou pequeno (vanishing gradient)
- **Uso atual**: camada de saida para classificacao binaria

### Tanh
```
tanh(z) = (e^z - e^(-z)) / (e^z + e^(-z))
Range: (-1, 1)
```
- Centrada em zero (melhor que sigmoid para camadas ocultas)
- Ainda sofre de vanishing gradient

### ReLU (Rectified Linear Unit)
```
ReLU(z) = max(0, z)

        |       /
        |      /
        |     /
        |    /
   _____|___/
        0
```
- **A ativacao mais usada em deep learning**
- Simples, rapida, sem vanishing gradient para z > 0
- **Problema**: "dying ReLU" - neuronios com z < 0 morrem (gradiente = 0)

### Leaky ReLU
```
LeakyReLU(z) = z if z > 0, else 0.01*z
```
- Resolve dying ReLU (pequeno gradiente para z < 0)

### GELU (Gaussian Error Linear Unit)
```
GELU(z) = z * Φ(z)    (onde Φ e a CDF da distribuicao normal padrao)
Aproximacao: GELU(z) ≈ z * sigmoid(1.702 * z)
```
- Usada em Transformers modernos (BERT, GPT)
- Suave, diferenciavel em todo ponto

### SiLU / Swish
```
SiLU(z) = z * sigmoid(z)
```
- Usada em modelos recentes (EfficientNet, etc.)

### Softmax (Camada de Saida)
```
softmax(zi) = e^zi / sum(e^zj)
```
- Converte scores em probabilidades (soma = 1)
- Usada na camada final para classificacao multiclasse

### Resumo: Qual Ativacao Usar
| Camada | Ativacao Recomendada |
|--------|---------------------|
| Camadas ocultas (geral) | ReLU ou Leaky ReLU |
| Camadas ocultas (Transformer) | GELU |
| Saida (binaria) | Sigmoid |
| Saida (multiclasse) | Softmax |
| Saida (regressao) | Linear (sem ativacao) |

> Referencia: Deep Learning Book - Cap. 6:
> https://www.deeplearningbook.org/contents/mlp.html

---

## 7.3 Arquitetura de uma Rede Neural

### Feedforward Neural Network (MLP)
```
Input Layer    Hidden Layer 1    Hidden Layer 2    Output Layer
  (x1) ---------> (h1) ----------> (h5) ----------> (y1)
  (x2) ---------> (h2) ----------> (h6) ----------> (y2)
  (x3) ---------> (h3) ----------> (h7)
                   (h4)
```

- **Input layer**: recebe os dados (nao processa)
- **Hidden layers**: camadas internas (onde o aprendizado acontece)
- **Output layer**: produz a predicao final
- **Fully connected (Dense)**: cada neuronio conecta a todos da camada anterior

### Terminologia
| Termo | Significado |
|-------|------------|
| **Depth** | Numero de camadas (deep = muitas camadas) |
| **Width** | Numero de neuronios por camada |
| **Parameters** | Total de pesos + biases (o que o modelo aprende) |
| **Architecture** | Estrutura de camadas e conexoes |

### Forward Pass (Propagacao Direta)
```
Para cada camada l:
  z[l] = W[l] * a[l-1] + b[l]    (combinacao linear)
  a[l] = activation(z[l])         (aplicar ativacao)
```
- Dados fluem da entrada para a saida
- Cada camada transforma a representacao

---

## 7.4 Backpropagation - Como Redes Aprendem

O algoritmo que tornou deep learning possivel. Usa a **regra da cadeia** para calcular gradientes de cada peso em relacao a loss.

### Passo a Passo
```
1. Forward pass: calcular output e loss
2. Calcular gradiente da loss em relacao ao output
3. Propagar gradientes para tras, camada por camada (chain rule)
4. Atualizar cada peso: w = w - lr * dL/dw
5. Repetir
```

### Intuitivamente
```
Loss = 5.2 (quero minimizar)

dLoss/dw3 = ? (quanto a loss muda se eu ajustar w3?)
  -> Chain rule: dLoss/da3 * da3/dz3 * dz3/dw3

Se dLoss/dw3 = +0.3:
  w3_novo = w3 - lr * 0.3  (diminuir w3 reduz a loss)
```

### Vanishing / Exploding Gradients
| Problema | Causa | Sintoma | Solucao |
|----------|-------|---------|---------|
| **Vanishing** | Gradientes ficam muito pequenos | Camadas iniciais aprendem muito lentamente | ReLU, skip connections, BatchNorm |
| **Exploding** | Gradientes ficam muito grandes | Pesos divergem (NaN) | Gradient clipping, inicializacao cuidadosa |

> Referencia: Rumelhart, Hinton & Williams (1986) - Learning representations by back-propagating errors:
> https://www.nature.com/articles/323533a0

> 3Blue1Brown - Backpropagation:
> https://www.3blue1brown.com/lessons/backpropagation

---

## 7.5 Otimizadores

### SGD (Stochastic Gradient Descent)
```
w = w - lr * gradient
```
- Simples, mas pode oscilar e convergir devagar

### SGD + Momentum
```
v = beta * v + gradient       (acumula "velocidade")
w = w - lr * v
```
- Usa "inercia" para suavizar oscilacoes
- Acelera convergencia em direcoes consistentes

### Adam (Adaptive Moment Estimation)
```
m = beta1 * m + (1-beta1) * gradient          (primeiro momento - media)
v = beta2 * v + (1-beta2) * gradient^2        (segundo momento - variancia)
w = w - lr * m / (sqrt(v) + epsilon)
```
- **O otimizador mais usado atualmente**
- Adapta learning rate para cada parametro
- Combina momentum + learning rates adaptativos
- Defaults: beta1=0.9, beta2=0.999, lr=0.001

### AdamW
- Adam com weight decay desacoplado
- Preferido para treinar Transformers

| Otimizador | Quando usar |
|-----------|-------------|
| SGD + Momentum | Generalizacao final superior (com paciencia) |
| Adam | Default rapido para a maioria dos casos |
| AdamW | Transformers e modelos grandes |

> Referencia: Kingma & Ba (2014) - Adam:
> https://arxiv.org/abs/1412.6980

---

## 7.6 Tecnicas de Regularizacao

### Dropout
```
Treino: desliga aleatoriamente p% dos neuronios a cada batch
Inferencia: usa todos (com escala)

Camada completa:    [o  o  o  o  o]
Com dropout (p=0.3): [o  X  o  X  o]  (X = desligado)
```
- Forca a rede a nao depender de neuronios especificos
- Equivalente a treinar um ensemble implicitamente
- p tipico: 0.2 a 0.5

### Batch Normalization
```
Para cada mini-batch:
  1. Calcular media e variancia do batch
  2. Normalizar: x_norm = (x - media) / sqrt(var + epsilon)
  3. Escalar e deslocar: y = gamma * x_norm + beta (parametros aprendiveis)
```
- Estabiliza e acelera o treino
- Permite learning rates maiores
- Efeito regularizador leve

### Weight Decay (L2)
- Adiciona penalidade pela magnitude dos pesos na loss
- `Loss_total = Loss_dados + lambda * sum(w^2)`
- Previne pesos muito grandes

### Early Stopping
- Monitora validation loss durante treino
- Para quando comeca a subir (sinal de overfitting)
- Mantém os pesos da melhor epoch

### Data Augmentation
- Gera variações artificiais dos dados de treino
- Imagens: flip, rotação, crop, ajuste de cor
- Texto: back-translation, paráfrase, substituição de sinônimos
- Áudio: pitch shift, time stretch, noise injection

---

## 7.7 Inicializacao de Pesos

Pesos iniciais importam. Inicializacao ruim = treino lento ou que nao converge.

| Metodo | Formula | Quando usar |
|--------|---------|-------------|
| **Xavier/Glorot** | W ~ N(0, 2/(n_in + n_out)) | Sigmoid, Tanh |
| **He/Kaiming** | W ~ N(0, sqrt(2/n_in)) | ReLU e variantes |
| **Zeros** | W = 0 | NUNCA (todos neuronios identicos) |

> Referencia: He et al. (2015) - Delving Deep into Rectifiers:
> https://arxiv.org/abs/1502.01852

---

## 7.8 Hiperparametros de Redes Neurais

| Hiperparametro | Range tipico | Efeito |
|----------------|-------------|--------|
| Learning rate | 1e-4 a 1e-2 | Muito importante - tunar primeiro |
| Batch size | 32 a 512 | Maior = mais estavel, menor = mais regularizacao |
| Num. camadas | 2 a 10 (MLP) | Mais camadas = mais capacidade |
| Neuronios/camada | 64 a 1024 | Mais = mais capacidade |
| Dropout rate | 0.1 a 0.5 | Mais = mais regularizacao |
| Weight decay | 1e-5 a 1e-2 | Mais = pesos menores |
| Epochs | 10 a 1000 | Usar early stopping |

### Learning Rate Schedule
- **Step decay**: reduz lr a cada N epochs
- **Cosine annealing**: lr segue curva coseno
- **Warmup**: comeca com lr baixo, aumenta gradualmente
- **OneCycleLR**: sobe e desce lr durante treino

---

## Referencias Oficiais do Modulo

1. Deep Learning Book (Goodfellow, Bengio, Courville): https://www.deeplearningbook.org/
2. 3Blue1Brown - Neural Networks: https://www.3blue1brown.com/topics/neural-networks
3. PyTorch Tutorials: https://pytorch.org/tutorials/
4. TensorFlow Neural Network Playground: https://playground.tensorflow.org/
5. Stanford CS231n - Neural Networks: https://cs231n.github.io/
6. Kingma & Ba (2014) - Adam Optimizer: https://arxiv.org/abs/1412.6980
7. MIT 6.S191 - Intro to Deep Learning: https://introtodeeplearning.com/

---

## Exercicios Teoricos

**ET-01**: Por que funcoes de ativacao nao-lineares sao necessarias? O que aconteceria se usassemos apenas ativacoes lineares em uma rede de 10 camadas?

**ET-02**: Explique backpropagation em termos simples. O que a regra da cadeia tem a ver com isso?

**ET-03**: Qual a diferenca entre vanishing e exploding gradients? Quais tecnicas resolvem cada problema?

**ET-04**: Por que Dropout funciona como regularizador? Qual a analogia com ensemble de modelos?

**ET-05**: Explique por que inicializar todos os pesos com zero e uma pessima ideia (dica: simetria).

**ET-06**: Adam combina dois conceitos de otimizacao. Quais sao e por que a combinacao e poderosa?

---

## Exercicios Praticos

**EP-01 - Neural Network Playground**:
```
1. Acesse https://playground.tensorflow.org/
2. Teste o dataset "circle" (padrao nao-linear)
3. Comece com 1 camada oculta de 2 neuronios - funciona?
4. Aumente para 4 neuronios - funciona agora?
5. Teste com ativacao Linear vs ReLU vs Tanh
6. Qual a configuracao minima para resolver cada dataset?
```

**EP-02 - MLP do Zero com NumPy**:
```python
import numpy as np

# Implemente uma rede neural de 2 camadas SEM frameworks
# 1. Classe NeuralNetwork com:
#    - __init__: inicializar pesos (He initialization)
#    - forward: propagacao direta com ReLU
#    - backward: backpropagation manual
#    - train: loop de treino com SGD
# 2. Treine no dataset XOR: [[0,0],[0,1],[1,0],[1,1]] -> [0,1,1,0]
# 3. Plote a loss ao longo das epochs
# 4. O modelo converge? Quantas epochs precisa?
```

**EP-03 - MLP com PyTorch**:
```python
import torch
import torch.nn as nn

# 1. Crie um MLP com PyTorch para classificar MNIST
# 2. Arquitetura: 784 -> 256 -> 128 -> 10
# 3. Use ReLU, Dropout(0.2), CrossEntropyLoss, Adam
# 4. Treine por 20 epochs
# 5. Plote: train loss, val loss, val accuracy por epoch
# 6. Adicione BatchNorm - melhora a convergencia?
```

**EP-04 - Impacto do Learning Rate**:
```python
# 1. Use o modelo do EP-03
# 2. Treine com lr = [0.0001, 0.001, 0.01, 0.1, 1.0]
# 3. Plote as 5 curvas de loss no mesmo grafico
# 4. Qual lr convergiu mais rapido? Qual divergiu?
# 5. Adicione cosine annealing ao melhor lr - melhora?
```

**EP-05 - Regularizacao na Pratica**:
```python
# 1. Crie um MLP overparameterizado (ex: 3 camadas de 512)
# 2. Treine SEM regularizacao - observe overfitting
# 3. Adicione Dropout (0.3) - melhora?
# 4. Adicione Weight Decay (1e-4) - melhora?
# 5. Adicione Early Stopping - quando para?
# 6. Combine todos - qual a melhor combinacao?
# 7. Plote train vs val loss para cada configuracao
```

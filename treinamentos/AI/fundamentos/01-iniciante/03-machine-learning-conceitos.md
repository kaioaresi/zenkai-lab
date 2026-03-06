# Modulo 03 - Machine Learning: Conceitos Centrais

> "Um programa aprende da experiencia E com respeito a tarefa T e medida de performance P, se sua performance em T medida por P melhora com experiencia E." - Tom Mitchell (1997)

---

## 3.1 O que e Machine Learning

Machine Learning e a capacidade de um sistema **aprender padroes a partir de dados** sem ser explicitamente programado para cada caso.

**Programacao tradicional**: humano escreve regras
```
Regras + Dados -> Programa -> Saida
```

**Machine Learning**: maquina descobre as regras
```
Dados + Saidas esperadas -> Algoritmo de ML -> Modelo (regras aprendidas)
```

> Referencia: Tom Mitchell - Machine Learning (1997):
> http://www.cs.cmu.edu/~tom/mlbook.html

---

## 3.2 Tipos de Aprendizado

### Aprendizado Supervisionado
- **Input**: dados rotulados (X, y) - exemplos com resposta correta
- **Objetivo**: aprender funcao f tal que f(X) ≈ y
- **Exemplos**: classificacao de emails (spam/nao-spam), prever preco de imovel

| Subtipo | Saida | Exemplo |
|---------|-------|---------|
| **Classificacao** | Categoria discreta | Diagnostico (doente/saudavel) |
| **Regressao** | Valor continuo | Prever temperatura amanha |

### Aprendizado Nao-Supervisionado
- **Input**: dados sem rotulos (apenas X)
- **Objetivo**: encontrar estrutura/padroes ocultos nos dados
- **Exemplos**: segmentacao de clientes, compressao de dados

| Subtipo | O que faz | Exemplo |
|---------|-----------|---------|
| **Clustering** | Agrupa dados similares | K-means, DBSCAN |
| **Reducao de dimensionalidade** | Comprime features | PCA, t-SNE, UMAP |
| **Deteccao de anomalias** | Encontra outliers | Isolation Forest |

### Aprendizado por Reforco (Reinforcement Learning)
- **Input**: ambiente com estados, acoes e recompensas
- **Objetivo**: aprender politica que maximiza recompensa acumulada
- **Exemplos**: jogos (AlphaGo), robotica, RLHF em LLMs

```
Agente -> Acao -> Ambiente -> Estado + Recompensa -> Agente (loop)
```

### Aprendizado Auto-Supervisionado
- **Input**: dados sem rotulos, mas o modelo cria seus proprios rotulos
- **Objetivo**: aprender representacoes uteis dos dados
- **Exemplos**: BERT (mascarar palavras), GPT (prever proxima palavra)
- **Importancia**: base dos LLMs modernos

> Referencia: Stanford CS229 - Machine Learning:
> https://cs229.stanford.edu/

---

## 3.3 O Pipeline de Machine Learning

```
1. Definir problema
   |
2. Coletar dados
   |
3. Explorar e limpar dados (EDA)
   |
4. Feature engineering
   |
5. Dividir dados (train/val/test)
   |
6. Escolher modelo
   |
7. Treinar modelo
   |
8. Avaliar no validation set
   |
9. Tunar hiperparametros
   |
10. Avaliar no test set (APENAS UMA VEZ)
    |
11. Deploy e monitoramento
```

---

## 3.4 Train/Validation/Test Split

Nunca avalie um modelo nos mesmos dados em que ele treinou. Isso e como decorar a prova.

```
Dataset completo
├── Train (60-80%)      <- modelo aprende aqui
├── Validation (10-20%) <- tuning de hiperparametros
└── Test (10-20%)       <- avaliacao final (nao tocar ate o fim)
```

**Por que 3 conjuntos?**
- **Train**: modelo ajusta parametros
- **Validation**: voce ajusta hiperparametros (sem contaminar o test)
- **Test**: avaliacao final honesta (simula dados do mundo real)

**Cross-Validation (K-Fold)**:
```
Fold 1: [VAL][Train][Train][Train][Train]
Fold 2: [Train][VAL][Train][Train][Train]
Fold 3: [Train][Train][VAL][Train][Train]
Fold 4: [Train][Train][Train][VAL][Train]
Fold 5: [Train][Train][Train][Train][VAL]
```
- Divide dados em K partes
- Treina K vezes, cada vez com uma parte diferente como validacao
- Media dos K resultados = estimativa mais robusta

---

## 3.5 Bias vs Variance (O Dilema Central)

### Underfitting (High Bias)
- Modelo muito simples para capturar padroes
- Erro alto no treino E na validacao
- Solucao: modelo mais complexo, mais features

### Overfitting (High Variance)
- Modelo memoriza o treino (incluindo ruido)
- Erro baixo no treino, alto na validacao
- Solucao: mais dados, regularizacao, modelo mais simples

```
Erro
 |
 |  \                    /
 |   \   Validation     /
 |    \   Error        /     <- overfitting
 |     \             /
 |      \___________/   <- sweet spot
 |       ___________
 |      / Train Error \
 |     /               \    <- underfitting
 |____/________________ \___
     Complexidade do modelo ->
```

### Regularizacao - Combatendo Overfitting
| Tecnica | Como funciona |
|---------|--------------|
| **L1 (Lasso)** | Penaliza soma dos valores absolutos dos pesos -> esparsidade |
| **L2 (Ridge)** | Penaliza soma dos quadrados dos pesos -> pesos pequenos |
| **Dropout** | Desliga neuronios aleatoriamente durante treino |
| **Early Stopping** | Para o treino quando validation error comeca a subir |
| **Data Augmentation** | Gera variacoes dos dados de treino |

> Referencia: Bias-Variance Tradeoff visual:
> https://www.cs.cornell.edu/courses/cs4780/2018fa/lectures/lecturenote12.html

---

## 3.6 Features e Representacao

### O que sao Features
- Atributos/caracteristicas dos dados que o modelo usa para aprender
- Exemplo: para prever preco de casa -> area, quartos, localizacao, idade

### Feature Engineering
- Processo de criar/transformar features para melhorar o modelo
- Historicamente era 80% do trabalho de ML
- Deep learning aprendeu a extrair features automaticamente, mas feature engineering ainda importa

| Tecnica | O que faz | Exemplo |
|---------|-----------|---------|
| **Normalizacao** | Escala para [0,1] | Min-Max scaling |
| **Padronizacao** | Media=0, std=1 | Z-score |
| **One-Hot Encoding** | Categorias -> vetores binarios | cor: [1,0,0]=vermelho |
| **Binning** | Agrupa valores continuos | idade: jovem/adulto/idoso |
| **Feature Crossing** | Combina features | area * quartos |
| **Log Transform** | Reduz assimetria | log(preco) |

### Curse of Dimensionality
- Com muitas features, dados ficam "esparsos"
- Distancias perdem significado em alta dimensao
- Solucao: reducao de dimensionalidade (PCA), feature selection

---

## 3.7 Hiperparametros vs Parametros

| | Parametros | Hiperparametros |
|---|---|---|
| **Quem define** | O modelo aprende | Voce define antes do treino |
| **Quando muda** | Durante o treino | Antes do treino (tuning) |
| **Exemplos** | Pesos, bias | Learning rate, num. camadas, batch size |

### Tuning de Hiperparametros
- **Grid Search**: testa todas as combinacoes de uma grade
- **Random Search**: testa combinacoes aleatorias (geralmente melhor)
- **Bayesian Optimization**: usa resultados anteriores para guiar a busca
- **Optuna/Hyperopt**: ferramentas automatizadas

> Referencia: Bergstra & Bengio (2012) - Random Search for Hyper-Parameter Optimization:
> https://www.jmlr.org/papers/v13/bergstra12a.html

---

## 3.8 No Free Lunch Theorem

> "Nenhum algoritmo e melhor que todos os outros em todos os problemas."

- Nao existe modelo universalmente superior
- O melhor modelo depende do problema, dos dados e das restricoes
- Por isso testamos multiplos algoritmos e comparamos

> Referencia: Wolpert & Macready (1997):
> https://ieeexplore.ieee.org/document/585893

---

## Referencias Oficiais do Modulo

1. Stanford CS229 - Machine Learning: https://cs229.stanford.edu/
2. Andrew Ng - Machine Learning (Coursera): https://www.coursera.org/learn/machine-learning
3. scikit-learn Documentation: https://scikit-learn.org/stable/user_guide.html
4. Google ML Crash Course: https://developers.google.com/machine-learning/crash-course
5. Mathematics for Machine Learning: https://mml-book.github.io/
6. Pattern Recognition and Machine Learning (Bishop): https://www.microsoft.com/en-us/research/publication/pattern-recognition-machine-learning/
7. Kaggle Learn: https://www.kaggle.com/learn

---

## Exercicios Teoricos

**ET-01**: Um modelo tem 95% de acuracia no treino e 60% na validacao. Isso e underfitting ou overfitting? Quais tecnicas voce usaria para resolver?

**ET-02**: Explique por que voce NUNCA deve tunar hiperparametros usando o test set. O que acontece se voce fizer isso?

**ET-03**: Classifique cada problema como supervisionado (classificacao ou regressao), nao-supervisionado, ou reforco:
- a) Prever se um cliente vai cancelar a assinatura
- b) Agrupar noticias por topico sem categorias pre-definidas
- c) Treinar um robo para andar
- d) Prever o preco de acoes amanha
- e) Detectar transacoes fraudulentas
- f) Comprimir imagens mantendo qualidade

**ET-04**: O que e o "No Free Lunch Theorem" e qual a implicacao pratica para um engenheiro de ML?

**ET-05**: Explique a diferenca entre aprendizado supervisionado e auto-supervisionado. Por que auto-supervisionado e tao importante para LLMs?

**ET-06**: Por que cross-validation e melhor que um unico train/val split? Quando voce NAO usaria cross-validation?

---

## Exercicios Praticos

**EP-01 - Exploracao com scikit-learn**:
```python
from sklearn.datasets import load_iris
from sklearn.model_selection import train_test_split, cross_val_score
from sklearn.tree import DecisionTreeClassifier

# 1. Carregue o dataset Iris
# 2. Divida em train (70%) e test (30%)
# 3. Treine um DecisionTreeClassifier
# 4. Avalie no train e no test
# 5. O modelo esta overfitting? Como voce sabe?
# 6. Use cross-validation 5-fold e compare
```

**EP-02 - Bias vs Variance na Pratica**:
```python
from sklearn.preprocessing import PolynomialFeatures
from sklearn.linear_model import LinearRegression
import numpy as np

# 1. Gere dados sinteticos: y = sin(x) + ruido
# 2. Treine modelos polinomiais de grau 1, 3, 5, 10, 20
# 3. Plote os modelos sobre os dados
# 4. Calcule train error e validation error para cada grau
# 5. Identifique visualmente underfitting e overfitting
# 6. Qual grau e o melhor? (bias-variance tradeoff)
```

**EP-03 - Feature Engineering**:
```python
import pandas as pd

# 1. Baixe o dataset Titanic do Kaggle
# 2. Explore os dados (EDA): distribuicoes, valores nulos, correlacoes
# 3. Crie pelo menos 3 novas features:
#    - Titulo extraido do nome (Mr, Mrs, Dr)
#    - Tamanho da familia (SibSp + Parch)
#    - Faixa etaria (bins)
# 4. Compare acuracia de um modelo com e sem as novas features
```

**EP-04 - Overfitting e Regularizacao**:
```python
from sklearn.linear_model import LinearRegression, Ridge, Lasso

# 1. Gere dataset com 20 features, mas apenas 3 sao relevantes
# 2. Treine LinearRegression, Ridge e Lasso
# 3. Compare coeficientes - Lasso zerou os irrelevantes?
# 4. Plote learning curves de cada modelo
# 5. Qual generaliza melhor?
```

**EP-05 - Hyperparameter Tuning**:
```python
from sklearn.model_selection import GridSearchCV, RandomizedSearchCV
from sklearn.ensemble import RandomForestClassifier

# 1. Use o dataset Iris
# 2. Defina grid de hiperparametros para RandomForest:
#    n_estimators: [10, 50, 100, 200]
#    max_depth: [3, 5, 10, None]
#    min_samples_split: [2, 5, 10]
# 3. Execute GridSearchCV e RandomizedSearchCV
# 4. Compare: qual encontrou melhores parametros?
# 5. Quanto tempo cada abordagem levou?
```

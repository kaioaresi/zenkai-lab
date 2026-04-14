# Modulo 04 - Modelos Classicos de Machine Learning

> Antes de deep learning, estes modelos dominaram (e ainda sao uteis).

---

## 4.1 Regressao Linear

O modelo mais simples de ML. Encontra uma reta (ou hiperplano) que melhor ajusta os dados.

```
y = w1*x1 + w2*x2 + ... + wn*xn + b
```
- **w** (pesos): importancia de cada feature
- **b** (bias/intercepto): valor base
- **Loss**: Mean Squared Error (MSE) = media((y_real - y_previsto)^2)

### Quando usar
- Relacao aproximadamente linear entre features e target
- Interpretabilidade e importante (cada peso tem significado claro)
- Baseline rapido para problemas de regressao

### Limitacoes
- Assume relacao linear (nao captura padroes complexos)
- Sensivel a outliers
- Assume independencia entre features (multicolinearidade prejudica)

> Referencia: scikit-learn - Linear Regression:
> https://scikit-learn.org/stable/modules/linear_model.html

---

## 4.2 Regressao Logistica

Apesar do nome, e um modelo de **classificacao**. Aplica funcao sigmoide na regressao linear para produzir probabilidades.

```
P(y=1|x) = sigmoid(w*x + b) = 1 / (1 + e^(-(w*x + b)))
```

### Funcao Sigmoide
```
         1.0 |          ___________
             |        /
         0.5 |-------/------------ (limiar de decisao)
             |      /
         0.0 |_____/
             -6   -3    0    3    6
```
- Comprime qualquer valor para o intervalo [0, 1]
- Output interpretavel como probabilidade
- Limiar padrao: 0.5 (ajustavel)

### Loss: Binary Cross-Entropy
```
L = -[y*log(p) + (1-y)*log(1-p)]
```

### Quando usar
- Classificacao binaria (sim/nao, spam/nao-spam)
- Probabilidades calibradas sao necessarias
- Interpretabilidade dos coeficientes

### Extensao: Softmax Regression
- Para classificacao com mais de 2 classes
- Generaliza sigmoide para N classes (softmax)

> Referencia: scikit-learn - Logistic Regression:
> https://scikit-learn.org/stable/modules/linear_model.html#logistic-regression

---

## 4.3 K-Nearest Neighbors (KNN)

Classifica baseado nos K vizinhos mais proximos. Sem treino - toda computacao ocorre na inferencia.

```
Para classificar um novo ponto:
1. Calcule a distancia para todos os pontos de treino
2. Selecione os K mais proximos
3. Vote: a classe mais frequente entre os K vizinhos vence
```

### Distancias comuns
- **Euclidiana**: sqrt(sum((xi - yi)^2)) - reta
- **Manhattan**: sum(|xi - yi|) - "quarteiroes"
- **Cosine similarity**: dot(x,y) / (||x|| * ||y||) - angulo entre vetores

### Escolha de K
- K=1: overfitting (fronteira de decisao muito complexa)
- K=N: underfitting (sempre prediz a classe majoritaria)
- Regra pratica: K = sqrt(N), testar com cross-validation

### Quando usar
- Datasets pequenos
- Problemas com fronteiras de decisao nao-lineares
- Baseline rapido

### Limitacoes
- Lento em inferencia (compara com TODOS os pontos)
- Curse of dimensionality (distancias perdem sentido em alta dimensao)
- Sensivel a escala das features (normalizar!)

---

## 4.4 Decision Trees

Arvores que fazem perguntas sim/nao sobre features para chegar a uma decisao.

```
                   [Renda > 50k?]
                   /            \
                Sim              Nao
          [Idade > 30?]    [Estudante?]
          /        \        /        \
        Sim        Nao    Sim        Nao
      [Aprova]  [Analisa] [Aprova] [Nega]
```

### Criterios de Split
- **Gini Impurity**: mede a "pureza" dos nos (usado por CART)
  - Gini = 1 - sum(pi^2) onde pi e a proporcao de cada classe
- **Information Gain / Entropia**: mede a reducao de incerteza (usado por ID3, C4.5)
  - Entropia = -sum(pi * log2(pi))

### Quando usar
- Interpretabilidade e crucial (explicar decisao para stakeholders)
- Features mistas (numericas e categoricas)
- Nao requer normalizacao

### Limitacoes
- Overfitting facil (arvore profunda demais)
- Instavel (pequena mudanca nos dados = arvore diferente)
- Bias para features com muitos valores distintos

---

## 4.5 Ensemble Methods

Combinar multiplos modelos fracos para criar um modelo forte.

### Random Forest
- Combina muitas decision trees (tipicamente 100-500)
- Cada arvore usa amostra aleatoria dos dados (bagging) e features (feature randomness)
- Predicao final: voto da maioria (classificacao) ou media (regressao)

```
Arvore 1: Classe A
Arvore 2: Classe B    -> Voto: Classe A (3 votos)
Arvore 3: Classe A
Arvore 4: Classe A
Arvore 5: Classe B
```

**Vantagens**: robusto, dificil de overfittar, feature importance gratis
**Desvantagens**: menos interpretavel que arvore unica, lento em datasets enormes

### Gradient Boosting (XGBoost, LightGBM, CatBoost)
- Treina arvores sequencialmente, cada uma corrigindo erros da anterior
- Mais poderoso que Random Forest na maioria dos casos
- **XGBoost**: https://xgboost.readthedocs.io/
- **LightGBM**: https://lightgbm.readthedocs.io/
- **CatBoost**: https://catboost.ai/

```
Modelo 1: prediz f1(x)          -> erro residual r1
Modelo 2: prediz r1             -> erro residual r2
Modelo 3: prediz r2             -> erro residual r3
Final: f1(x) + f2(x) + f3(x)   -> predicao combinada
```

**Vantagens**: SOTA em dados tabulares, rapido, lida com dados faltantes
**Desvantagens**: requer tuning cuidadoso, pode overfittar

> Referencia: Chen & Guestrin (2016) - XGBoost:
> https://arxiv.org/abs/1603.02754

### Bagging vs Boosting
| | Bagging (Random Forest) | Boosting (XGBoost) |
|---|---|---|
| **Treino** | Paralelo (independente) | Sequencial (depende do anterior) |
| **Foco** | Reduzir variancia | Reduzir bias |
| **Risco** | Menos risco de overfitting | Pode overfittar |
| **Quando** | Modelo base tem alta variancia | Modelo base tem alto bias |

---

## 4.6 Support Vector Machines (SVM)

Encontra o hiperplano que **maximiza a margem** entre classes.

```
         o  o                        o  o
        o  o  o     margem          o  o  o
       o  o  o  |<-------->|       o  o  o
      -----------|=========|------------ <- hiperplano
                 |         |   x  x
                 |<-------->|   x  x  x
                  margem        x  x
```

### Kernel Trick
- Dados nao-lineares: projeta para dimensao mais alta onde sao linearmente separaveis
- **Linear**: K(x,y) = x.y
- **RBF (Gaussiano)**: K(x,y) = exp(-gamma * ||x-y||^2)
- **Polinomial**: K(x,y) = (x.y + c)^d

### Quando usar
- Datasets de tamanho medio (milhares a dezenas de milhares)
- Alta dimensionalidade (funciona bem com muitas features)
- Classificacao binaria

### Limitacoes
- Lento em datasets grandes (O(n^2) a O(n^3))
- Sensivel a escala (normalizar!)
- Dificil de interpretar

> Referencia: scikit-learn - SVM:
> https://scikit-learn.org/stable/modules/svm.html

---

## 4.7 Clustering: K-Means

Agrupa N pontos em K clusters, minimizando a distancia intra-cluster.

```
Algoritmo:
1. Inicializar K centroides aleatoriamente
2. Atribuir cada ponto ao centroide mais proximo
3. Recalcular centroides (media dos pontos do cluster)
4. Repetir 2-3 ate convergir
```

### Escolher K: Metodo do Cotovelo
```
Inertia
  |  \
  |   \
  |    \___
  |        \___________
  |________________________
       2  3  4  5  6  7  K
           ^
           cotovelo (K ideal)
```

### Limitacoes
- Assume clusters esfericose de tamanho similar
- Sensivel a inicializacao (usar K-Means++)
- Precisa definir K antecipadamente

### Outros algoritmos de clustering
- **DBSCAN**: baseado em densidade, nao precisa de K, detecta outliers
- **Hierarchical**: cria dendrograma, nao precisa de K
- **Gaussian Mixture Models (GMM)**: clusters probabilisticos (soft assignment)

---

## 4.8 Reducao de Dimensionalidade: PCA

Principal Component Analysis: encontra as direcoes de maxima variancia nos dados.

```
Dados originais (3D)     ->    PCA (2D)
     *  *                      * *
   *  *  * *                  *  * *
  * *  *   *   ------>       *  *  *
   *  * *  *                  * *  *
     *  *                      * *
```

### Como funciona
1. Centraliza os dados (media = 0)
2. Calcula matriz de covariancia
3. Encontra autovetores (direcoes principais) e autovalores (importancia)
4. Projeta dados nos K primeiros componentes principais

### Quando usar
- Visualizacao de dados de alta dimensao (reduzir para 2D/3D)
- Remover ruido
- Pre-processamento antes de outro modelo
- Compressao de dados

### Alternativas
- **t-SNE**: melhor para visualizacao, preserva estrutura local
- **UMAP**: rapido, preserva estrutura global e local

> Referencia: scikit-learn - Decomposition:
> https://scikit-learn.org/stable/modules/decomposition.html

---

## 4.9 Quando Usar Qual Modelo

| Cenario | Modelo Recomendado |
|---------|--------------------|
| Dados tabulares, alta performance | XGBoost / LightGBM |
| Interpretabilidade e prioridade | Decision Tree / Regressao Logistica |
| Baseline rapido (classificacao) | Regressao Logistica / Random Forest |
| Baseline rapido (regressao) | Regressao Linear / Random Forest |
| Dados com clusters naturais | K-Means / DBSCAN |
| Poucas amostras, muitas features | SVM com kernel RBF |
| Visualizar dados alta dimensao | PCA + t-SNE/UMAP |
| Relacao nao-linear complexa | Random Forest / Gradient Boosting |

> Referencia: scikit-learn - Choosing the right estimator:
> https://scikit-learn.org/stable/tutorial/machine_learning_map/index.html

---

## Referencias Oficiais do Modulo

1. scikit-learn User Guide: https://scikit-learn.org/stable/user_guide.html
2. scikit-learn Algorithm Cheat Sheet: https://scikit-learn.org/stable/tutorial/machine_learning_map/index.html
3. XGBoost Documentation: https://xgboost.readthedocs.io/
4. LightGBM Documentation: https://lightgbm.readthedocs.io/
5. Google ML Crash Course: https://developers.google.com/machine-learning/crash-course
6. An Introduction to Statistical Learning (ISLR): https://www.statlearning.com/
7. Kaggle Competitions (pratica): https://www.kaggle.com/competitions

---

## Exercicios Teoricos

**ET-01**: Qual a diferenca fundamental entre regressao linear e regressao logistica? Por que regressao logistica e um modelo de classificacao?

**ET-02**: Explique o Kernel Trick em SVM. Como ele permite classificar dados nao-linearmente separaveis sem computar explicitamente a projecao?

**ET-03**: Por que Random Forest e mais robusto contra overfitting que uma unica Decision Tree? Explique os dois mecanismos que contribuem.

**ET-04**: Qual a diferenca conceitual entre Bagging e Boosting? Em que situacoes voce escolheria um sobre o outro?

**ET-05**: O K-Means converge sempre? Para o otimo global? Explique.

**ET-06**: Voce tem um dataset com 1000 amostras, 50 features numericas, e quer prever se um cliente vai comprar (sim/nao). Qual modelo voce testaria primeiro e por que?

---

## Exercicios Praticos

**EP-01 - Regressao Linear do Zero**:
```python
import numpy as np

# Implemente regressao linear SEM usar scikit-learn
# 1. Gere dados: y = 3x + 2 + ruido
# 2. Implemente gradient descent para encontrar w e b
# 3. Plote a reta aprendida sobre os dados
# 4. Compare com sklearn.linear_model.LinearRegression
```

**EP-02 - Classificacao Completa**:
```python
from sklearn.datasets import load_wine
from sklearn.model_selection import cross_val_score
from sklearn.linear_model import LogisticRegression
from sklearn.tree import DecisionTreeClassifier
from sklearn.ensemble import RandomForestClassifier
from sklearn.svm import SVC
from sklearn.neighbors import KNeighborsClassifier

# 1. Carregue o Wine dataset
# 2. Treine 5 modelos diferentes
# 3. Use 5-fold cross-validation para cada
# 4. Compare resultados em uma tabela
# 5. Qual modelo performou melhor? Por que?
```

**EP-03 - Gradient Boosting vs Random Forest**:
```python
# 1. Use o dataset California Housing (sklearn)
# 2. Treine RandomForest e XGBoost/LightGBM
# 3. Tune hiperparametros com RandomizedSearchCV
# 4. Compare: RMSE, tempo de treino, feature importance
# 5. Plote learning curves de ambos
```

**EP-04 - Clustering na Pratica**:
```python
from sklearn.datasets import make_blobs, make_moons
from sklearn.cluster import KMeans, DBSCAN

# 1. Gere dados com make_blobs (3 clusters claros)
# 2. Aplique K-Means com K=2,3,4,5 - plote cada resultado
# 3. Use metodo do cotovelo para encontrar K ideal
# 4. Gere dados com make_moons (clusters nao-esfericos)
# 5. Compare K-Means vs DBSCAN nos dados de moons
# 6. Qual algoritmo lida melhor com formatos nao-esfericos?
```

**EP-05 - PCA e Visualizacao**:
```python
from sklearn.datasets import load_digits
from sklearn.decomposition import PCA
from sklearn.manifold import TSNE

# 1. Carregue o Digits dataset (64 features)
# 2. Aplique PCA reduzindo para 2D - plote colorindo por digito
# 3. Aplique t-SNE reduzindo para 2D - plote colorindo por digito
# 4. Qual visualizacao separa melhor os digitos?
# 5. Quantos componentes PCA sao necessarios para explicar 95% da variancia?
```

**EP-06 - Kaggle Challenge**:
```
# 1. Acesse kaggle.com e entre no Titanic Competition
# 2. Baixe os dados e faca EDA completa
# 3. Aplique feature engineering (modulo anterior)
# 4. Teste pelo menos 3 modelos deste modulo
# 5. Submeta sua melhor predicao
# 6. Documente o que funcionou e o que nao funcionou
```

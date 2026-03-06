# Modulo 06 - Dados: Coleta, Limpeza e Feature Engineering

> "Dados sao o combustivel da AI. Lixo entra, lixo sai." (Garbage In, Garbage Out)

---

## 6.1 A Importancia dos Dados

Em ML classico, ~80% do tempo e gasto em dados (coleta, limpeza, transformacao) e ~20% em modelagem. Mesmo com deep learning, dados de qualidade sao o fator mais importante.

```
Dados ruins + Modelo sofisticado  = Resultados ruins
Dados bons  + Modelo simples      = Resultados bons
Dados bons  + Modelo sofisticado  = Resultados otimos
```

### Tipos de Dados
| Tipo | Descricao | Exemplo |
|------|-----------|---------|
| **Estruturado** | Tabelas com linhas e colunas | CSV, SQL, Excel |
| **Semi-estruturado** | Formato parcial | JSON, XML, logs |
| **Nao-estruturado** | Sem formato fixo | Imagens, texto, audio, video |

---

## 6.2 Fontes de Dados

### Datasets Academicos e Publicos
| Fonte | URL | Tipo |
|-------|-----|------|
| **Kaggle** | https://www.kaggle.com/datasets | Tudo |
| **UCI ML Repository** | https://archive.ics.uci.edu/ | Classicos de ML |
| **Hugging Face Datasets** | https://huggingface.co/datasets | NLP, vision, audio |
| **Google Dataset Search** | https://datasetsearch.research.google.com/ | Busca geral |
| **Papers With Code** | https://paperswithcode.com/datasets | Benchmarks |
| **AWS Open Data** | https://registry.opendata.aws/ | Grandes datasets |
| **Stanford SNAP** | https://snap.stanford.edu/data/ | Grafos e redes |

### Datasets Classicos para Aprendizado
| Dataset | Tarefa | Tamanho | Dificuldade |
|---------|--------|---------|-------------|
| Iris | Classificacao | 150 | Facil |
| Titanic | Classificacao | 891 | Facil |
| MNIST | Classificacao de digitos | 70k | Facil |
| CIFAR-10 | Classificacao de imagens | 60k | Media |
| Boston Housing | Regressao | 506 | Facil |
| Wine Quality | Classificacao/Regressao | 6.5k | Media |
| ImageNet | Classificacao de imagens | 14M | Dificil |

---

## 6.3 Exploratory Data Analysis (EDA)

Antes de modelar, entenda seus dados. EDA e o processo de investigar o dataset para descobrir padroes, anomalias e relacoes.

### Checklist de EDA
```
1. Shape: quantas linhas e colunas?
2. Tipos: quais features sao numericas, categoricas, datetime?
3. Valores nulos: quantos? Em quais colunas? Aleatorios ou sistematicos?
4. Distribuicoes: histogramas de cada feature numerica
5. Outliers: boxplots, z-scores > 3
6. Correlacoes: heatmap de correlacao
7. Desbalanceamento: distribuicao da variavel target
8. Duplicatas: existem linhas duplicadas?
9. Cardinalidade: quantos valores unicos em categoricas?
10. Relacoes: scatter plots de features vs target
```

### Ferramentas de EDA
```python
import pandas as pd
import matplotlib.pyplot as plt
import seaborn as sns

df = pd.read_csv("dados.csv")

# Visao geral
df.shape                    # (linhas, colunas)
df.info()                   # tipos e nulos
df.describe()               # estatisticas descritivas
df.head(10)                 # primeiras linhas

# Valores nulos
df.isnull().sum()           # contagem por coluna
sns.heatmap(df.isnull())    # visualizar padrao de nulos

# Distribuicoes
df.hist(figsize=(15, 10))   # histogramas de tudo
df['target'].value_counts() # balanceamento da target

# Correlacoes
sns.heatmap(df.corr(), annot=True, cmap='coolwarm')

# Outliers
sns.boxplot(data=df, x='feature')
```

> Referencia: Pandas Documentation:
> https://pandas.pydata.org/docs/

> Referencia: Seaborn Tutorial:
> https://seaborn.pydata.org/tutorial.html

---

## 6.4 Limpeza de Dados

### Tratamento de Valores Nulos

| Estrategia | Quando usar | Codigo |
|-----------|-------------|--------|
| **Remover linhas** | Poucos nulos (< 5%) | `df.dropna()` |
| **Remover coluna** | Muitos nulos (> 50%) | `df.drop('col', axis=1)` |
| **Preencher com media** | Numerica, distribuicao simetrica | `df['col'].fillna(df['col'].mean())` |
| **Preencher com mediana** | Numerica, com outliers | `df['col'].fillna(df['col'].median())` |
| **Preencher com moda** | Categorica | `df['col'].fillna(df['col'].mode()[0])` |
| **Forward/Backward fill** | Serie temporal | `df['col'].ffill()` |
| **Modelo preditivo** | Padrao nao-aleatorio | KNNImputer, IterativeImputer |

### Tratamento de Outliers

| Metodo | Descricao |
|--------|-----------|
| **Z-score** | Remover se abs(z) > 3 |
| **IQR** | Remover se < Q1 - 1.5*IQR ou > Q3 + 1.5*IQR |
| **Winsorize** | Limitar valores extremos ao percentil 1/99 |
| **Log transform** | Reduz impacto de outliers |
| **Manter** | Se outliers sao dados reais relevantes |

### Tratamento de Duplicatas
```python
df.duplicated().sum()          # contar duplicatas
df.drop_duplicates(inplace=True)  # remover
```

### Consistencia
- Padronizar formato de datas
- Unificar categorias (ex: "SP", "sp", "Sao Paulo" -> "SP")
- Corrigir tipos de dados (string "123" -> int 123)

---

## 6.5 Feature Engineering

Transformar dados brutos em features que melhor representam o problema para o modelo.

### Encoding de Variaveis Categoricas

**Label Encoding**: categoria -> numero inteiro
```python
# cor: vermelho=0, azul=1, verde=2
# Problema: implica ordem (verde > azul > vermelho)
# Usar apenas para categorias ordinais (baixo < medio < alto)
```

**One-Hot Encoding**: categoria -> vetor binario
```python
# cor_vermelho: [1, 0, 0]
# cor_azul:     [0, 1, 0]
# cor_verde:    [0, 0, 1]
# Sem ordem implicita, mas aumenta dimensionalidade
```

**Target Encoding**: categoria -> media do target naquela categoria
```python
# cidade_SP: 0.73 (media do target para SP)
# cidade_RJ: 0.58
# Cuidado: risco de data leakage, usar com K-fold
```

### Scaling (Normalizacao)

| Metodo | Formula | Quando usar |
|--------|---------|-------------|
| **Min-Max** | (x - min) / (max - min) | Valores entre 0 e 1, sem outliers |
| **Standard (Z-score)** | (x - media) / std | Distribuicao normal, com outliers moderados |
| **Robust** | (x - mediana) / IQR | Com outliers significativos |

> IMPORTANTE: sempre fit no train, transform no train e no test. Nunca fitar no dataset inteiro (data leakage).

### Criacao de Features

| Tecnica | Exemplo |
|---------|---------|
| **Interacao** | area * quartos, preco / area |
| **Polinomial** | x^2, x^3, x1*x2 |
| **Binning** | idade -> faixa_etaria (jovem, adulto, idoso) |
| **Agregacao** | media de compras nos ultimos 30 dias |
| **Datetime** | hora, dia da semana, mes, feriado |
| **Texto** | comprimento, contagem de palavras, sentimento |
| **Dominio** | BMI = peso/altura^2, velocidade = distancia/tempo |

### Feature Selection

Nem toda feature ajuda. Features irrelevantes adicionam ruido.

| Metodo | Tipo | Como funciona |
|--------|------|--------------|
| **Correlacao** | Filter | Remover features com alta correlacao entre si |
| **Variancia** | Filter | Remover features com variancia proxima de zero |
| **SelectKBest** | Filter | Selecionar K melhores por teste estatistico |
| **Feature Importance** | Embedded | Usar importancia do RandomForest/XGBoost |
| **Recursive Feature Elimination** | Wrapper | Remover features iterativamente |
| **L1 (Lasso)** | Embedded | Zera coeficientes de features irrelevantes |

> Referencia: scikit-learn - Feature Selection:
> https://scikit-learn.org/stable/modules/feature_selection.html

---

## 6.6 Data Leakage - O Erro Fatal

Data leakage ocorre quando informacao do test set "vaza" para o treino, dando resultados artificialmente bons.

### Formas Comuns de Leakage

| Tipo | Exemplo | Como evitar |
|------|---------|-------------|
| **Target leakage** | Feature que contem a resposta | Pensar: essa info existe na hora da predicao? |
| **Train-test contamination** | Normalizar ANTES do split | Sempre: fit no train, transform no test |
| **Temporal leakage** | Treinar com dados futuros | Split temporal (train=passado, test=futuro) |
| **Feature com ID** | ID do paciente correlacionado com target | Remover IDs e features administrativas |

```python
# ERRADO - leakage
scaler.fit_transform(X)  # fit no dataset inteiro
X_train, X_test = train_test_split(X, ...)

# CORRETO
X_train, X_test = train_test_split(X, ...)
scaler.fit(X_train)           # fit APENAS no train
X_train = scaler.transform(X_train)
X_test = scaler.transform(X_test)  # transform com parametros do train
```

### Pipeline do scikit-learn
```python
from sklearn.pipeline import Pipeline
from sklearn.preprocessing import StandardScaler
from sklearn.ensemble import RandomForestClassifier

# Pipeline garante que preprocessing roda corretamente no cross-validation
pipe = Pipeline([
    ('scaler', StandardScaler()),
    ('model', RandomForestClassifier())
])
# cross_val_score aplica scaler.fit APENAS no fold de treino
scores = cross_val_score(pipe, X, y, cv=5)
```

> Referencia: scikit-learn - Pipelines:
> https://scikit-learn.org/stable/modules/compose.html

---

## 6.7 Dados para Deep Learning

Deep learning tem necessidades especificas:

| Aspecto | ML Classico | Deep Learning |
|---------|------------|---------------|
| **Quantidade** | Centenas a milhares | Milhares a milhoes |
| **Feature engineering** | Manual e crucial | Modelo aprende features |
| **Formato** | Tabelas (CSV) | Tensores (imagens, texto tokenizado) |
| **Augmentation** | Menos comum | Essencial (flip, rotate, crop) |
| **Pre-processamento** | Scaling, encoding | Normalizacao, tokenizacao |

### Data Augmentation (Imagens)
```
Original -> [Flip horizontal, Rotacao, Crop, Brilho, Contraste, Blur]
1 imagem  -> 6+ variacoes (multiplica o dataset)
```

### Tokenizacao (Texto)
```
"O gato sentou" -> [O, gato, sent, ou] -> [45, 892, 1203, 67]
```

---

## Referencias Oficiais do Modulo

1. Pandas Documentation: https://pandas.pydata.org/docs/
2. scikit-learn - Preprocessing: https://scikit-learn.org/stable/modules/preprocessing.html
3. scikit-learn - Feature Selection: https://scikit-learn.org/stable/modules/feature_selection.html
4. scikit-learn - Pipelines: https://scikit-learn.org/stable/modules/compose.html
5. Kaggle - Feature Engineering Course: https://www.kaggle.com/learn/feature-engineering
6. Seaborn Tutorial: https://seaborn.pydata.org/tutorial.html
7. Hugging Face Datasets: https://huggingface.co/docs/datasets/

---

## Exercicios Teoricos

**ET-01**: Explique o conceito de data leakage. De 3 exemplos concretos de como pode ocorrer e como prevenir cada um.

**ET-02**: Quando voce usaria media vs mediana para preencher valores nulos? De um exemplo concreto para cada.

**ET-03**: Por que One-Hot Encoding e preferivel a Label Encoding para variaveis categoricas nominais (sem ordem)? O que pode dar errado com Label Encoding?

**ET-04**: Explique por que feature engineering manual e menos necessario em deep learning mas ainda importa em ML classico com dados tabulares.

**ET-05**: O que e a "Curse of Dimensionality"? Como feature selection ajuda a combate-la?

---

## Exercicios Praticos

**EP-01 - EDA Completo**:
```python
# 1. Baixe o dataset "House Prices" do Kaggle
#    https://www.kaggle.com/c/house-prices-advanced-regression-techniques
# 2. Faca EDA completo:
#    - Shape, tipos, nulos
#    - Distribuicao do target (SalePrice)
#    - Histogramas das 10 features numericas mais correlacionadas
#    - Heatmap de correlacao
#    - Boxplots para detectar outliers
#    - Scatter plots: features mais correlacionadas vs SalePrice
# 3. Documente pelo menos 5 insights encontrados
```

**EP-02 - Limpeza de Dados**:
```python
# 1. Use o dataset House Prices (continuacao)
# 2. Trate TODOS os valores nulos (justifique cada decisao)
# 3. Trate outliers em pelo menos 3 features
# 4. Remova duplicatas se existirem
# 5. Padronize categorias inconsistentes
# 6. Compare df.describe() antes e depois da limpeza
```

**EP-03 - Feature Engineering**:
```python
# 1. Use o dataset House Prices (continuacao)
# 2. Crie pelo menos 5 novas features:
#    - TotalSF = TotalBsmtSF + 1stFlrSF + 2ndFlrSF
#    - Age = YrSold - YearBuilt
#    - IsRemodeled = YearRemodAdd != YearBuilt
#    - TotalBath = FullBath + 0.5*HalfBath + BsmtFullBath + 0.5*BsmtHalfBath
#    - QualityScore = OverallQual * OverallCond
# 3. Aplique One-Hot Encoding nas categoricas
# 4. Aplique StandardScaler nas numericas
# 5. Treine um modelo COM e SEM as novas features
# 6. Qual o ganho de performance?
```

**EP-04 - Pipeline Anti-Leakage**:
```python
from sklearn.pipeline import Pipeline
from sklearn.compose import ColumnTransformer
from sklearn.preprocessing import StandardScaler, OneHotEncoder
from sklearn.impute import SimpleImputer

# 1. Crie um Pipeline completo que:
#    - Imputa nulos (media para numericas, moda para categoricas)
#    - Escala numericas (StandardScaler)
#    - Encoda categoricas (OneHotEncoder)
#    - Treina um modelo (RandomForest)
# 2. Use cross_val_score com o pipeline
# 3. Compare resultado COM pipeline vs SEM pipeline (preprocessar antes)
# 4. Ha diferenca? Por que?
```

**EP-05 - Feature Selection**:
```python
from sklearn.feature_selection import SelectKBest, f_classif, RFE
from sklearn.ensemble import RandomForestClassifier

# 1. Use um dataset com muitas features (ex: digits com 64 features)
# 2. Aplique 3 metodos de feature selection:
#    - SelectKBest (K=10, 20, 30)
#    - Feature Importance do RandomForest (top 10, 20, 30)
#    - RFE (Recursive Feature Elimination)
# 3. Treine modelo com todas features vs features selecionadas
# 4. Plot: acuracia vs numero de features
# 5. Qual o minimo de features para manter 95% da performance?
```

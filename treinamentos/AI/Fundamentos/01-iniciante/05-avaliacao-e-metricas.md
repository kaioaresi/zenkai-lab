# Modulo 05 - Avaliacao e Metricas

> "Se voce nao consegue medir, nao consegue melhorar." - Lord Kelvin

---

## 5.1 Por que Metricas Importam

Acuracia sozinha mente. Se 99% dos emails sao legitimos, um modelo que sempre diz "nao-spam" tem 99% de acuracia mas e completamente inutil.

Escolher a metrica certa depende do **custo dos erros**:
- Diagnostico de cancer: falso negativo (nao detectar) e muito pior que falso positivo
- Filtro de spam: falso positivo (bloquear email legitimo) pode ser pior que falso negativo
- Carro autonomo: ambos os tipos de erro sao criticos

---

## 5.2 Matriz de Confusao

Base de todas as metricas de classificacao.

```
                    Previsto
                 Positivo  Negativo
Real  Positivo  [  TP    |   FN   ]
      Negativo  [  FP    |   TN   ]
```

| Sigla | Nome | Significado |
|-------|------|------------|
| **TP** | True Positive | Previu positivo, era positivo (acertou) |
| **TN** | True Negative | Previu negativo, era negativo (acertou) |
| **FP** | False Positive | Previu positivo, era negativo (erro Tipo I) |
| **FN** | False Negative | Previu negativo, era positivo (erro Tipo II) |

---

## 5.3 Metricas de Classificacao

### Accuracy (Acuracia)
```
Accuracy = (TP + TN) / (TP + TN + FP + FN)
```
- Proporcao de predicoes corretas
- **Problema**: enganosa em datasets desbalanceados
- **Quando usar**: classes equilibradas, todos os erros tem mesmo custo

### Precision (Precisao)
```
Precision = TP / (TP + FP)
```
- "Dos que eu disse ser positivo, quantos realmente eram?"
- Alta precision = poucos falsos positivos
- **Quando priorizar**: custo de falso positivo e alto (ex: bloquear email legitimo, recomendar cirurgia)

### Recall (Sensibilidade / TPR)
```
Recall = TP / (TP + FN)
```
- "Dos que realmente eram positivos, quantos eu identifiquei?"
- Alto recall = poucos falsos negativos
- **Quando priorizar**: custo de falso negativo e alto (ex: nao detectar cancer, nao detectar fraude)

### F1 Score
```
F1 = 2 * (Precision * Recall) / (Precision + Recall)
```
- Media harmonica de precision e recall
- Equilibra os dois quando ambos importam
- F1 = 1 (perfeito), F1 = 0 (pessimo)

### F-beta Score
```
F_beta = (1 + beta^2) * (Precision * Recall) / (beta^2 * Precision + Recall)
```
- beta > 1: prioriza recall (ex: beta=2 para diagnostico medico)
- beta < 1: prioriza precision (ex: beta=0.5 para filtro de spam)

### Specificity (Especificidade / TNR)
```
Specificity = TN / (TN + FP)
```
- "Dos que realmente eram negativos, quantos eu identifiquei como negativo?"
- Complemento: FPR = 1 - Specificity

---

## 5.4 Curva ROC e AUC

### ROC (Receiver Operating Characteristic)
- Plota **TPR (recall)** vs **FPR (1 - specificity)** para diferentes limiares
- Cada ponto da curva = um limiar de decisao diferente

```
TPR |    .--------*
    |   /         |
    |  /          |  Modelo bom (area grande)
    | /           |
    |/            |
    +-------------+-- FPR
    0             1

TPR |        /
    |       /
    |      /     Modelo aleatorio (diagonal)
    |     /
    |    /
    +-------------+-- FPR
```

### AUC (Area Under Curve)
- Area sob a curva ROC
- AUC = 1.0: modelo perfeito
- AUC = 0.5: modelo aleatorio (inutil)
- AUC < 0.5: pior que aleatorio (inverter predicoes)
- **Quando usar**: comparar modelos independente do limiar, datasets desbalanceados

> Referencia: scikit-learn - ROC Curve:
> https://scikit-learn.org/stable/modules/model_evaluation.html#roc-metrics

---

## 5.5 Precision-Recall Curve e AP

Em datasets muito desbalanceados (ex: 1% positivos), a curva PR e mais informativa que ROC.

```
Precision |*
          | \
          |  \___
          |      \___
          |          \___
          +------------------
          0    Recall     1
```

### Average Precision (AP)
- Area sob a curva Precision-Recall
- Mais sensivel ao desbalanceamento que AUC-ROC
- **Quando usar**: deteccao de fraude, diagnostico raro, qualquer cenario com poucas amostras positivas

---

## 5.6 Metricas de Regressao

### MSE (Mean Squared Error)
```
MSE = (1/n) * sum((y_real - y_previsto)^2)
```
- Penaliza erros grandes mais que pequenos (quadratico)
- Mesma unidade ao quadrado (ex: dolares^2)

### RMSE (Root Mean Squared Error)
```
RMSE = sqrt(MSE)
```
- Mesma unidade que y (ex: dolares)
- Mais interpretavel que MSE

### MAE (Mean Absolute Error)
```
MAE = (1/n) * sum(|y_real - y_previsto|)
```
- Penaliza todos os erros igualmente
- Mais robusto a outliers que MSE/RMSE

### R-squared (R^2)
```
R^2 = 1 - (sum((y_real - y_previsto)^2) / sum((y_real - media_y)^2))
```
- Proporcao da variancia explicada pelo modelo
- R^2 = 1: modelo perfeito
- R^2 = 0: modelo tao bom quanto prever a media
- R^2 < 0: modelo pior que a media

### MAPE (Mean Absolute Percentage Error)
```
MAPE = (1/n) * sum(|y_real - y_previsto| / |y_real|) * 100%
```
- Erro percentual medio
- Facil de interpretar ("erro medio de 5%")
- Problema: indefinido quando y_real = 0

| Metrica | Sensivel a outliers? | Unidade | Quando usar |
|---------|---------------------|---------|-------------|
| MSE | Muito | y^2 | Otimizacao (loss function) |
| RMSE | Muito | y | Reportar erro na mesma escala |
| MAE | Pouco | y | Outliers presentes |
| R^2 | Medio | Adimensional | Comparar modelos |
| MAPE | Pouco | % | Comunicar para nao-tecnicos |

---

## 5.7 Metricas para Datasets Desbalanceados

Quando uma classe domina (ex: 99% negativo, 1% positivo), metricas padrao enganam.

### Estrategias

**Metricas adequadas**:
- Precision, Recall, F1 (por classe)
- AUC-PR (Average Precision)
- Matthews Correlation Coefficient (MCC)
- Balanced Accuracy

**MCC (Matthews Correlation Coefficient)**:
```
MCC = (TP*TN - FP*FN) / sqrt((TP+FP)(TP+FN)(TN+FP)(TN+FN))
```
- Varia de -1 a +1
- MCC = +1: predicao perfeita
- MCC = 0: predicao aleatoria
- MCC = -1: predicao totalmente invertida
- **Considerada a metrica mais balanceada para classificacao binaria**

**Balanced Accuracy**:
```
Balanced Accuracy = (Recall_classe0 + Recall_classe1) / 2
```

### Tecnicas de Balanceamento (preview)
- **Oversampling**: duplicar/gerar amostras da classe minoritaria (SMOTE)
- **Undersampling**: remover amostras da classe majoritaria
- **Class weights**: dar peso maior a classe minoritaria na loss

> Referencia: Imbalanced-learn (SMOTE e outros):
> https://imbalanced-learn.org/

---

## 5.8 Metricas de Ranking e Recomendacao

| Metrica | O que mede |
|---------|-----------|
| **Precision@K** | Dos K itens recomendados, quantos sao relevantes |
| **Recall@K** | Dos itens relevantes, quantos estao nos K recomendados |
| **NDCG** | Qualidade do ranking (posicao importa) |
| **MAP** | Media de Average Precision sobre queries |
| **MRR** | Reciproco da posicao do primeiro resultado relevante |

---

## 5.9 Metricas para NLP/LLMs (Preview)

| Metrica | O que mede | Usado em |
|---------|-----------|----------|
| **Perplexity** | Quao "surpreso" o modelo fica com o texto | Language models |
| **BLEU** | Sobreposicao de n-grams com referencia | Traducao |
| **ROUGE** | Sobreposicao de sequencias com referencia | Sumarizacao |
| **BERTScore** | Similaridade semantica via embeddings | Geracao de texto |
| **Human eval** | Avaliacao humana (qualidade, utilidade) | LLMs em geral |

> Referencia detalhada no Modulo 11 (NLP)

---

## Referencias Oficiais do Modulo

1. scikit-learn - Model Evaluation: https://scikit-learn.org/stable/modules/model_evaluation.html
2. Google ML Crash Course - Classification: https://developers.google.com/machine-learning/crash-course/classification
3. Papers With Code - Metrics: https://paperswithcode.com/metrics
4. Chicco & Jurman (2020) - MCC vs F1: https://bmcgenomics.biomedcentral.com/articles/10.1186/s12864-019-6413-7
5. Imbalanced-learn: https://imbalanced-learn.org/

---

## Exercicios Teoricos

**ET-01**: Um modelo de deteccao de fraude tem: TP=80, FP=20, FN=120, TN=9780. Calcule: Accuracy, Precision, Recall, F1. A accuracy e boa? O modelo e util? Explique.

**ET-02**: Voce esta construindo dois sistemas:
- a) Filtro de spam para email corporativo
- b) Detector de melanoma em imagens de pele
Para cada um, qual metrica voce priorizaria (precision ou recall)? Justifique.

**ET-03**: Explique por que AUC-ROC pode ser enganoso em datasets com 0.1% de positivos, e por que AUC-PR e mais apropriado.

**ET-04**: Qual a diferenca pratica entre MAE e RMSE? Em que situacoes voce escolheria MAE sobre RMSE?

**ET-05**: Explique o MCC com suas palavras. Por que ele e considerado superior ao F1 para datasets desbalanceados?

**ET-06**: Um modelo de regressao tem R^2 = 0.85. O que isso significa em termos praticos? Esse modelo e necessariamente "bom"?

---

## Exercicios Praticos

**EP-01 - Matriz de Confusao e Metricas**:
```python
from sklearn.datasets import load_breast_cancer
from sklearn.model_selection import train_test_split
from sklearn.linear_model import LogisticRegression
from sklearn.metrics import (confusion_matrix, classification_report,
                             roc_auc_score, average_precision_score,
                             matthews_corrcoef)

# 1. Carregue o Breast Cancer dataset
# 2. Treine LogisticRegression
# 3. Gere a matriz de confusao (plote com ConfusionMatrixDisplay)
# 4. Imprima classification_report (precision, recall, F1 por classe)
# 5. Calcule AUC-ROC, Average Precision, MCC
# 6. Interprete: qual tipo de erro e mais grave neste contexto?
```

**EP-02 - Curvas ROC e PR**:
```python
from sklearn.metrics import RocCurveDisplay, PrecisionRecallDisplay

# 1. Treine 3 modelos diferentes no Breast Cancer dataset
# 2. Plote as 3 curvas ROC no mesmo grafico
# 3. Plote as 3 curvas Precision-Recall no mesmo grafico
# 4. Qual modelo tem melhor AUC-ROC? E melhor AP?
# 5. Ajuste o limiar de decisao de 0.5 para 0.3 e 0.7
#    Como precision e recall mudam?
```

**EP-03 - Dataset Desbalanceado**:
```python
from sklearn.datasets import make_classification
from imblearn.over_sampling import SMOTE

# 1. Gere dataset com 5% de positivos (weights=[0.95, 0.05])
# 2. Treine modelo SEM balanceamento - calcule todas as metricas
# 3. Treine modelo COM class_weight='balanced'
# 4. Treine modelo COM SMOTE
# 5. Compare os 3: accuracy pode enganar? MCC e F1 contam verdade?
```

**EP-04 - Metricas de Regressao**:
```python
from sklearn.datasets import fetch_california_housing
from sklearn.ensemble import RandomForestRegressor, GradientBoostingRegressor
from sklearn.metrics import mean_squared_error, mean_absolute_error, r2_score

# 1. Carregue California Housing
# 2. Treine RandomForest e GradientBoosting
# 3. Calcule MSE, RMSE, MAE, R^2, MAPE para cada
# 4. Adicione outliers artificiais ao test set (5 casas com preco 10x)
# 5. Recalcule metricas - qual metrica mudou mais? Por que?
```

**EP-05 - Impacto do Limiar de Decisao**:
```python
# 1. Treine um classificador que retorna probabilidades
# 2. Varie o limiar de 0.0 a 1.0 (em passos de 0.05)
# 3. Para cada limiar, calcule precision, recall, F1
# 4. Plote as 3 metricas em funcao do limiar
# 5. Encontre o limiar que maximiza F1
# 6. Encontre o limiar que garante recall >= 0.95
#    Qual o custo em precision?
```

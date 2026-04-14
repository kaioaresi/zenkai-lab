# Modulo 12 - Frameworks e Ferramentas

> "As ferramentas certas multiplicam sua produtividade em AI."

---

## 12.1 Ecossistema de AI/ML

```
┌────────────────────────────────────────────────────┐
│                    Aplicacao                        │
│  Hugging Face | LangChain | Gradio | Streamlit     │
├────────────────────────────────────────────────────┤
│               Frameworks de DL                      │
│         PyTorch | TensorFlow | JAX                   │
├────────────────────────────────────────────────────┤
│               ML Classico                           │
│    scikit-learn | XGBoost | LightGBM                │
├────────────────────────────────────────────────────┤
│              Dados e Computacao                      │
│     NumPy | Pandas | Matplotlib | CUDA              │
├────────────────────────────────────────────────────┤
│                  Hardware                           │
│          GPU (NVIDIA) | TPU (Google) | CPU           │
└────────────────────────────────────────────────────┘
```

---

## 12.2 NumPy - Base de Tudo

Biblioteca de computacao numerica. Tudo em ML/DL depende de NumPy (direta ou indiretamente).

```python
import numpy as np

# Arrays
a = np.array([1, 2, 3])
b = np.zeros((3, 4))           # Matriz 3x4 de zeros
c = np.random.randn(3, 4)     # Matriz 3x4 gaussiana

# Operacoes vetorizadas (rapidas - C por baixo)
d = a * 2                      # [2, 4, 6]
e = np.dot(a, a)               # 14 (dot product)
f = c @ c.T                    # Multiplicacao de matrizes

# Broadcasting
g = c + a.reshape(1, 3, 1)    # NumPy expande dimensoes automaticamente

# Indexacao avancada
h = c[c > 0]                   # Apenas valores positivos
```

> Documentacao: https://numpy.org/doc/stable/

---

## 12.3 Pandas - Manipulacao de Dados

O canivete suico para dados tabulares.

```python
import pandas as pd

df = pd.read_csv("data.csv")

# Exploracao
df.head()
df.info()
df.describe()
df['col'].value_counts()

# Limpeza
df.dropna()
df.fillna(df.mean())
df.drop_duplicates()

# Transformacao
df['new'] = df['a'] * df['b']
df['category'] = pd.cut(df['age'], bins=[0, 18, 65, 100], labels=['young', 'adult', 'senior'])

# Agregacao
df.groupby('category').agg({'price': ['mean', 'std'], 'quantity': 'sum'})

# Merge
merged = pd.merge(df1, df2, on='id', how='left')
```

> Documentacao: https://pandas.pydata.org/docs/

---

## 12.4 Matplotlib e Seaborn - Visualizacao

```python
import matplotlib.pyplot as plt
import seaborn as sns

# Matplotlib - controle total
fig, axes = plt.subplots(1, 2, figsize=(12, 5))
axes[0].plot(x, y, label='Train')
axes[0].set_title('Loss over epochs')
axes[0].legend()

# Seaborn - visualizacao estatistica elegante
sns.heatmap(df.corr(), annot=True, cmap='coolwarm')
sns.boxplot(x='category', y='price', data=df)
sns.pairplot(df, hue='target')
```

> Matplotlib: https://matplotlib.org/
> Seaborn: https://seaborn.pydata.org/

---

## 12.5 scikit-learn - ML Classico

A biblioteca mais importante para ML classico. API consistente e bem documentada.

```python
from sklearn.model_selection import train_test_split, cross_val_score
from sklearn.preprocessing import StandardScaler
from sklearn.pipeline import Pipeline
from sklearn.ensemble import RandomForestClassifier
from sklearn.metrics import classification_report

# Pipeline completo
X_train, X_test, y_train, y_test = train_test_split(X, y, test_size=0.2)

pipe = Pipeline([
    ('scaler', StandardScaler()),
    ('model', RandomForestClassifier(n_estimators=100))
])

# Treinar e avaliar
pipe.fit(X_train, y_train)
y_pred = pipe.predict(X_test)
print(classification_report(y_test, y_pred))

# Cross-validation
scores = cross_val_score(pipe, X, y, cv=5, scoring='f1_macro')
print(f"F1: {scores.mean():.3f} +/- {scores.std():.3f}")
```

### API Consistente
Todos os modelos seguem o mesmo padrao:
```python
model.fit(X_train, y_train)      # Treinar
model.predict(X_test)             # Prever
model.predict_proba(X_test)       # Probabilidades
model.score(X_test, y_test)       # Avaliar
```

> Documentacao: https://scikit-learn.org/stable/

---

## 12.6 PyTorch - Deep Learning

Framework dominante em pesquisa e cada vez mais em producao.

### Por que PyTorch domina
- **Define-by-run**: grafo computacional dinamico (debugar = Python normal)
- **Pythonic**: parece Python nativo
- **Ecossistema**: torchvision, torchaudio, torchtext, Hugging Face
- **Comunidade**: maioria dos papers implementam em PyTorch

### Conceitos Fundamentais

**Tensors** (equivalente a np.array, mas com GPU):
```python
import torch

x = torch.tensor([1.0, 2.0, 3.0])
x = torch.randn(3, 4)            # Tensor aleatorio
x = x.to('cuda')                  # Mover para GPU
```

**Autograd** (diferenciacao automatica):
```python
x = torch.tensor(3.0, requires_grad=True)
y = x**2 + 2*x + 1
y.backward()                      # Calcula dy/dx automaticamente
print(x.grad)                     # tensor(8.0) = 2*3 + 2
```

**nn.Module** (blocos de construcao):
```python
import torch.nn as nn

class MeuModelo(nn.Module):
    def __init__(self):
        super().__init__()
        self.layers = nn.Sequential(
            nn.Linear(784, 256),
            nn.ReLU(),
            nn.Dropout(0.2),
            nn.Linear(256, 128),
            nn.ReLU(),
            nn.Linear(128, 10)
        )

    def forward(self, x):
        return self.layers(x)
```

**Training Loop**:
```python
model = MeuModelo().to('cuda')
optimizer = torch.optim.Adam(model.parameters(), lr=1e-3)
criterion = nn.CrossEntropyLoss()

for epoch in range(num_epochs):
    for batch_x, batch_y in dataloader:
        batch_x, batch_y = batch_x.to('cuda'), batch_y.to('cuda')

        # Forward
        output = model(batch_x)
        loss = criterion(output, batch_y)

        # Backward
        optimizer.zero_grad()
        loss.backward()
        optimizer.step()
```

**DataLoader**:
```python
from torch.utils.data import DataLoader, Dataset

class MeuDataset(Dataset):
    def __init__(self, X, y):
        self.X = torch.tensor(X, dtype=torch.float32)
        self.y = torch.tensor(y, dtype=torch.long)

    def __len__(self):
        return len(self.X)

    def __getitem__(self, idx):
        return self.X[idx], self.y[idx]

dataset = MeuDataset(X_train, y_train)
loader = DataLoader(dataset, batch_size=32, shuffle=True)
```

> Documentacao: https://pytorch.org/docs/stable/
> Tutorials: https://pytorch.org/tutorials/

---

## 12.7 TensorFlow / Keras

Alternativa ao PyTorch, mais focada em producao e deployment.

```python
import tensorflow as tf
from tensorflow import keras

model = keras.Sequential([
    keras.layers.Dense(256, activation='relu', input_shape=(784,)),
    keras.layers.Dropout(0.2),
    keras.layers.Dense(128, activation='relu'),
    keras.layers.Dense(10, activation='softmax')
])

model.compile(
    optimizer='adam',
    loss='sparse_categorical_crossentropy',
    metrics=['accuracy']
)

model.fit(X_train, y_train, epochs=20, validation_split=0.2)
model.evaluate(X_test, y_test)
```

### PyTorch vs TensorFlow
| Aspecto | PyTorch | TensorFlow |
|---------|---------|------------|
| **Grafo** | Dinamico (define-by-run) | Dinamico (eager mode, padrao desde TF2) |
| **Debugging** | Python puro (pdb, print) | Mais complexo |
| **Pesquisa** | Dominante (~80% dos papers) | Minoritario em pesquisa |
| **Producao** | Crescendo (TorchServe, ONNX) | Forte (TF Serving, TF Lite) |
| **Mobile** | PyTorch Mobile | TensorFlow Lite |
| **Ecossistema** | Hugging Face, Lightning | Keras, TFX, TPU nativo |

> Documentacao: https://www.tensorflow.org/api_docs
> Keras: https://keras.io/

---

## 12.8 Hugging Face - Ecossistema de Modelos

A "GitHub dos modelos de AI". Central para o ecossistema moderno.

### Componentes
| Componente | O que faz |
|-----------|-----------|
| **Hub** | Repositorio com centenas de milhares de modelos pre-treinados |
| **Transformers** | Biblioteca para usar modelos pre-treinados |
| **Datasets** | Biblioteca de datasets padronizados |
| **Tokenizers** | Tokenizadores rapidos em Rust |
| **Accelerate** | Treino distribuido simplificado |
| **PEFT** | Fine-tuning eficiente (LoRA, QLoRA) |
| **Gradio/Spaces** | Deploy de demos interativas |

### Uso Basico
```python
from transformers import pipeline, AutoModel, AutoTokenizer

# Pipeline (alto nivel)
classifier = pipeline("sentiment-analysis")
result = classifier("I love AI!")

# Carregar modelo especifico
tokenizer = AutoTokenizer.from_pretrained("bert-base-uncased")
model = AutoModel.from_pretrained("bert-base-uncased")

# Fine-tuning com Trainer
from transformers import Trainer, TrainingArguments

training_args = TrainingArguments(
    output_dir="./results",
    num_train_epochs=3,
    per_device_train_batch_size=16,
    learning_rate=2e-5,
)
trainer = Trainer(model=model, args=training_args, train_dataset=train_ds)
trainer.train()
```

> Hub: https://huggingface.co/models
> Documentacao: https://huggingface.co/docs/transformers/
> Course: https://huggingface.co/learn/nlp-course

---

## 12.9 Ferramentas Complementares

| Ferramenta | Proposito | URL |
|-----------|-----------|-----|
| **Weights & Biases** | Tracking de experimentos | https://wandb.ai/ |
| **MLflow** | Ciclo de vida de ML | https://mlflow.org/ |
| **Optuna** | Hyperparameter tuning | https://optuna.org/ |
| **DVC** | Versionamento de dados | https://dvc.org/ |
| **ONNX** | Formato universal de modelos | https://onnx.ai/ |
| **Gradio** | Interfaces web para modelos | https://gradio.app/ |
| **Streamlit** | Apps de dados | https://streamlit.io/ |
| **LangChain** | Aplicacoes com LLMs | https://python.langchain.com/ |
| **Jupyter** | Notebooks interativos | https://jupyter.org/ |
| **Google Colab** | GPU gratuita na nuvem | https://colab.research.google.com/ |

---

## 12.10 GPU e Computacao

### Por que GPUs?
- Redes neurais = muitas multiplicacoes de matrizes em paralelo
- GPU tem milhares de cores pequenos (vs dezenas no CPU)
- Uma A100 faz ~312 TFLOPS (FP16 com sparsidade em tensor cores; ~156 TFLOPS sem sparsidade) vs ~1 TFLOPS no CPU

### Opcoes de GPU
| Opcao | Custo | GPU | Para |
|-------|-------|-----|------|
| **Google Colab** | Gratis/Pro ($10/mes) | T4/A100 | Aprendizado, prototipacao |
| **Kaggle** | Gratis (30h/semana) | T4/P100 | Competicoes |
| **Lambda Labs** | ~$1.10/h | A100 | Treino serio |
| **AWS/GCP/Azure** | Variavel | Variado | Producao |
| **Local** | $1000-$2000+ | RTX 4090 | Treino frequente |

### Verificar GPU no PyTorch
```python
import torch
print(torch.cuda.is_available())          # True se GPU disponivel
print(torch.cuda.get_device_name(0))      # Nome da GPU
print(torch.cuda.memory_allocated(0))     # Memoria usada
```

---

## Referencias Oficiais do Modulo

1. NumPy: https://numpy.org/doc/stable/
2. Pandas: https://pandas.pydata.org/docs/
3. scikit-learn: https://scikit-learn.org/stable/
4. PyTorch: https://pytorch.org/docs/stable/
5. TensorFlow: https://www.tensorflow.org/
6. Hugging Face: https://huggingface.co/docs/
7. Google Colab: https://colab.research.google.com/
8. Weights & Biases: https://docs.wandb.ai/

---

## Exercicios Teoricos

**ET-01**: Compare PyTorch e TensorFlow. Em que cenarios voce escolheria cada um?

**ET-02**: O que e autograd no PyTorch? Como ele calcula gradientes automaticamente?

**ET-03**: Explique o papel de cada componente do ecossistema Hugging Face (Hub, Transformers, Datasets, Tokenizers).

**ET-04**: Por que GPUs sao essenciais para deep learning? Qual operacao especifica se beneficia mais de paralelismo?

**ET-05**: O que e um Pipeline no scikit-learn e por que ele previne data leakage?

---

## Exercicios Praticos

**EP-01 - NumPy Challenge**:
```python
# 1. Crie uma funcao que calcula softmax usando apenas NumPy
# 2. Implemente multiplicacao de matrizes sem np.dot (loops) e com np.dot
# 3. Meça o tempo de ambas para matrizes 1000x1000
# 4. Qual a diferenca de velocidade?
```

**EP-02 - Pandas EDA Completo**:
```python
# 1. Baixe um dataset do Kaggle (ex: Spotify Top Songs)
# 2. Faca EDA completo com Pandas + Seaborn
# 3. Responda 5 perguntas sobre o dataset usando groupby/agg
# 4. Crie 3 visualizacoes informativas
# 5. Exporte resultado limpo para novo CSV
```

**EP-03 - scikit-learn Pipeline Completo**:
```python
# 1. Crie um pipeline completo para o Titanic dataset:
#    - ColumnTransformer para numericas e categoricas
#    - SimpleImputer + StandardScaler (numericas)
#    - SimpleImputer + OneHotEncoder (categoricas)
#    - RandomForestClassifier
# 2. Use GridSearchCV para tunar hiperparametros
# 3. Avalie com cross-validation
# 4. Salve o melhor modelo com joblib
```

**EP-04 - PyTorch do Zero ao Deploy**:
```python
# 1. Implemente CNN para CIFAR-10 em PyTorch
# 2. Crie Dataset e DataLoader customizados
# 3. Treine com logging de metricas (print a cada epoch)
# 4. Salve o melhor modelo (checkpoint)
# 5. Carregue o modelo e faca inferencia em imagens novas
# 6. Bonus: use torch.compile() e meça speedup
```

**EP-05 - Hugging Face End-to-End**:
```python
# 1. Escolha uma tarefa (sentimento, NER, ou QA)
# 2. Carregue dataset do Hugging Face Datasets
# 3. Carregue modelo pre-treinado do Hub
# 4. Fine-tune com Trainer (3 epochs)
# 5. Avalie no test set
# 6. Publique seu modelo no Hugging Face Hub
# 7. Crie demo com Gradio
```

**EP-06 - Comparacao de Frameworks**:
```python
# 1. Implemente o MESMO modelo (MLP para MNIST) em:
#    a) NumPy puro (forward + backward manual)
#    b) PyTorch
#    c) TensorFlow/Keras
# 2. Compare: linhas de codigo, tempo de treino, acuracia
# 3. Qual framework voce preferiu? Por que?
```

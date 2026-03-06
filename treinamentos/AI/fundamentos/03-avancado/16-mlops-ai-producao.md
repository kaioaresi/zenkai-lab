# Modulo 16 - AI em Producao (MLOps)

> "Um modelo que nao esta em producao nao gera valor."

---

## 16.1 O Gap entre Pesquisa e Producao

```
Pesquisa/Notebook:    Modelo funciona no Jupyter -> "esta pronto!"
Producao real:        Modelo funciona 24/7 com monitoramento -> realmente pronto

O "ultimo quilometro" e onde a maioria falha.
```

### Desafios de Producao
| Desafio | Descricao |
|---------|-----------|
| **Reproducibilidade** | Garantir que o modelo pode ser re-treinado com mesmos resultados |
| **Escalabilidade** | Servir milhoes de requests por dia |
| **Monitoramento** | Detectar degradacao de performance |
| **Versionamento** | Rastrear modelos, dados e codigo |
| **Latencia** | Responder em milissegundos |
| **Custo** | GPU e cara - otimizar uso |

---

## 16.2 MLOps - O que e

MLOps = Machine Learning + DevOps. Praticas para deploy, monitoramento e manutencao de modelos em producao.

```
┌─────────────┐    ┌──────────┐    ┌──────────┐
│   Dados     │ -> │  Treino  │ -> │  Deploy  │
│ (Pipeline)  │    │ (Model)  │    │ (Serving)│
└──────┬──────┘    └────┬─────┘    └────┬─────┘
       │                │               │
       └────────────────┴───────────────┘
              Monitoramento & Feedback
              (retornar ao inicio se necessario)
```

> Referencia: Google - MLOps: Continuous delivery for ML:
> https://cloud.google.com/architecture/mlops-continuous-delivery-and-automation-pipelines-in-machine-learning

---

## 16.3 Versionamento

### Codigo: Git (padrao)
### Dados: DVC (Data Version Control)
```bash
dvc init
dvc add data/training.csv
git add data/training.csv.dvc
git commit -m "add training data v1"
dvc push  # envia dados para storage remoto (S3, GCS)
```
> DVC: https://dvc.org/

### Modelos: MLflow ou Weights & Biases
```python
import mlflow

mlflow.start_run()
mlflow.log_param("learning_rate", 0.001)
mlflow.log_param("epochs", 20)
mlflow.log_metric("accuracy", 0.95)
mlflow.sklearn.log_model(model, "model")
mlflow.end_run()
```
> MLflow: https://mlflow.org/

### Experimentos: W&B
```python
import wandb

wandb.init(project="meu-projeto")
wandb.config.lr = 0.001
for epoch in range(100):
    wandb.log({"loss": loss, "accuracy": acc})
wandb.finish()
```
> Weights & Biases: https://wandb.ai/

---

## 16.4 Model Serving

### Opcoes de Deploy

| Metodo | Latencia | Escala | Complexidade |
|--------|----------|--------|-------------|
| **REST API (Flask/FastAPI)** | Media | Manual | Baixa |
| **Serverless (Lambda)** | Variavel | Auto | Media |
| **Container (Docker + K8s)** | Baixa | Auto | Alta |
| **Managed (SageMaker, Vertex)** | Baixa | Auto | Media |
| **Edge (TFLite, ONNX)** | Muito baixa | Local | Media |

### FastAPI Exemplo
```python
from fastapi import FastAPI
import torch

app = FastAPI()
model = torch.load("model.pt")

@app.post("/predict")
async def predict(data: dict):
    input_tensor = preprocess(data)
    with torch.no_grad():
        output = model(input_tensor)
    return {"prediction": output.tolist()}
```

### Docker
```dockerfile
FROM python:3.11-slim
COPY requirements.txt .
RUN pip install -r requirements.txt
COPY . /app
WORKDIR /app
CMD ["uvicorn", "main:app", "--host", "0.0.0.0", "--port", "8000"]
```

### LLM Serving
| Framework | Foco |
|-----------|------|
| **vLLM** | Inferencia LLM otimizada (PagedAttention) |
| **TGI** | Text Generation Inference (Hugging Face) |
| **Ollama** | LLMs locais simplificado |
| **llama.cpp** | Inferencia CPU eficiente |

> vLLM: https://docs.vllm.ai/
> Ollama: https://ollama.ai/

---

## 16.5 Model Monitoring

### Data Drift
Dados de producao mudam ao longo do tempo vs dados de treino.

```
Treino (2023):  idade media = 35, renda media = 5000
Producao (2024): idade media = 28, renda media = 3500  <- DRIFT!
```

### Tipos de Drift
| Tipo | O que muda | Deteccao |
|------|-----------|----------|
| **Data drift** | Distribuicao dos inputs | KS test, PSI |
| **Concept drift** | Relacao input -> output | Monitorar metricas |
| **Model drift** | Performance do modelo | Metricas em producao |

### O que Monitorar
```
1. Metricas de modelo: accuracy, latencia, throughput
2. Distribuicao de inputs: features mudaram?
3. Distribuicao de outputs: predicoes mudaram?
4. Infraestrutura: GPU usage, memoria, erros
5. Negocio: metricas de produto (conversao, engajamento)
```

### Ferramentas
| Ferramenta | Foco | URL |
|-----------|------|-----|
| **Evidently** | Data/model monitoring | https://www.evidentlyai.com/ |
| **Whylabs** | Observability para ML | https://whylabs.ai/ |
| **Prometheus + Grafana** | Metricas gerais | https://prometheus.io/ |
| **Arize** | ML observability | https://arize.com/ |

---

## 16.6 CI/CD para ML

```
Code Change -> Tests -> Build -> Train -> Evaluate -> Deploy -> Monitor
     |                                                              |
     +<------------------------------------------------------------+
                          Retrain trigger
```

### GitHub Actions para ML
```yaml
name: ML Pipeline
on: [push]
jobs:
  train:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - name: Install deps
        run: pip install -r requirements.txt
      - name: Run tests
        run: pytest tests/
      - name: Train model
        run: python train.py
      - name: Evaluate
        run: python evaluate.py --threshold 0.90
      - name: Deploy (if evaluation passed)
        run: python deploy.py
```

---

## 16.7 Feature Store

Repositorio centralizado de features pre-computadas.

```
Dados brutos -> [Feature Pipeline] -> Feature Store -> [Training/Serving]
```

- Evita duplicacao de feature engineering
- Garante consistencia entre treino e servico
- Ferramentas: **Feast** (https://feast.dev/), **Tecton**, **Hopsworks**

---

## 16.8 Pipeline Completo (Resumo)

```
1. Dados      -> Coleta, validacao, versionamento (DVC)
2. Features   -> Feature engineering, feature store (Feast)
3. Treino     -> Experimentos, tracking (W&B/MLflow)
4. Avaliacao  -> Metricas, comparacao com baseline
5. Registry   -> Versionamento de modelos (MLflow)
6. Deploy     -> Container, API, escalabilidade (Docker/K8s)
7. Monitor    -> Drift, performance, alertas (Evidently)
8. Retrain    -> Trigger automatico quando performance degrada
```

---

## Referencias Oficiais do Modulo

1. Google MLOps Guide: https://cloud.google.com/architecture/mlops-continuous-delivery-and-automation-pipelines-in-machine-learning
2. MLflow: https://mlflow.org/docs/latest/
3. DVC: https://dvc.org/doc
4. Weights & Biases: https://docs.wandb.ai/
5. Evidently AI: https://docs.evidentlyai.com/
6. Feast Feature Store: https://feast.dev/
7. vLLM: https://docs.vllm.ai/
8. Made With ML (MLOps course): https://madewithml.com/

---

## Exercicios Teoricos

**ET-01**: Explique data drift e concept drift com exemplos concretos. Como voce detectaria cada um?

**ET-02**: Por que versionamento de dados e tao importante quanto versionamento de codigo em ML?

**ET-03**: Qual a diferenca entre batch prediction e real-time prediction? Quando usar cada abordagem?

**ET-04**: O que e um Feature Store e por que e importante para consistencia entre treino e servico?

**ET-05**: Explique o ciclo completo de MLOps: do dado bruto ao monitoramento em producao.

---

## Exercicios Praticos

**EP-01 - API de ML com FastAPI**:
```python
# 1. Treine um modelo simples (RandomForest no Iris)
# 2. Salve com joblib
# 3. Crie API FastAPI com endpoint /predict
# 4. Adicione validacao de input com Pydantic
# 5. Teste com curl ou requests
# 6. Dockerize a aplicacao
```

**EP-02 - Experiment Tracking**:
```python
# 1. Use MLflow ou W&B
# 2. Treine 5 configuracoes diferentes de um modelo
# 3. Log: parametros, metricas, artefatos (modelo salvo)
# 4. Compare experimentos no dashboard
# 5. Selecione o melhor modelo automaticamente
```

**EP-03 - Pipeline CI/CD**:
```yaml
# 1. Crie repositorio Git com:
#    - train.py (treino)
#    - evaluate.py (avaliacao)
#    - serve.py (API)
#    - tests/ (testes unitarios)
# 2. Configure GitHub Actions:
#    - Rodar testes
#    - Treinar modelo
#    - Avaliar (gate: accuracy > threshold)
#    - Deploy se passou
# 3. Faca push e observe o pipeline
```

**EP-04 - Monitoramento de Drift**:
```python
from evidently import ColumnMapping
from evidently.report import Report
from evidently.metric_preset import DataDriftPreset

# 1. Divida dados em "treino" (referencia) e "producao" (atual)
# 2. Simule drift alterando distribuicao de 2 features
# 3. Gere relatorio de drift com Evidently
# 4. Quais features tiveram drift significativo?
# 5. Automatize: alerta se drift detectado
```

**EP-05 - Deploy de LLM Local**:
```bash
# 1. Instale Ollama (https://ollama.ai)
# 2. Baixe modelo: ollama pull llama3.2:1b
# 3. Crie API wrapper com FastAPI que chama Ollama
# 4. Adicione logging de requests e latencia
# 5. Teste throughput: quantas requests/segundo?
# 6. Compare com modelo maior: qualidade vs velocidade
```

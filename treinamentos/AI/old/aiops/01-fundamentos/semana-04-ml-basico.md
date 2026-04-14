# Semana 04 — ML Basico para Deteccao de Anomalias

> Threshold estatico funciona ate o dia em que o sistema muda de comportamento. ML em operacoes nao e magia. E um filtro estatistico com modos claros de falha.

---

## Objetivo Mensuravel

Ao final desta semana, voce sera capaz de:

- Implementar deteccao de anomalias com Z-score e Isolation Forest sobre metricas operacionais
- Comparar false positive rate entre threshold estatico, Z-score e Isolation Forest
- Injetar anomalias de tipos diferentes e medir qual algoritmo detecta melhor cada uma
- Identificar contaminacao de treino por eventos planejados e corrigir o dataset
- Montar pipeline simples: dados -> validacao -> deteccao -> alerta com FPR < 20%

---

## Input Minimo (Leitura Pre-Lab)

| PDF | Secao | Ideias a Extrair |
|-----|-------|-----------------|
| `deep-learning-applications-in-operations-research.pdf` | Cap. 4 (p.71) completo | (1) Onde ML aplica em operacoes (2) Limites praticos (3) Custo de dados ruins |
| `deep-learning-applications-in-operations-research.pdf` | Cap. 5 (p.87) completo | (1) Comparacao de algoritmos (2) Sensibilidade a distribuicao (3) Quando tuning importa |
| `deep-learning-applications-in-operations-research.pdf` | Cap. 9 (p.182) completo | (1) Anomaly-based + signature-based (2) FPR como metrica operacional (3) Ruido causado por modelos |

**Localizacao:**
- `~/Documentos/livros/livros/ia-llms-e-agentes/deep-learning-applications-in-operations-research.pdf`

**Docs oficiais (consultar durante labs):**
- scikit-learn Outlier Detection: https://scikit-learn.org/stable/modules/outlier_detection.html
- scikit-learn Isolation Forest: https://scikit-learn.org/stable/modules/generated/sklearn.ensemble.IsolationForest.html

---

## Infraestrutura Base

Crie o diretorio de trabalho desta semana:

```bash
mkdir -p ~/aiops-labs/semana-04/{data,models,reports}
cd ~/aiops-labs/semana-04
```

### requirements.txt

```txt
pandas==2.2.1
numpy==1.26.4
matplotlib==3.8.3
scikit-learn==1.4.1
scipy==1.12.0
requests==2.31.0
```

```bash
python3 -m venv .venv
source .venv/bin/activate
pip install -r requirements.txt
```

### dataset_generator.py

```python
import random
from datetime import datetime, timedelta

import pandas as pd


def generate_metrics(hours: int = 72) -> pd.DataFrame:
    rows = []
    start = datetime.utcnow() - timedelta(hours=hours)
    deploy_hours = {18, 42, 57}

    for minute in range(hours * 60):
        ts = start + timedelta(minutes=minute)
        hour_of_day = ts.hour

        base_cpu = 40 + (10 if 9 <= hour_of_day <= 18 else -5)
        cpu = random.gauss(base_cpu, 6)
        latency = random.gauss(180 if 9 <= hour_of_day <= 18 else 110, 30)
        error_rate = max(0, random.gauss(0.4, 0.25))

        event_type = "normal"
        planned_event = False

        # Deploy planejado com comportamento transitorio
        if minute // 60 in deploy_hours and minute % 60 < 20:
            planned_event = True
            event_type = "deploy"
            cpu += random.uniform(8, 18)
            latency += random.uniform(80, 180)

        # Spike agudo
        if minute in {520, 1240, 2200, 3600}:
            event_type = "spike"
            cpu += random.uniform(30, 45)
            latency += random.uniform(300, 600)
            error_rate += random.uniform(5, 10)

        # Flatline
        if 1600 <= minute <= 1630:
            event_type = "flatline"
            cpu = 3
            latency = 20
            error_rate = 0

        # Drift gradual
        if 2500 <= minute <= 3200:
            event_type = "drift"
            step = minute - 2500
            cpu += step * 0.04
            latency += step * 0.2
            error_rate += step * 0.003

        rows.append({
            "timestamp": ts,
            "cpu_percent": round(cpu, 2),
            "latency_ms": round(latency, 2),
            "error_rate": round(error_rate, 3),
            "event_type": event_type,
            "planned_event": planned_event,
        })

    return pd.DataFrame(rows)


if __name__ == "__main__":
    df = generate_metrics()
    df.to_csv("data/metrics.csv", index=False)
    print(f"Dataset salvo em data/metrics.csv com {len(df)} linhas")
```

---

## Dia 1 — Z-score em Metricas Operacionais

### READ (20 min)

Ler as secoes do PDF sobre anomaly detection baseada em distribuicao.

**Extrair:**
1. Por que Z-score assume algo sobre a distribuicao?
2. O que significa desvio-padrao em termos operacionais?
3. Por que threshold mal calibrado vira fabrica de falso positivo?

### BUILD (40 min)

**Objetivo:** Implementar Z-score sobre metricas reais e medir FPR.

**Passo 1:** Gerar dataset.

```bash
cd ~/aiops-labs/semana-04
python3 dataset_generator.py
```

**Passo 2:** Criar detector com Z-score.

```python
# models/zscore_detector.py
import pandas as pd


def detect_zscore(series: pd.Series, threshold: float = 3.0) -> pd.Series:
    mean = series.mean()
    std = series.std()
    z = (series - mean) / std
    return z.abs() > threshold


def evaluate(predicted: pd.Series, ground_truth: pd.Series) -> dict:
    tp = int((predicted & ground_truth).sum())
    fp = int((predicted & ~ground_truth).sum())
    fn = int((~predicted & ground_truth).sum())

    precision = tp / (tp + fp) if tp + fp else 0
    recall = tp / (tp + fn) if tp + fn else 0
    fpr = fp / ((~ground_truth).sum()) if (~ground_truth).sum() else 0

    return {
        "tp": tp,
        "fp": fp,
        "fn": fn,
        "precision": round(precision, 3),
        "recall": round(recall, 3),
        "fpr": round(fpr, 3),
    }


if __name__ == "__main__":
    df = pd.read_csv("../data/metrics.csv", parse_dates=["timestamp"])
    ground_truth = df["event_type"].isin(["spike", "drift", "flatline"])
    predicted = detect_zscore(df["latency_ms"], threshold=3.0)
    print(evaluate(predicted, ground_truth))
```

**Passo 3:** Rodar com thresholds diferentes.

```bash
cd ~/aiops-labs/semana-04/models
python3 zscore_detector.py
```

### BREAK (20 min)

**Cenario:** Ajustar threshold ate FPR chegar perto de 5%.

1. Teste `threshold=2.0`, `2.5`, `3.0`, `3.5`
2. Observe quais anomalias deixam de ser detectadas
3. Registre o tradeoff entre recall e FPR

### EXPLAIN (5 min)

Sem abrir docs:

- Quando Z-score funciona bem?
- Quando ele falha mesmo com threshold certo?
- O que ele pressupoe sobre os dados?

### REFINE (15 min)

Adicione janela movel:

```python
# Detectar usando media/desvio dos ultimos 60 pontos
```

Compare janela global vs. janela movel em dataset com sazonalidade.

---

## Dia 2 — Isolation Forest nos Mesmos Dados

### READ (20 min)

Ler a documentacao do scikit-learn sobre outlier detection.

**Extrair:**
1. O que o parametro `contamination` faz?
2. Por que Isolation Forest pode capturar anomalias nao gaussianas?
3. O que muda ao usar multiplas features em vez de uma so?

### BUILD (40 min)

**Objetivo:** Comparar Isolation Forest com Z-score.

```python
# models/isolation_forest_detector.py
import pandas as pd
from sklearn.ensemble import IsolationForest


def evaluate(predicted: pd.Series, ground_truth: pd.Series) -> dict:
    tp = int((predicted & ground_truth).sum())
    fp = int((predicted & ~ground_truth).sum())
    fn = int((~predicted & ground_truth).sum())
    precision = tp / (tp + fp) if tp + fp else 0
    recall = tp / (tp + fn) if tp + fn else 0
    fpr = fp / ((~ground_truth).sum()) if (~ground_truth).sum() else 0
    return {"tp": tp, "fp": fp, "fn": fn, "precision": round(precision, 3),
            "recall": round(recall, 3), "fpr": round(fpr, 3)}


if __name__ == "__main__":
    df = pd.read_csv("../data/metrics.csv", parse_dates=["timestamp"])
    X = df[["cpu_percent", "latency_ms", "error_rate"]]
    ground_truth = df["event_type"].isin(["spike", "drift", "flatline"])

    model = IsolationForest(
        n_estimators=200,
        contamination=0.03,
        random_state=42,
    )
    preds = model.fit_predict(X)
    predicted = pd.Series(preds == -1)
    print(evaluate(predicted, ground_truth))
```

### BREAK (20 min)

**Cenario:** Comparar hiperparametros default vs. tuned.

1. Rode com `contamination=0.01`, `0.03`, `0.08`
2. Teste apenas `latency_ms` vs. todas as features
3. Compare FPR e recall

### EXPLAIN (5 min)

Sem abrir docs:

- Por que Isolation Forest detecta anomalias que Z-score perde?
- Em que situacao ele complica mais do que ajuda?
- O que contamination errado faz com o modelo?

### REFINE (15 min)

Crie um arquivo `reports/day-02-comparison.md` resumindo:

- algoritmo
- features usadas
- contamination/threshold
- FPR
- recall
- decisao: qual voce usaria e por que

---

## Dia 3 — Tipos de Anomalia: Spike, Drift e Flatline

### READ (20 min)

Releia as notas do dia 1 e 2.

**Extrair:**
1. Que tipo de anomalia um operador percebe mais rapido?
2. Qual anomalia e mais traiçoeira para modelo simples?
3. O que muda quando o incidente e gradual em vez de abrupto?

### BUILD (40 min)

**Objetivo:** Testar ambos os algoritmos contra tres tipos de anomalia.

Crie uma matriz simples:

```python
# reports/anomaly_matrix.py
import pandas as pd

df = pd.read_csv("../data/metrics.csv")

summary = (
    df.groupby("event_type")
      .agg(
          cpu_mean=("cpu_percent", "mean"),
          latency_mean=("latency_ms", "mean"),
          error_mean=("error_rate", "mean"),
          samples=("event_type", "count"),
      )
)
print(summary)
```

Depois meca:

- taxa de deteccao de `spike`
- taxa de deteccao de `drift`
- taxa de deteccao de `flatline`

### BREAK (20 min)

**Cenario:** Misturar deploys planejados com anomalias reais.

1. Considere `planned_event=True` como comportamento nao incidentario
2. Recalcule FPR sem filtrar deploy
3. Compare com FPR filtrando deploys do dataset

### EXPLAIN (5 min)

Sem abrir docs:

- Dado tipo de anomalia, qual algoritmo voce usaria?
- Por que deploy planejado parece anomalia para um modelo?
- O que separa evento raro de evento ruim?

### REFINE (15 min)

Crie uma decision tree operacional:

```text
Se anomalia = spike isolado e distribuicao estavel -> Z-score
Se anomalia = comportamento multivariado/nao linear -> Isolation Forest
Se ha muitos eventos planejados nao marcados -> nenhum dos dois antes de corrigir dados
```

Salve em `reports/decision-tree.md`.

---

## Dia 4 — Contaminacao, Eventos Planejados e Drift

### READ (20 min)

Ler no PDF os trechos sobre qualidade de dados e limites de modelos.

**Extrair:**
1. O que e dataset contaminado em contexto operacional?
2. Como evento planejado nao marcado sabota o modelo?
3. O que e drift do sistema vs. drift do modelo?

### BUILD (40 min)

**Objetivo:** Observar degradacao do modelo com treino contaminado.

Crie duas avaliacoes:

1. Treino/ajuste considerando deploy como normal
2. Treino/ajuste sem distinguir deploy de anomalia

```python
# models/contamination_experiment.py
import pandas as pd
from sklearn.ensemble import IsolationForest

df = pd.read_csv("../data/metrics.csv")
X = df[["cpu_percent", "latency_ms", "error_rate"]]

ground_truth_clean = df["event_type"].isin(["spike", "drift", "flatline"])
ground_truth_contaminated = ~df["event_type"].eq("normal")

for name, truth in {
    "clean": ground_truth_clean,
    "contaminated": ground_truth_contaminated,
}.items():
    model = IsolationForest(contamination=0.03, random_state=42)
    predicted = pd.Series(model.fit_predict(X) == -1)
    tp = int((predicted & truth).sum())
    fp = int((predicted & ~truth).sum())
    print(name, {"tp": tp, "fp": fp})
```

### BREAK (20 min)

**Cenario:** Simular mudanca de baseline apos deploy grande.

1. Aumente artificialmente a latencia media do ultimo terco do dataset
2. Rode Z-score global de novo
3. Observe como baseline antiga comeca a marcar comportamento novo como anomalia

### EXPLAIN (5 min)

Sem abrir docs:

- O que e model drift e como detectar?
- Qual a diferenca entre sistema mudando e sistema quebrando?
- Por que evento planejado precisa estar marcado?

### REFINE (15 min)

Implemente uma coluna `incident_context`:

- `normal`
- `planned_change`
- `confirmed_incident`

Recalcule as metricas ignorando `planned_change` no FPR.

---

## Dia 5 — Pipeline Completo: Dados -> Deteccao -> Alerta

### READ (20 min)

Revisar o que foi aprendido nos dias anteriores.

**Extrair:**
1. Qual algoritmo serve como baseline seguro?
2. Em que condicao threshold manual e melhor que modelo?
3. Como um operador auditara a saida do detector?

### BUILD (40 min)

**Objetivo:** Montar pipeline simples com FPR < 20%.

```python
# models/pipeline.py
import pandas as pd
from sklearn.ensemble import IsolationForest


def load_data():
    df = pd.read_csv("../data/metrics.csv", parse_dates=["timestamp"])
    return df


def rule_based_threshold(df: pd.DataFrame) -> pd.Series:
    return (
        (df["cpu_percent"] > 92) |
        (df["latency_ms"] > 550) |
        (df["error_rate"] > 4.0)
    )


def isolation_forest_alert(df: pd.DataFrame) -> pd.Series:
    model = IsolationForest(contamination=0.03, random_state=42)
    return pd.Series(model.fit_predict(
        df[["cpu_percent", "latency_ms", "error_rate"]]
    ) == -1)


def evaluate(name: str, pred: pd.Series, truth: pd.Series):
    tp = int((pred & truth).sum())
    fp = int((pred & ~truth).sum())
    fn = int((~pred & truth).sum())
    fpr = fp / ((~truth).sum()) if (~truth).sum() else 0
    print(name, {"tp": tp, "fp": fp, "fn": fn, "fpr": round(fpr, 3)})


if __name__ == "__main__":
    df = load_data()
    truth = df["event_type"].isin(["spike", "drift", "flatline"])
    evaluate("threshold", rule_based_threshold(df), truth)
    evaluate("isolation_forest", isolation_forest_alert(df), truth)
```

### BREAK (20 min)

**Cenario:** Comparar modelo vs. threshold estatico.

1. Se o threshold tiver FPR menor e recall aceitavel, documente isso
2. Se o modelo tiver FPR melhor, documente em que tipo de anomalia ganhou
3. Decida qual iria para producao como primeira versao

### EXPLAIN (5 min)

Sem abrir docs:

- Quando o modelo gera mais ruido que threshold manual?
- Por que accuracy e metrica ruim para este problema?
- O que um on-call precisa ver alem de “anomalia detectada”?

### REFINE (15 min)

Adicione um payload de alerta explicavel:

```python
{
  "timestamp": "...",
  "service": "checkout-api",
  "algorithm": "isolation_forest",
  "anomalous_features": ["latency_ms", "error_rate"],
  "supporting_metrics": {...},
  "confidence": "medium",
  "operator_note": "validar se ha deploy recente antes de escalar"
}
```

---

## Checkpoint de Validacao — Semana 04

Antes de avancar para a Semana 05, confirme:

- [ ] Dataset operacional gerado com sazonalidade, deploys planejados e anomalias reais
- [ ] Z-score funcional sobre metricas reais
- [ ] Isolation Forest funcional com comparacao documentada
- [ ] FPR medido para pelo menos dois algoritmos
- [ ] Diferenca entre spike, drift e flatline entendida e demonstrada
- [ ] Contaminacao por eventos planejados reproduzida e analisada
- [ ] Pipeline simples com deteccao -> alerta implementado
- [ ] Responder sem docs: "Quando Z-score e melhor que Isolation Forest?"
- [ ] Responder sem docs: "Quando o modelo gera mais falso positivo que threshold manual?"

**Se faltou algum item:** repita o lab correspondente antes de prosseguir.

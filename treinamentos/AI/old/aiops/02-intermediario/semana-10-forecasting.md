# Semana 10 — Forecasting e Capacity Planning

> Forecast errado custa dinheiro. Forecast ausente custa incidente. O trabalho aqui nao e “prever o futuro” de forma magica, e estimar tendencia com erro conhecido o bastante para orientar capacidade e risco.

---

## Objetivo Mensuravel

Ao final desta semana, voce sera capaz de:

- Prever CPU, memoria ou storage para 24h com MAPE inferior a 15%
- Criar alerta preditivo do tipo “em X horas, recurso chega a Y%”
- Correlacionar previsao com custo operacional
- Detectar model drift e acionar retreino
- Comparar abordagem preditiva com threshold simples

---

## 1. Leitura Pre-Lab

| PDF | Secao | Ideias a extrair |
|-----|-------|-----------------|
| `deep-learning-applications-in-operations-research.pdf` | secoes de forecasting e comparacao de algoritmos | (1) Series temporais em ops (2) Limites de modelos (3) Erros mais relevantes |
| `scaling-the-nginx-ingress-controller-prometheus-keda.pdf` | completo | (1) Loop prever -> escalar (2) Integracao entre metrica e acao |

**Docs oficiais (consultar durante labs):**
- [Prophet Quick Start](https://facebook.github.io/prophet/docs/quick_start.html)
- [scikit-learn metrics](https://scikit-learn.org/stable/modules/model_evaluation.html)

---

## 2. Infraestrutura Base

```bash
mkdir -p ~/aiops-labs/semana-10/{data,models,reports}
cd ~/aiops-labs/semana-10
```

`requirements.txt`:

```txt
pandas==2.2.1
numpy==1.26.4
matplotlib==3.8.3
prophet==1.1.5
scikit-learn==1.4.1
```

Gere dataset de 30 dias com sazonalidade diaria e semanal.

---

## 3. Dia 1 — Prophet em CPU/Memoria

### Objetivo

Treinar previsao de 24h e medir erro.

### BUILD (40 min)

1. Gerar ou exportar 30 dias de metricas
2. Treinar Prophet para:
   - `cpu_percent`
   - `memory_working_set`
3. Medir:
   - MAE
   - MAPE

Formato esperado pelo Prophet:

```python
df = df.rename(columns={"timestamp": "ds", "cpu_percent": "y"})
```

### BREAK (20 min)

Treine com apenas 7 dias e compare com 30 dias:

- erro
- estabilidade
- capacidade de capturar sazonalidade

### EXPLAIN (5 min)

- O que e sazonalidade?
- Como Prophet a captura?
- Quando pouco historico sabota previsao?

### REFINE (15 min)

Crie um grafico comparando:

- valor real
- forecast
- intervalo de confianca

---

## 4. Dia 2 — Alertas Preditivos

### Objetivo

Criar alerta do tipo “storage chega a 90% em 4h”.

### BUILD (40 min)

Defina regra:

- se forecast projetar uso > 90% nas proximas 4h, abrir alerta

Exemplo de payload:

```json
{
  "resource": "storage",
  "current_usage": 78,
  "predicted_usage_4h": 91,
  "confidence": "medium",
  "recommended_action": "aumentar volume ou limpar dados temporarios"
}
```

### BREAK (20 min)

Injete um evento nao sazonal e veja se o alerta dispara cedo demais ou sem confianca suficiente.

### EXPLAIN (5 min)

- Qual o risco de agir em previsao errada?
- O que um alerta preditivo precisa mostrar alem do numero?
- Quando previsao deve gerar ticket em vez de page?

### REFINE (15 min)

Adicione ao alerta:

- horizonte da previsao
- intervalo de incerteza
- historico recente

---

## 5. Dia 3 — Capacity Planning e Custo

### Objetivo

Ligar previsao de demanda a custo.

### BUILD (40 min)

Monte uma simulacao:

- custo por vCPU
- custo por GB RAM
- custo por GB storage

Projete 7 dias e identifique:

- desvios > 20% do budget
- servicos mais caros por tendencia

### BREAK (20 min)

Injete pico de custo por GPU ou storage e teste se o sistema destaca desvio incomum.

### EXPLAIN (5 min)

- Como FinOps e AIOps se complementam?
- Por que “vai escalar” nao basta sem custo?
- Qual a diferenca entre demanda sazonal e vazamento estrutural?

### REFINE (15 min)

Crie um ranking:

- custo atual
- custo projetado
- risco operacional

---

## 6. Dia 4 — Model Drift

### Objetivo

Detectar quando o modelo deixa de representar o comportamento atual.

### BUILD (40 min)

Simule drift:

- mudanca permanente de baseline
- mudanca de padrao horario
- crescimento de trafego fora da faixa normal

Implemente verificacoes simples:

- aumento sustentado do erro
- residual medio acima de limite
- MAPE por janela rolante

### BREAK (20 min)

Faça o retreino automatico disparar cedo demais e veja o custo de “caçar ruido”.

### EXPLAIN (5 min)

- O que e model drift?
- Como detectar automaticamente?
- Quando retreinar piora em vez de ajudar?

### REFINE (15 min)

Crie politica de retreino:

- gatilho
- janela minima
- dados excluidos
- validacao antes de promover modelo novo

---

## 7. Dia 5 — Pipeline Completo e Comparacao com Regra Simples

### Objetivo

Comparar forecast com regra manual.

### BUILD (40 min)

Monte pipeline:

```text
dados -> treino -> previsao -> alerta -> validacao -> relatorio
```

Compare:

- Prophet
- regra simples baseada em media movel / threshold

Avalie:

- MAPE
- tempo de antecedencia do alerta
- falsos positivos

### BREAK (20 min)

Escolha um caso em que a regra simples vence o modelo e documente por que.

### EXPLAIN (5 min)

- Quando previsao ML e melhor que regra simples?
- Quando threshold manual ganha?
- Por que erro conhecido importa mais que modelo sofisticado?

### REFINE (15 min)

Escreva um relatorio curto:

- abordagem escolhida
- erro observado
- cenarios em que falha
- como operar com seguranca

---

## Checkpoint de Validacao — Semana 10

- [ ] Forecast de 24h implementado
- [ ] MAPE < 15% em pelo menos um recurso
- [ ] Alerta preditivo funcional
- [ ] Relacao entre previsao e custo documentada
- [ ] Deteccao automatica de model drift implementada
- [ ] Comparacao clara entre Prophet e regra simples
- [ ] Explicacao Feynman sem gaps sobre sazonalidade, MAPE e drift

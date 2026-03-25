# Exercício 02 — Load Test com Critério de SLO

**Dificuldade:** Médio
**Tempo estimado:** 60 minutos

---

## Contexto

O `sample-app` tem os seguintes SLOs definidos na Fase 01:
- **Disponibilidade:** 99.5% das requests retornam 2xx
- **Latência:** p99 < 300ms

Você precisa escrever um k6 script que:
1. Simula tráfego realista (mix de endpoints)
2. Aumenta carga progressivamente para encontrar o breaking point
3. Verifica se o SLO é mantido em cada estágio
4. Produz um relatório claro com: breaking point identificado e correlação com o SLO

---

## Requisitos do Script k6

### Estrutura de Estágios

```javascript
export const options = {
  stages: [
    { duration: '1m', target: 10 },   // Baseline
    { duration: '2m', target: 50 },   // Carga normal
    { duration: '2m', target: 100 },  // Carga elevada
    { duration: '2m', target: 200 },  // Stress
    { duration: '2m', target: 400 },  // Breaking point
    { duration: '1m', target: 0 },    // Cool down
  ],
  thresholds: {
    // Estes thresholds refletem os SLOs definidos
    // Falha aqui = SLO seria violado com esta carga
    'http_req_failed': ['rate<0.005'],        // < 0.5% erros
    'http_req_duration{status:200}': ['p(99)<300'],  // p99 < 300ms
  },
};
```

### Mix de Tráfego

Implemente um mix realista (não só um endpoint):

```javascript
const ROUTES = [
  { path: '/', weight: 70 },         // Homepage — 70% do tráfego
  { path: '/metrics', weight: 20 },  // Métricas — 20%
  { path: '/health', weight: 10 },   // Healthcheck — 10%
];
```

Use uma função `weightedRandom(routes)` para selecionar a rota.

### Métricas Customizadas para SLO

```javascript
import { Rate, Trend } from 'k6/metrics';

const sloAvailability = new Rate('slo_availability');  // 1 = success, 0 = failure
const sloLatency = new Trend('slo_latency_ms', true);  // ms
```

Registre em cada request se o SLO de disponibilidade e latência foram cumpridos.

---

## Análise Esperada

Após o teste, produza um arquivo `load-test-analysis.md` respondendo:

1. **Em qual estágio o p99 ultrapassou 300ms pela primeira vez?**
   - Quantos usuários virtuais?
   - Qual era o throughput (req/s) nesse momento?

2. **Em qual estágio o error rate ultrapassou 0.5%?**
   - Isso aconteceu antes ou depois da violação de latência?

3. **Qual o throughput máximo sustentável com SLO mantido?**
   - Defina: máximo de req/s onde p99 < 300ms E error rate < 0.5%

4. **Correlação com o SLO do período:**
   - "Se o sistema receber X req/s de forma contínua, o SLO de 28 dias será mantido?"

---

## Como Executar

```bash
# Instalar k6
sudo snap install k6

# Executar com output detalhado
k6 run --out json=k6-results.json load-test.js

# Executar com summary customizado
k6 run \
  --summary-export=k6-summary.json \
  --out json=k6-results.json \
  load-test.js
```

---

## Critérios de Aceitação

| Critério | Obrigatório |
|----------|-------------|
| Script usa `thresholds` mapeados para os SLOs | Sim |
| Mix de tráfego com `weightedRandom` implementado | Sim |
| Métricas customizadas `slo_availability` e `slo_latency_ms` | Sim |
| Breaking point de latência identificado no relatório | Sim |
| Throughput máximo sustentável calculado | Sim |
| Script executa sem erro de sintaxe (`k6 run --dry-run load-test.js`) | Sim |
